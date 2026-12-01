// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package kafka

import (
	"context"
	"fmt"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	kafkago "github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"google.golang.org/protobuf/proto"

	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/permissions/envelope"
	"github.com/canonical/hook-service/internal/tracing"
)

// SchemaVersion is the envelope payload schema version.
const SchemaVersion = envelope.SchemaVersion

var _ PermissionPublisherInterface = (*PermissionPublisher)(nil)

// PermissionPublisher publishes permission updates to a Kafka topic.
type PermissionPublisher struct {
	writer      KafkaWriterInterface
	serviceName string
	topic       string
	// transport is owned by this publisher when non-nil; its idle connections are
	// released on Close so the caller never has to track it separately.
	transport *kafkago.Transport

	tracer   tracing.TracingInterface
	monitor  monitoring.MonitorInterface
	recorder monitoring.EventRecorder
	logger   logging.LoggerInterface
}

// DefaultTransportIdleTimeout is the idle timeout applied to Kafka transports to ensure
// periodic connection recycling and token refresh pick-up.
const DefaultTransportIdleTimeout = 5 * time.Minute

// NewKafkaWriter creates a configured kafka.Writer publishing to topic.
// An optional kafkago.Transport can be provided for custom TLS and SASL authentication.
// Passing nil uses the default unauthenticated plain TCP transport.
func NewKafkaWriter(brokers []string, topic string, transport *kafkago.Transport) *kafkago.Writer {
	writer := &kafkago.Writer{
		Addr:                   kafkago.TCP(brokers...),
		Topic:                  topic,
		Balancer:               &kafkago.Hash{},
		RequiredAcks:           kafkago.RequireNone,
		Async:                  true,
		MaxAttempts:            10,
		WriteTimeout:           2 * time.Second,
		ReadTimeout:            1 * time.Second,
		BatchTimeout:           10 * time.Millisecond,
		WriteBackoffMin:        100 * time.Millisecond,
		WriteBackoffMax:        500 * time.Millisecond,
		AllowAutoTopicCreation: false,
	}
	if transport != nil {
		writer.Transport = transport
	}
	return writer
}

// NewPermissionPublisher constructs a new PermissionPublisher over a caller-supplied
// writer, whose transport the caller retains responsibility for. Both serviceName and
// topic are required and are used verbatim: this package holds no deployment-specific
// default, because substituting one would silently attribute a deployment's events to
// another service. topic must match the one the writer was built with; the caller
// derives both from the federated service name.
//
// Prefer NewPublisher, which builds the writer and transport from a Config and hands
// back a publisher that owns both.
func NewPermissionPublisher(
	writer KafkaWriterInterface,
	serviceName string,
	topic string,
	tracer tracing.TracingInterface,
	monitor monitoring.MonitorInterface,
	logger logging.LoggerInterface,
) *PermissionPublisher {
	return newPublisher(writer, serviceName, topic, nil, tracer, monitor, logger)
}

// newPublisher constructs a PermissionPublisher that additionally takes ownership of
// transport, releasing its idle connections on Close.
func newPublisher(
	writer KafkaWriterInterface,
	serviceName string,
	topic string,
	transport *kafkago.Transport,
	tracer tracing.TracingInterface,
	monitor monitoring.MonitorInterface,
	logger logging.LoggerInterface,
) *PermissionPublisher {
	recorder := eventRecorder(monitor)
	if kw, ok := writer.(*kafkago.Writer); ok && kw != nil && kw.Completion == nil {
		kw.Completion = func(messages []kafkago.Message, err error) {
			if recorder != nil && len(messages) > 0 {
				result := monitoring.PermissionEventResultSuccess
				if err != nil {
					result = monitoring.PermissionEventResultFailure
				}
				_ = recorder.IncPermissionEvents(result, monitoring.PermissionEventStageDelivery, len(messages))
			}
			if err != nil && logger != nil {
				logger.Errorf("failed to deliver %d kafka message(s): %v", len(messages), err)
			}
		}
	}
	return &PermissionPublisher{
		writer:      writer,
		serviceName: serviceName,
		topic:       topic,
		transport:   transport,
		tracer:      tracer,
		monitor:     monitor,
		recorder:    recorder,
		logger:      logger,
	}
}

// eventRecorder adapts monitor to monitoring.EventRecorder when supported.
func eventRecorder(monitor monitoring.MonitorInterface) monitoring.EventRecorder {
	if recorder, ok := monitor.(monitoring.EventRecorder); ok {
		return recorder
	}
	return nil
}

// PublishOperations publishes one or more permission operations chunked into envelopes
// of at most MaxOperationsPerEnvelope operations each.
// If ops is empty, it returns nil immediately without publishing.
func (p *PermissionPublisher) PublishOperations(ctx context.Context, ops ...Operation) error {
	if len(ops) == 0 {
		return nil
	}

	ctx, span := p.tracer.Start(ctx, "kafka.PermissionPublisher.PublishOperations")
	defer span.End()

	span.SetAttributes(
		attribute.String("messaging.system", "kafka"),
		attribute.String("messaging.destination", p.topic),
		attribute.String("messaging.operation", "publish"),
		attribute.Int("permission.operation_count", len(ops)),
	)

	err := p.publish(ctx, ops...)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "failed to publish permission operations")
		if p.monitor != nil {
			_ = p.monitor.SetDependencyAvailability(map[string]string{"component": "kafka"}, 0)
		}
		return fmt.Errorf("failed to publish permission operations: %v", err)
	}

	if p.monitor != nil {
		_ = p.monitor.SetDependencyAvailability(map[string]string{"component": "kafka"}, 1)
	}
	span.SetStatus(codes.Ok, "permission operations published")
	return nil
}

// PublishWrite publishes a write operation for the given subject, relation, and object tuple.
func (p *PermissionPublisher) PublishWrite(ctx context.Context, subject, relation, object string) error {
	return p.PublishOperations(ctx, Operation{
		Op:       v1.PermissionOp_PERMISSION_OP_WRITE,
		Subject:  subject,
		Relation: relation,
		Object:   object,
	})
}

// PublishDelete publishes a delete operation for the given subject, relation, and object tuple.
func (p *PermissionPublisher) PublishDelete(ctx context.Context, subject, relation, object string) error {
	return p.PublishOperations(ctx, Operation{
		Op:       v1.PermissionOp_PERMISSION_OP_DELETE,
		Subject:  subject,
		Relation: relation,
		Object:   object,
	})
}

// publish chunks, marshals, and sends PermissionUpdateEnvelope messages to Kafka.
func (p *PermissionPublisher) publish(ctx context.Context, ops ...Operation) error {
	envelopes := envelope.BuildEnvelopes(ctx, p.serviceName, ops)
	if len(envelopes) == 0 {
		return nil
	}

	key := []byte(ops[0].Object)
	msgs := make([]kafkago.Message, 0, len(envelopes))
	now := time.Now()
	for _, env := range envelopes {
		payload, err := proto.Marshal(env)
		if err != nil {
			if p.recorder != nil {
				_ = p.recorder.IncPermissionEvents(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageMarshal, len(envelopes))
			}
			return fmt.Errorf("failed to marshal permission envelope: %v", err)
		}
		msgs = append(msgs, kafkago.Message{
			Key:   key,
			Value: payload,
			Time:  now,
		})
	}

	if err := p.writer.WriteMessages(ctx, msgs...); err != nil {
		if p.recorder != nil {
			_ = p.recorder.IncPermissionEvents(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite, len(msgs))
		}
		return fmt.Errorf("failed to write kafka message: %v", err)
	}

	return nil
}

// Close closes the underlying Kafka writer and releases the transport's idle
// connections when this publisher owns one.
func (p *PermissionPublisher) Close() error {
	var err error
	if p.writer != nil {
		err = p.writer.Close()
	}
	if p.transport != nil {
		p.transport.CloseIdleConnections()
	}
	return err
}
