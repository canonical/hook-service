// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"context"
	"sync"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"

	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/permissions/envelope"
	"github.com/canonical/hook-service/internal/tracing"
)

// GRPCPublisher queue, worker, and shutdown defaults.
const (
	DefaultGRPCQueueSize    = 1024
	DefaultGRPCWorkers      = 5
	DefaultGRPCTimeout      = 5 * time.Second
	DefaultGRPCDrainTimeout = 10 * time.Second
	postCancelWorkerWait    = 2 * time.Second
)

type queuedEnvelope struct {
	env     *v1.PermissionUpdateEnvelope
	spanCtx trace.SpanContext
}

// GRPCPublisherOptions configures a GRPCPublisher instance.
type GRPCPublisherOptions struct {
	ServiceName  string
	Timeout      time.Duration
	Workers      int
	QueueSize    int
	DrainTimeout time.Duration
	Conn         *grpc.ClientConn
}

var _ Publisher = (*GRPCPublisher)(nil)

// GRPCPublisher asynchronously dispatches PermissionUpdateEnvelope messages to
// Authorization Service over gRPC using a bounded queue and configurable worker pool.
type GRPCPublisher struct {
	client       v1.PermissionIngestionServiceClient
	conn         *grpc.ClientConn
	serviceName  string
	timeout      time.Duration
	drainTimeout time.Duration

	drainCtx    context.Context
	drainCancel context.CancelFunc

	mu     sync.RWMutex
	closed bool
	queue  chan queuedEnvelope

	closeOnce sync.Once
	closeErr  error
	wg        sync.WaitGroup

	tracer   tracing.TracingInterface
	monitor  monitoring.MonitorInterface
	recorder monitoring.EventRecorder
	logger   logging.LoggerInterface
}

// NewGRPCPublisher constructs a GRPCPublisher bound to lifecycleCtx.
// Workers are started immediately and drain queued envelopes until Close is called.
func NewGRPCPublisher(
	lifecycleCtx context.Context,
	client v1.PermissionIngestionServiceClient,
	opts *GRPCPublisherOptions,
	tracer tracing.TracingInterface,
	monitor monitoring.MonitorInterface,
	logger logging.LoggerInterface,
) *GRPCPublisher {
	drainCtx, drainCancel := context.WithCancel(lifecycleCtx)
	return newGRPCPublisherWithDrain(drainCtx, drainCancel, client, opts, tracer, monitor, logger)
}

// newGRPCPublisherWithDrain constructs a GRPCPublisher using caller-created drainCtx/drainCancel
// so shared dependencies (such as oauth.TokenSource) share the exact same cancellation lifecycle.
func newGRPCPublisherWithDrain(
	drainCtx context.Context,
	drainCancel context.CancelFunc,
	client v1.PermissionIngestionServiceClient,
	opts *GRPCPublisherOptions,
	tracer tracing.TracingInterface,
	monitor monitoring.MonitorInterface,
	logger logging.LoggerInterface,
) *GRPCPublisher {
	if opts == nil {
		opts = &GRPCPublisherOptions{}
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultGRPCTimeout
	}
	workers := opts.Workers
	if workers <= 0 {
		workers = DefaultGRPCWorkers
	}
	queueSize := opts.QueueSize
	if queueSize <= 0 {
		queueSize = DefaultGRPCQueueSize
	}
	drainTimeout := opts.DrainTimeout
	if drainTimeout <= 0 {
		drainTimeout = DefaultGRPCDrainTimeout
	}

	var recorder monitoring.EventRecorder
	if r, ok := monitor.(monitoring.EventRecorder); ok {
		recorder = r
	}

	p := &GRPCPublisher{
		client:       client,
		conn:         opts.Conn,
		serviceName:  opts.ServiceName,
		timeout:      timeout,
		drainTimeout: drainTimeout,
		drainCtx:     drainCtx,
		drainCancel:  drainCancel,
		queue:        make(chan queuedEnvelope, queueSize),
		tracer:       tracer,
		monitor:      monitor,
		recorder:     recorder,
		logger:       logger,
	}

	for range workers {
		p.wg.Add(1)
		go p.worker()
	}

	return p
}

// PublishOperations chunks ops into bounded envelopes and enqueues them non-blockingly
// for asynchronous gRPC delivery. Empty ops is a no-op returning nil.
func (p *GRPCPublisher) PublishOperations(ctx context.Context, ops ...Operation) error {
	if len(ops) == 0 {
		return nil
	}

	var span trace.Span
	if p.tracer != nil {
		ctx, span = p.tracer.Start(ctx, "permissions.GRPCPublisher.PublishOperations")
		defer span.End()
		span.SetAttributes(
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.service", "PermissionIngestionService"),
			attribute.Int("permission.operation_count", len(ops)),
		)
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.closed {
		numChunks := (len(ops) + envelope.MaxOperationsPerEnvelope - 1) / envelope.MaxOperationsPerEnvelope
		p.recordEvent(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite, numChunks)
		if span != nil {
			span.RecordError(ErrPublisherClosed)
			span.SetStatus(codes.Error, "permission publisher is closed")
		}
		return ErrPublisherClosed
	}

	envelopes := envelope.BuildEnvelopes(ctx, p.serviceName, ops)
	spanCtx := trace.SpanContextFromContext(ctx)

	enqueued := 0
	for _, env := range envelopes {
		select {
		case p.queue <- queuedEnvelope{env: env, spanCtx: spanCtx}:
			enqueued++
		default:
			dropped := len(envelopes) - enqueued
			p.recordEvent(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite, dropped)
			err := ErrQueueFull
			if enqueued > 0 {
				err = &PartialEnqueueError{
					Enqueued: enqueued,
					Total:    len(envelopes),
					Err:      ErrQueueFull,
				}
			}
			if span != nil {
				span.RecordError(err)
				span.SetStatus(codes.Error, "permission publisher queue full")
			}
			return err
		}
	}

	if span != nil {
		span.SetStatus(codes.Ok, "permission operations enqueued")
	}
	return nil
}

// PublishWrite enqueues a single write permission operation.
func (p *GRPCPublisher) PublishWrite(ctx context.Context, subject, relation, object string) error {
	return p.PublishOperations(ctx, Operation{
		Op:       v1.PermissionOp_PERMISSION_OP_WRITE,
		Subject:  subject,
		Relation: relation,
		Object:   object,
	})
}

// PublishDelete enqueues a single delete permission operation.
func (p *GRPCPublisher) PublishDelete(ctx context.Context, subject, relation, object string) error {
	return p.PublishOperations(ctx, Operation{
		Op:       v1.PermissionOp_PERMISSION_OP_DELETE,
		Subject:  subject,
		Relation: relation,
		Object:   object,
	})
}

// worker consumes queued envelopes and dispatches them over gRPC.
func (p *GRPCPublisher) worker() {
	defer p.wg.Done()

	for item := range p.queue {
		if p.drainCtx.Err() != nil {
			p.recordEvent(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageDelivery, 1)
			if p.logger != nil {
				p.logger.Warnf("dropping queued permission envelope %s: drain deadline exceeded", item.env.GetMessageId())
			}
			continue
		}
		p.deliver(item)
	}
}

// deliver sends a single envelope to Authorization Service under a timeout-bounded context.
func (p *GRPCPublisher) deliver(item queuedEnvelope) {
	baseCtx := p.drainCtx
	if item.spanCtx.IsValid() {
		baseCtx = trace.ContextWithSpanContext(baseCtx, item.spanCtx)
	}

	rpcCtx, cancel := context.WithTimeout(baseCtx, p.timeout)
	defer cancel()

	var span trace.Span
	if p.tracer != nil {
		rpcCtx, span = p.tracer.Start(rpcCtx, "permissions.GRPCPublisher.deliver")
		defer span.End()
		span.SetAttributes(
			attribute.String("rpc.system", "grpc"),
			attribute.String("rpc.service", "PermissionIngestionService"),
			attribute.Int("permission.operation_count", len(item.env.GetOperations())),
		)
	}

	if _, err := p.client.IngestPermissionUpdate(rpcCtx, item.env); err != nil {
		p.recordEvent(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageDelivery, 1)
		if span != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "failed to deliver permission envelope")
		}
		if p.logger != nil {
			p.logger.Errorf("failed to deliver permission envelope %s over gRPC: %v", item.env.GetMessageId(), err)
		}
		return
	}

	p.recordEvent(monitoring.PermissionEventResultSuccess, monitoring.PermissionEventStageDelivery, 1)
	if span != nil {
		span.SetStatus(codes.Ok, "permission envelope delivered")
	}
}

// Close stops accepting new envelopes, drains queued envelopes up to drainTimeout,
// cancels remaining in-flight RPCs and token requests after the deadline, waits
// boundedly for workers to exit, and closes the underlying gRPC connection.
// Close is safe to call multiple times.
func (p *GRPCPublisher) Close() error {
	p.closeOnce.Do(func() {
		p.mu.Lock()
		p.closed = true
		close(p.queue)
		p.mu.Unlock()

		done := make(chan struct{})
		go func() {
			p.wg.Wait()
			close(done)
		}()

		// Fit the post-cancel worker exit wait inside drainTimeout so Close never exceeds
		// the configured shutdown budget.
		postCancelWait := min(postCancelWorkerWait, p.drainTimeout/2)
		gracefulWait := p.drainTimeout - postCancelWait

		timer := time.NewTimer(gracefulWait)
		select {
		case <-done:
			timer.Stop()
		case <-timer.C:
			if p.drainCancel != nil {
				p.drainCancel()
			}
			waitTimer := time.NewTimer(postCancelWait)
			select {
			case <-done:
				waitTimer.Stop()
			case <-waitTimer.C:
				remaining := 0
				for range p.queue {
					remaining++
				}
				p.recordEvent(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageDelivery, remaining)
				if p.logger != nil {
					p.logger.Warnf("timed out waiting for gRPC permission workers to exit after cancellation (%d queued envelope(s) un-drained)", remaining)
				}
			}
		}

		if p.drainCancel != nil {
			p.drainCancel()
		}
		if p.conn != nil {
			p.closeErr = p.conn.Close()
		}
	})

	return p.closeErr
}

// recordEvent increments permission_events_total when the monitor supports EventRecorder.
func (p *GRPCPublisher) recordEvent(result, stage string, n int) {
	if p.recorder != nil && n > 0 {
		_ = p.recorder.IncPermissionEvents(result, stage, n)
	}
}
