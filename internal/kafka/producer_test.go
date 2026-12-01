// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package kafka

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	kafkago "github.com/segmentio/kafka-go"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
	"go.uber.org/mock/gomock"
	"google.golang.org/protobuf/proto"

	"github.com/canonical/hook-service/internal/monitoring"
)

//go:generate mockgen -build_flags=--mod=mod -package kafka -destination ./mock_tracing.go -source=../../internal/tracing/interfaces.go
//go:generate mockgen -build_flags=--mod=mod -package kafka -destination ./mock_monitor.go -source=../../internal/monitoring/interfaces.go
//go:generate mockgen -build_flags=--mod=mod -package kafka -destination ./mock_logger.go -source=../../internal/logging/interfaces.go
//go:generate mockgen -build_flags=--mod=mod -package kafka -destination ./mock_kafka.go -source=./interfaces.go

// Values a default deployment would derive. Declared here rather than in the package
// under test: internal/kafka holds no deployment-specific default by design.
const (
	testServiceName = "hook-service"
	testTopic       = "permissions.hook-service"
)

func TestPermissionPublisher_PublishWrite(t *testing.T) {
	tests := []struct {
		name        string
		subject     string
		relation    string
		object      string
		mockWriter  func(*MockKafkaWriterInterface)
		mockMonitor func(*MockMonitorInterface)
		wantErr     bool
		errMsg      string
	}{
		{
			name:     "successful publish write",
			subject:  "user:user-123",
			relation: "owner",
			object:   "group-in-claim:grp-456",
			mockWriter: func(w *MockKafkaWriterInterface) {
				w.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, msgs ...kafkago.Message) error {
					if len(msgs) != 1 {
						t.Fatalf("expected 1 message, got %d", len(msgs))
					}
					msg := msgs[0]
					if string(msg.Key) != "group-in-claim:grp-456" {
						t.Errorf("expected msg key 'group-in-claim:grp-456', got %q", string(msg.Key))
					}
					var env v1.PermissionUpdateEnvelope
					if err := proto.Unmarshal(msg.Value, &env); err != nil {
						t.Fatalf("failed to unmarshal proto envelope: %v", err)
					}
					if env.GetVersion() != "1" {
						t.Errorf("expected version '1', got %q", env.GetVersion())
					}
					if env.GetService() != "hook-service" {
						t.Errorf("expected service 'hook-service', got %q", env.GetService())
					}
					if env.GetMessageId() == "" {
						t.Errorf("expected non-empty message_id")
					}
					expectedPrefix := "user:user-123:owner:group-in-claim:grp-456:write:"
					if !strings.HasPrefix(env.GetIdempotencyKey(), expectedPrefix) {
						t.Errorf("expected idempotency_key starting with %q, got %q", expectedPrefix, env.GetIdempotencyKey())
					}
					if !strings.HasSuffix(env.GetIdempotencyKey(), env.GetMessageId()) {
						t.Errorf("expected idempotency_key ending with message_id %q, got %q", env.GetMessageId(), env.GetIdempotencyKey())
					}
					if env.GetEventTime() == nil {
						t.Errorf("expected non-nil event_time")
					}
					if len(env.GetOperations()) != 1 {
						t.Fatalf("expected 1 operation, got %d", len(env.GetOperations()))
					}
					op := env.GetOperations()[0]
					if op.GetOp() != v1.PermissionOp_PERMISSION_OP_WRITE {
						t.Errorf("expected PERMISSION_OP_WRITE, got %v", op.GetOp())
					}
					if op.GetSubject() != "user:user-123" {
						t.Errorf("expected subject 'user:user-123', got %q", op.GetSubject())
					}
					if op.GetRelation() != "owner" {
						t.Errorf("expected relation 'owner', got %q", op.GetRelation())
					}
					if op.GetObject() != "group-in-claim:grp-456" {
						t.Errorf("expected object 'group-in-claim:grp-456', got %q", op.GetObject())
					}
					return nil
				})
			},
			mockMonitor: func(m *MockMonitorInterface) {
				m.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "publish write failure from writer",
			subject:  "user:user-123",
			relation: "member",
			object:   "group-in-claim:grp-456",
			mockWriter: func(w *MockKafkaWriterInterface) {
				w.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).Return(errors.New("kafka connection refused"))
			},
			mockMonitor: func(m *MockMonitorInterface) {
				m.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(0)).Return(nil)
			},
			wantErr: true,
			errMsg:  "failed to publish permission operations",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockWriter := NewMockKafkaWriterInterface(ctrl)
			mockTracer := NewMockTracingInterface(ctrl)
			mockMonitor := NewMockMonitorInterface(ctrl)
			mockLogger := NewMockLoggerInterface(ctrl)

			noopTracer := noop.NewTracerProvider().Tracer("test")
			mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
				DoAndReturn(func(ctx context.Context, spanName string, opts ...any) (context.Context, any) {
					return noopTracer.Start(ctx, spanName)
				})

			if tt.mockWriter != nil {
				tt.mockWriter(mockWriter)
			}
			if tt.mockMonitor != nil {
				tt.mockMonitor(mockMonitor)
			}

			publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, mockTracer, mockMonitor, mockLogger)
			err := publisher.PublishWrite(t.Context(), tt.subject, tt.relation, tt.object)

			if (err != nil) != tt.wantErr {
				t.Fatalf("PublishWrite() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
			}
		})
	}
}

func TestPermissionPublisher_PublishDelete(t *testing.T) {
	tests := []struct {
		name        string
		subject     string
		relation    string
		object      string
		mockWriter  func(*MockKafkaWriterInterface)
		mockMonitor func(*MockMonitorInterface)
		wantErr     bool
		errMsg      string
	}{
		{
			name:     "successful publish delete",
			subject:  "user:user-789",
			relation: "member",
			object:   "group-in-claim:grp-456",
			mockWriter: func(w *MockKafkaWriterInterface) {
				w.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, msgs ...kafkago.Message) error {
					if len(msgs) != 1 {
						t.Fatalf("expected 1 message, got %d", len(msgs))
					}
					var env v1.PermissionUpdateEnvelope
					if err := proto.Unmarshal(msgs[0].Value, &env); err != nil {
						t.Fatalf("failed to unmarshal proto envelope: %v", err)
					}
					expectedPrefix := "user:user-789:member:group-in-claim:grp-456:delete:"
					if !strings.HasPrefix(env.GetIdempotencyKey(), expectedPrefix) {
						t.Errorf("expected idempotency_key starting with %q, got %q", expectedPrefix, env.GetIdempotencyKey())
					}
					if !strings.HasSuffix(env.GetIdempotencyKey(), env.GetMessageId()) {
						t.Errorf("expected idempotency_key ending with message_id %q, got %q", env.GetMessageId(), env.GetIdempotencyKey())
					}
					if len(env.GetOperations()) != 1 {
						t.Fatalf("expected 1 operation, got %d", len(env.GetOperations()))
					}
					op := env.GetOperations()[0]
					if op.GetOp() != v1.PermissionOp_PERMISSION_OP_DELETE {
						t.Errorf("expected PERMISSION_OP_DELETE, got %v", op.GetOp())
					}
					return nil
				})
			},
			mockMonitor: func(m *MockMonitorInterface) {
				m.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil)
			},
			wantErr: false,
		},
		{
			name:     "publish delete failure from writer",
			subject:  "user:user-789",
			relation: "member",
			object:   "group-in-claim:grp-456",
			mockWriter: func(w *MockKafkaWriterInterface) {
				w.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).Return(errors.New("kafka timeout"))
			},
			mockMonitor: func(m *MockMonitorInterface) {
				m.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(0)).Return(nil)
			},
			wantErr: true,
			errMsg:  "failed to publish permission operations",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockWriter := NewMockKafkaWriterInterface(ctrl)
			mockTracer := NewMockTracingInterface(ctrl)
			mockMonitor := NewMockMonitorInterface(ctrl)
			mockLogger := NewMockLoggerInterface(ctrl)

			noopTracer := noop.NewTracerProvider().Tracer("test")
			mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
				DoAndReturn(func(ctx context.Context, spanName string, opts ...any) (context.Context, any) {
					return noopTracer.Start(ctx, spanName)
				})

			if tt.mockWriter != nil {
				tt.mockWriter(mockWriter)
			}
			if tt.mockMonitor != nil {
				tt.mockMonitor(mockMonitor)
			}

			publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, mockTracer, mockMonitor, mockLogger)
			err := publisher.PublishDelete(t.Context(), tt.subject, tt.relation, tt.object)

			if (err != nil) != tt.wantErr {
				t.Fatalf("PublishDelete() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
			}
		})
	}
}

func TestPermissionPublisher_PublishOperations(t *testing.T) {
	t.Run("empty ops is noop", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockWriter := NewMockKafkaWriterInterface(ctrl)
		mockTracer := NewMockTracingInterface(ctrl)
		mockMonitor := NewMockMonitorInterface(ctrl)
		mockLogger := NewMockLoggerInterface(ctrl)

		publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, mockTracer, mockMonitor, mockLogger)
		err := publisher.PublishOperations(t.Context())
		if err != nil {
			t.Fatalf("expected nil error for empty ops, got %v", err)
		}
	})

	t.Run("batch operations in single envelope", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockWriter := NewMockKafkaWriterInterface(ctrl)
		mockTracer := NewMockTracingInterface(ctrl)
		mockMonitor := NewMockMonitorInterface(ctrl)
		mockLogger := NewMockLoggerInterface(ctrl)

		noopTracer := noop.NewTracerProvider().Tracer("test")
		mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
			DoAndReturn(func(ctx context.Context, spanName string, opts ...any) (context.Context, any) {
				return noopTracer.Start(ctx, spanName)
			})

		mockWriter.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, msgs ...kafkago.Message) error {
			if len(msgs) != 1 {
				t.Fatalf("expected 1 message, got %d", len(msgs))
			}
			var env v1.PermissionUpdateEnvelope
			if err := proto.Unmarshal(msgs[0].Value, &env); err != nil {
				t.Fatalf("failed to unmarshal proto envelope: %v", err)
			}
			if len(env.GetOperations()) != 2 {
				t.Fatalf("expected 2 operations, got %d", len(env.GetOperations()))
			}
			if env.Operations[0].Subject != "user:u1" || env.Operations[1].Subject != "user:u2" {
				t.Errorf("unexpected subjects in batch envelope: %+v", env.Operations)
			}
			if !strings.HasPrefix(env.GetIdempotencyKey(), "group-in-claim:grp-1:batch:") {
				t.Errorf("expected batch idempotency key prefix 'group-in-claim:grp-1:batch:', got %q", env.GetIdempotencyKey())
			}
			if !strings.HasSuffix(env.GetIdempotencyKey(), env.GetMessageId()) {
				t.Errorf("expected idempotency_key ending with message_id %q, got %q", env.GetMessageId(), env.GetIdempotencyKey())
			}
			return nil
		})

		mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil)

		publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, mockTracer, mockMonitor, mockLogger)
		err := publisher.PublishOperations(t.Context(),
			Operation{Op: v1.PermissionOp_PERMISSION_OP_WRITE, Subject: "user:u1", Relation: "member", Object: "group-in-claim:grp-1"},
			Operation{Op: v1.PermissionOp_PERMISSION_OP_WRITE, Subject: "user:u2", Relation: "member", Object: "group-in-claim:grp-1"},
		)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("batch operations produce identical batch hash prefix regardless of input order and unique keys", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockWriter := NewMockKafkaWriterInterface(ctrl)
		mockTracer := NewMockTracingInterface(ctrl)
		mockMonitor := NewMockMonitorInterface(ctrl)
		mockLogger := NewMockLoggerInterface(ctrl)

		noopTracer := noop.NewTracerProvider().Tracer("test")
		mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
			DoAndReturn(func(ctx context.Context, spanName string, opts ...any) (context.Context, any) {
				return noopTracer.Start(ctx, spanName)
			}).Times(2)

		var prefix1, prefix2, key1, key2 string
		mockWriter.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, msgs ...kafkago.Message) error {
			var env v1.PermissionUpdateEnvelope
			_ = proto.Unmarshal(msgs[0].Value, &env)
			parts := strings.Split(env.GetIdempotencyKey(), ":")
			if len(parts) >= 4 {
				prefix := strings.Join(parts[:len(parts)-1], ":")
				if prefix1 == "" {
					prefix1 = prefix
					key1 = env.GetIdempotencyKey()
				} else {
					prefix2 = prefix
					key2 = env.GetIdempotencyKey()
				}
			}
			return nil
		}).Times(2)

		mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil).Times(2)

		publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, mockTracer, mockMonitor, mockLogger)
		op1 := Operation{Op: v1.PermissionOp_PERMISSION_OP_WRITE, Subject: "user:u1", Relation: "member", Object: "group-in-claim:grp-1"}
		op2 := Operation{Op: v1.PermissionOp_PERMISSION_OP_WRITE, Subject: "user:u2", Relation: "member", Object: "group-in-claim:grp-1"}

		if err := publisher.PublishOperations(t.Context(), op1, op2); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := publisher.PublishOperations(t.Context(), op2, op1); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if prefix1 != prefix2 {
			t.Fatalf("expected identical batch hash prefix regardless of op order, got %q vs %q", prefix1, prefix2)
		}
		if key1 == key2 {
			t.Fatalf("expected unique idempotency keys across distinct publish calls, got identical key %q", key1)
		}
	})
}

func TestPermissionPublisher_Close(t *testing.T) {
	t.Run("successful close", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockWriter := NewMockKafkaWriterInterface(ctrl)
		mockWriter.EXPECT().Close().Return(nil)

		publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, nil, nil, nil)
		if err := publisher.Close(); err != nil {
			t.Fatalf("expected nil error on close, got: %v", err)
		}
	})

	t.Run("close error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockWriter := NewMockKafkaWriterInterface(ctrl)
		mockWriter.EXPECT().Close().Return(errors.New("failed to close writer"))

		publisher := NewPermissionPublisher(mockWriter, testServiceName, testTopic, nil, nil, nil)
		if err := publisher.Close(); err == nil {
			t.Fatalf("expected error on close, got nil")
		}
	})

	t.Run("nil writer close", func(t *testing.T) {
		publisher := NewPermissionPublisher(nil, testServiceName, testTopic, nil, nil, nil)
		if err := publisher.Close(); err != nil {
			t.Fatalf("expected nil error on close with nil writer, got: %v", err)
		}
	})
}

func TestNewKafkaWriter(t *testing.T) {
	t.Run("topic used verbatim", func(t *testing.T) {
		writer := NewKafkaWriter([]string{"localhost:9092"}, testTopic, nil)
		if writer.Topic != testTopic {
			t.Errorf("expected topic %q, got %q", testTopic, writer.Topic)
		}
		if !writer.Async {
			t.Errorf("expected Async true, got false")
		}
		if writer.RequiredAcks != kafkago.RequireNone {
			t.Errorf("expected RequiredAcks RequireNone, got %v", writer.RequiredAcks)
		}
		if writer.MaxAttempts != 10 {
			t.Errorf("expected MaxAttempts 10, got %d", writer.MaxAttempts)
		}
		if _, ok := writer.Balancer.(*kafkago.Hash); !ok {
			t.Errorf("expected Balancer to be *kafkago.Hash, got %T", writer.Balancer)
		}
		if writer.WriteTimeout != 2*time.Second {
			t.Errorf("expected WriteTimeout 2s, got %v", writer.WriteTimeout)
		}
		if writer.ReadTimeout != 1*time.Second {
			t.Errorf("expected ReadTimeout 1s, got %v", writer.ReadTimeout)
		}
		if writer.BatchTimeout != 10*time.Millisecond {
			t.Errorf("expected BatchTimeout 10ms, got %v", writer.BatchTimeout)
		}
		if writer.WriteBackoffMin != 100*time.Millisecond {
			t.Errorf("expected WriteBackoffMin 100ms, got %v", writer.WriteBackoffMin)
		}
		if writer.WriteBackoffMax != 500*time.Millisecond {
			t.Errorf("expected WriteBackoffMax 500ms, got %v", writer.WriteBackoffMax)
		}
	})

	t.Run("custom topic", func(t *testing.T) {
		writer := NewKafkaWriter([]string{"localhost:9092"}, "custom.topic", nil)
		if writer.Topic != "custom.topic" {
			t.Errorf("expected topic 'custom.topic', got %q", writer.Topic)
		}
	})

	t.Run("completion handler attached on kafka writer", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockLogger := NewMockLoggerInterface(ctrl)
		writer := NewKafkaWriter([]string{"localhost:9092"}, "", nil)

		mockLogger.EXPECT().Errorf(gomock.Any(), gomock.Any(), gomock.Any())

		_ = NewPermissionPublisher(writer, testServiceName, testTopic, nil, nil, mockLogger)
		if writer.Completion == nil {
			t.Fatal("expected completion handler to be set on kafka.Writer")
		}

		writer.Completion([]kafkago.Message{{}}, nil)
		writer.Completion([]kafkago.Message{{}}, errors.New("network failure"))
	})

	t.Run("nil transport argument leaves Transport nil", func(t *testing.T) {
		writer := NewKafkaWriter([]string{"localhost:9092"}, testTopic, nil)
		if writer.Transport != nil {
			t.Errorf("expected Transport nil, got %v", writer.Transport)
		}
	})

	t.Run("custom transport sets Transport without mutation", func(t *testing.T) {
		transport := &kafkago.Transport{IdleTimeout: 10 * time.Minute}
		writer := NewKafkaWriter([]string{"localhost:9092"}, testTopic, transport)
		if writer.Transport != transport {
			t.Errorf("expected Transport %v, got %v", transport, writer.Transport)
		}
		if transport.IdleTimeout != 10*time.Minute {
			t.Errorf("expected IdleTimeout 10m, got %v", transport.IdleTimeout)
		}
	})
}

func TestPermissionPublisher_DeclaredServiceIdentity(t *testing.T) {
	tests := []struct {
		name        string
		serviceName string
		wantService string
	}{
		{
			name:        "default identity",
			serviceName: testServiceName,
			wantService: "hook-service",
		},
		{
			name:        "portal identity",
			serviceName: "portal",
			wantService: "portal",
		},
		{
			name:        "empty identity is not substituted",
			serviceName: "",
			wantService: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockWriter := NewMockKafkaWriterInterface(ctrl)
			mockTracer := NewMockTracingInterface(ctrl)
			mockMonitor := NewMockMonitorInterface(ctrl)
			mockLogger := NewMockLoggerInterface(ctrl)

			noopTracer := noop.NewTracerProvider().Tracer("test")
			mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
				DoAndReturn(func(ctx context.Context, spanName string, opts ...any) (context.Context, any) {
					return noopTracer.Start(ctx, spanName)
				})
			mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil)

			mockWriter.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).
				DoAndReturn(func(ctx context.Context, msgs ...kafkago.Message) error {
					if len(msgs) != 1 {
						t.Fatalf("expected 1 message, got %d", len(msgs))
					}
					var env v1.PermissionUpdateEnvelope
					if err := proto.Unmarshal(msgs[0].Value, &env); err != nil {
						t.Fatalf("failed to unmarshal proto envelope: %v", err)
					}
					if env.GetService() != tt.wantService {
						t.Errorf("expected service %q, got %q", tt.wantService, env.GetService())
					}
					return nil
				})

			publisher := NewPermissionPublisher(mockWriter, tt.serviceName, testTopic, mockTracer, mockMonitor, mockLogger)
			if err := publisher.PublishWrite(t.Context(), "user:u1", "can_delete", "group:g1"); err != nil {
				t.Fatalf("PublishWrite() error = %v", err)
			}
		})
	}
}

func TestPermissionPublisher_ReportsConfiguredDestination(t *testing.T) {
	tests := []struct {
		name            string
		topic           string
		wantDestination string
	}{
		{
			name:            "default destination",
			topic:           testTopic,
			wantDestination: "permissions.hook-service",
		},
		{
			name:            "portal destination",
			topic:           "permissions.portal",
			wantDestination: "permissions.portal",
		},
		{
			name:            "empty destination is not substituted",
			topic:           "",
			wantDestination: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockWriter := NewMockKafkaWriterInterface(ctrl)
			mockTracer := NewMockTracingInterface(ctrl)
			mockMonitor := NewMockMonitorInterface(ctrl)
			mockLogger := NewMockLoggerInterface(ctrl)

			// A noop span discards attributes, so record through the SDK instead.
			recorder := tracetest.NewSpanRecorder()
			provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
			sdkTracer := provider.Tracer("test")

			mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
				DoAndReturn(func(ctx context.Context, spanName string, opts ...any) (context.Context, any) {
					return sdkTracer.Start(ctx, spanName)
				})
			mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil)
			mockWriter.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).Return(nil)

			publisher := NewPermissionPublisher(mockWriter, testServiceName, tt.topic, mockTracer, mockMonitor, mockLogger)
			if err := publisher.PublishWrite(t.Context(), "user:u1", "can_delete", "group:g1"); err != nil {
				t.Fatalf("PublishWrite() error = %v", err)
			}

			ended := recorder.Ended()
			if len(ended) != 1 {
				t.Fatalf("expected 1 recorded span, got %d", len(ended))
			}

			attrs := ended[0].Attributes()
			i := slices.IndexFunc(attrs, func(kv attribute.KeyValue) bool {
				return kv.Key == "messaging.destination"
			})
			if i < 0 {
				t.Fatalf("messaging.destination attribute not set on span")
			}
			if got := attrs[i].Value.AsString(); got != tt.wantDestination {
				t.Errorf("messaging.destination = %q, want %q", got, tt.wantDestination)
			}
		})
	}
}

type testEventRecorderMonitor struct {
	*MockMonitorInterface
	counts map[string]int
}

func (m *testEventRecorderMonitor) IncPermissionEvents(result, stage string, n int) error {
	m.counts[result+":"+stage] += n
	return nil
}

func TestPermissionPublisherChunkingAndMetrics(t *testing.T) {
	t.Run("chunks >100 operations into multiple kafka messages", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTracer := NewMockTracingInterface(ctrl)
		mockMonitor := &testEventRecorderMonitor{
			MockMonitorInterface: NewMockMonitorInterface(ctrl),
			counts:               make(map[string]int),
		}
		mockLogger := NewMockLoggerInterface(ctrl)
		mockWriter := NewMockKafkaWriterInterface(ctrl)

		mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
			Return(t.Context(), noop.Span{})
		mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(1)).Return(nil)

		var gotMsgs []kafkago.Message
		mockWriter.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, msgs ...kafkago.Message) error {
			gotMsgs = append(gotMsgs, msgs...)
			return nil
		})

		ops := make([]Operation, 150)
		for i := range ops {
			obj := "group:big"
			if i >= 100 {
				obj = "group:other"
			}
			ops[i] = Operation{
				Op:       v1.PermissionOp_PERMISSION_OP_WRITE,
				Subject:  "user:1",
				Relation: "member",
				Object:   obj,
			}
		}

		pub := NewPermissionPublisher(mockWriter, "portal", "permissions.portal", mockTracer, mockMonitor, mockLogger)
		if err := pub.PublishOperations(t.Context(), ops...); err != nil {
			t.Fatalf("PublishOperations(150) error = %v", err)
		}
		if len(gotMsgs) != 2 {
			t.Fatalf("got %d kafka messages, want 2 (100 + 50)", len(gotMsgs))
		}
		wantOpCounts := []int{100, 50}
		msgIDs := make([]string, len(gotMsgs))
		for i, msg := range gotMsgs {
			if got := string(msg.Key); got != "group:big" {
				t.Errorf("chunk %d partition key = %q, want %q", i, got, "group:big")
			}
			var env v1.PermissionUpdateEnvelope
			if err := proto.Unmarshal(msg.Value, &env); err != nil {
				t.Fatalf("chunk %d proto.Unmarshal() error = %v", i, err)
			}
			if got := len(env.GetOperations()); got != wantOpCounts[i] {
				t.Errorf("chunk %d operations count = %d, want %d", i, got, wantOpCounts[i])
			}
			if env.GetMessageId() == "" {
				t.Errorf("chunk %d has empty message_id", i)
			}
			msgIDs[i] = env.GetMessageId()
		}
		if msgIDs[0] == msgIDs[1] {
			t.Errorf("chunk message_ids must be distinct, both were %q", msgIDs[0])
		}
	})

	t.Run("records write error and completion delivery metrics", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		mockTracer := NewMockTracingInterface(ctrl)
		mockMonitor := &testEventRecorderMonitor{
			MockMonitorInterface: NewMockMonitorInterface(ctrl),
			counts:               make(map[string]int),
		}
		mockLogger := NewMockLoggerInterface(ctrl)
		mockWriter := NewMockKafkaWriterInterface(ctrl)

		mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
			Return(t.Context(), noop.Span{})
		mockWriter.EXPECT().WriteMessages(gomock.Any(), gomock.Any()).Return(errors.New("broker down"))
		mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(0)).Return(nil)

		pub := NewPermissionPublisher(mockWriter, "hook-service", "permissions.hook-service", mockTracer, mockMonitor, mockLogger)
		if err := pub.PublishWrite(t.Context(), "user:1", "member", "group:1"); err == nil {
			t.Fatal("expected error on WriteMessages failure, got nil")
		}
		if got := mockMonitor.counts[monitoring.PermissionEventResultFailure+":"+monitoring.PermissionEventStageWrite]; got != 1 {
			t.Errorf("permission_events_total{failure,write} = %d, want 1", got)
		}

		// Verify proto.Marshal failure records failure at the marshal stage.
		mockTracer.EXPECT().Start(gomock.Any(), "kafka.PermissionPublisher.PublishOperations", gomock.Any()).
			Return(t.Context(), noop.Span{})
		mockMonitor.EXPECT().SetDependencyAvailability(map[string]string{"component": "kafka"}, float64(0)).Return(nil)
		if err := pub.PublishWrite(t.Context(), "user:\xff", "member", "group:1"); err == nil {
			t.Fatal("expected error on proto.Marshal failure for invalid UTF-8, got nil")
		}
		if got := mockMonitor.counts[monitoring.PermissionEventResultFailure+":"+monitoring.PermissionEventStageMarshal]; got != 1 {
			t.Errorf("permission_events_total{failure,marshal} = %d, want 1", got)
		}

		// Verify kafka.Writer Completion callback records batch delivery metrics.
		kw := NewKafkaWriter([]string{"localhost:9092"}, "permissions.hook-service", nil)
		t.Cleanup(func() { _ = kw.Close() })
		mockLogger.EXPECT().Errorf(gomock.Any(), gomock.Any(), gomock.Any()).Times(1)
		_ = NewPermissionPublisher(kw, "hook-service", "permissions.hook-service", mockTracer, mockMonitor, mockLogger)

		kw.Completion([]kafkago.Message{{}, {}, {}}, nil)
		kw.Completion([]kafkago.Message{{}, {}}, errors.New("delivery failed"))
		if got := mockMonitor.counts[monitoring.PermissionEventResultSuccess+":"+monitoring.PermissionEventStageDelivery]; got != 3 {
			t.Errorf("permission_events_total{success,delivery} = %d, want 3", got)
		}
		if got := mockMonitor.counts[monitoring.PermissionEventResultFailure+":"+monitoring.PermissionEventStageDelivery]; got != 2 {
			t.Errorf("permission_events_total{failure,delivery} = %d, want 2", got)
		}
	})
}
