// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	v1 "github.com/canonical/authorization-service/api/v1"
	"google.golang.org/grpc"

	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/tracing"
)

type fakeIngestionClient struct {
	fn func(ctx context.Context, in *v1.PermissionUpdateEnvelope, opts ...grpc.CallOption) (*v1.IngestPermissionUpdateResponse, error)
}

func (f *fakeIngestionClient) IngestPermissionUpdate(
	ctx context.Context,
	in *v1.PermissionUpdateEnvelope,
	opts ...grpc.CallOption,
) (*v1.IngestPermissionUpdateResponse, error) {
	return f.fn(ctx, in, opts...)
}

type recordingMonitor struct {
	monitoring.MonitorInterface
	mu     sync.Mutex
	counts map[string]int
}

func newRecordingMonitor() *recordingMonitor {
	return &recordingMonitor{
		MonitorInterface: monitoring.NewNoopMonitor("test", logging.NewNoopLogger()),
		counts:           make(map[string]int),
	}
}

func (m *recordingMonitor) IncPermissionEvents(result, stage string, n int) error {
	m.mu.Lock()
	m.counts[result+":"+stage] += n
	m.mu.Unlock()
	return nil
}

func (m *recordingMonitor) get(result, stage string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.counts[result+":"+stage]
}

func TestGRPCPublisherHappyPathAndChunking(t *testing.T) {
	var mu sync.Mutex
	var received []*v1.PermissionUpdateEnvelope
	client := &fakeIngestionClient{
		fn: func(ctx context.Context, in *v1.PermissionUpdateEnvelope, opts ...grpc.CallOption) (*v1.IngestPermissionUpdateResponse, error) {
			mu.Lock()
			received = append(received, in)
			mu.Unlock()
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	}

	mon := newRecordingMonitor()
	pub := NewGRPCPublisher(t.Context(), client, &GRPCPublisherOptions{
		ServiceName: "portal",
		Workers:     2,
		QueueSize:   16,
		Timeout:     2 * time.Second,
	}, tracing.NewNoopTracer(), mon, logging.NewNoopLogger())

	// Empty batch is a no-op.
	if err := pub.PublishOperations(t.Context()); err != nil {
		t.Fatalf("PublishOperations(empty) error = %v", err)
	}

	// Single write + single delete + 150-op batch (2 chunks: 100 + 50).
	if err := pub.PublishWrite(t.Context(), "user:a", "member", "group:1"); err != nil {
		t.Fatalf("PublishWrite() error = %v", err)
	}
	if err := pub.PublishDelete(t.Context(), "user:b", "member", "group:1"); err != nil {
		t.Fatalf("PublishDelete() error = %v", err)
	}
	ops := make([]Operation, 150)
	for i := range ops {
		ops[i] = Operation{
			Op:       v1.PermissionOp_PERMISSION_OP_WRITE,
			Subject:  fmt.Sprintf("user:%d", i),
			Relation: "member",
			Object:   "group:batch",
		}
	}
	if err := pub.PublishOperations(t.Context(), ops...); err != nil {
		t.Fatalf("PublishOperations(150) error = %v", err)
	}

	// Close drains all 4 envelopes.
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	// Second Close is idempotent.
	if err := pub.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(received) != 4 {
		t.Fatalf("received %d envelopes, want 4", len(received))
	}
	for _, env := range received {
		if env.GetService() != "portal" {
			t.Errorf("envelope Service = %q, want portal", env.GetService())
		}
	}
	if got := mon.get("success", "delivery"); got != 4 {
		t.Errorf("permission_events_total{success,delivery} = %d, want 4", got)
	}
}

func TestGRPCPublisherClosedAndQueueFull(t *testing.T) {
	gate := make(chan struct{})
	started := make(chan struct{})
	client := &fakeIngestionClient{
		fn: func(ctx context.Context, in *v1.PermissionUpdateEnvelope, opts ...grpc.CallOption) (*v1.IngestPermissionUpdateResponse, error) {
			select {
			case <-started:
			default:
				close(started)
			}
			select {
			case <-gate:
				return &v1.IngestPermissionUpdateResponse{}, nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	}

	mon := newRecordingMonitor()
	pub := NewGRPCPublisher(t.Context(), client, &GRPCPublisherOptions{
		ServiceName:  "hook-service",
		Workers:      1,
		QueueSize:    1,
		Timeout:      2 * time.Second,
		DrainTimeout: 50 * time.Millisecond,
	}, tracing.NewNoopTracer(), mon, logging.NewNoopLogger())

	// First envelope blocks the single worker.
	if err := pub.PublishWrite(t.Context(), "user:1", "member", "group:1"); err != nil {
		t.Fatalf("first PublishWrite() error = %v", err)
	}
	<-started

	// Multi-chunk publish (250 ops = 3 chunks): 1 fits in QueueSize=1, remaining 2 hit ErrQueueFull.
	ops := make([]Operation, 250)
	for i := range ops {
		ops[i] = Operation{Op: v1.PermissionOp_PERMISSION_OP_WRITE, Subject: "user:x", Relation: "member", Object: "group:1"}
	}
	err := pub.PublishOperations(t.Context(), ops...)
	if !errors.Is(err, ErrQueueFull) {
		t.Fatalf("expected ErrQueueFull, got %v", err)
	}
	partialErr, ok := errors.AsType[*PartialEnqueueError](err)
	if !ok {
		t.Fatalf("expected *PartialEnqueueError, got %T (%v)", err, err)
	}
	if partialErr.Enqueued != 1 || partialErr.Total != 3 {
		t.Errorf("PartialEnqueueError = {Enqueued:%d, Total:%d}, want {1, 3}", partialErr.Enqueued, partialErr.Total)
	}
	if got := mon.get("error", "write"); got != 2 {
		t.Errorf("permission_events_total{error,write} = %d, want 2", got)
	}

	// Close hits DrainTimeout (50ms), cancels in-flight RPC, and drains remaining queued item as delivery error.
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	close(gate)

	if got := mon.get("error", "delivery"); got != 2 {
		t.Errorf("permission_events_total{error,delivery} = %d, want 2 (1 cancelled in-flight + 1 un-drained)", got)
	}

	// Publishing after Close returns ErrPublisherClosed and records write error.
	if err := pub.PublishWrite(t.Context(), "user:after", "member", "group:1"); !errors.Is(err, ErrPublisherClosed) {
		t.Fatalf("PublishWrite after Close = %v, want ErrPublisherClosed", err)
	}
	if got := mon.get("error", "write"); got != 3 {
		t.Errorf("permission_events_total{error,write} = %d, want 3", got)
	}
}

func TestGRPCPublisherConcurrentPublishAndClose(t *testing.T) {
	var delivered atomic.Int32
	client := &fakeIngestionClient{
		fn: func(ctx context.Context, in *v1.PermissionUpdateEnvelope, opts ...grpc.CallOption) (*v1.IngestPermissionUpdateResponse, error) {
			delivered.Add(1)
			return &v1.IngestPermissionUpdateResponse{}, nil
		},
	}

	pub := NewGRPCPublisher(t.Context(), client, &GRPCPublisherOptions{
		ServiceName: "hook-service",
		Workers:     4,
		QueueSize:   128,
		Timeout:     2 * time.Second,
	}, tracing.NewNoopTracer(), monitoring.NewNoopMonitor("test", logging.NewNoopLogger()), logging.NewNoopLogger())

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := range 5 {
				_ = pub.PublishWrite(t.Context(), fmt.Sprintf("user:%d-%d", idx, j), "member", "group:1")
			}
		}(i)
	}
	wg.Wait()

	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if delivered.Load() != 100 {
		t.Errorf("delivered = %d, want 100", delivered.Load())
	}
}
