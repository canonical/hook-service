// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

type recordingLogger struct {
	logging.LoggerInterface
	mu    sync.Mutex
	warns []string
}

func newRecordingLogger() *recordingLogger {
	return &recordingLogger{
		LoggerInterface: logging.NewNoopLogger(),
	}
}

func (l *recordingLogger) Warnf(format string, args ...interface{}) {
	l.mu.Lock()
	l.warns = append(l.warns, fmt.Sprintf(format, args...))
	l.mu.Unlock()
}

func (l *recordingLogger) warnings() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]string, len(l.warns))
	copy(out, l.warns)
	return out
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
	if got := mon.get(monitoring.PermissionEventResultSuccess, monitoring.PermissionEventStageDelivery); got != 4 {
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
	log := newRecordingLogger()
	pub := NewGRPCPublisher(t.Context(), client, &GRPCPublisherOptions{
		ServiceName:  "hook-service",
		Workers:      1,
		QueueSize:    1,
		Timeout:      2 * time.Second,
		DrainTimeout: 200 * time.Millisecond,
	}, tracing.NewNoopTracer(), mon, log)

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
	if got := mon.get(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite); got != 2 {
		t.Errorf("permission_events_total{failure,write} = %d, want 2", got)
	}

	// Close hits DrainTimeout (200ms), cancels in-flight RPC, and drains remaining queued item as delivery failure.
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	close(gate)

	if got := mon.get(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageDelivery); got != 2 {
		t.Errorf("permission_events_total{failure,delivery} = %d, want 2 (1 cancelled in-flight + 1 un-drained)", got)
	}

	warns := log.warnings()
	if len(warns) != 1 {
		t.Fatalf("warnings = %v, want 1 drop warning", warns)
	}
	const dropPrefix = "dropping queued permission envelope "
	const dropSuffix = ": drain deadline exceeded"
	if !strings.HasPrefix(warns[0], dropPrefix) || !strings.HasSuffix(warns[0], dropSuffix) {
		t.Errorf("warning = %q, want %q<message_id>%q", warns[0], dropPrefix, dropSuffix)
	} else if msgID := strings.TrimSuffix(strings.TrimPrefix(warns[0], dropPrefix), dropSuffix); msgID == "" {
		t.Errorf("warning = %q, expected non-empty message_id", warns[0])
	}

	// Publishing after Close returns ErrPublisherClosed and records write error
	// for the computed envelope chunk count without building envelopes.
	if err := pub.PublishWrite(t.Context(), "user:after", "member", "group:1"); !errors.Is(err, ErrPublisherClosed) {
		t.Fatalf("PublishWrite after Close = %v, want ErrPublisherClosed", err)
	}
	if got := mon.get(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite); got != 3 {
		t.Errorf("permission_events_total{failure,write} = %d, want 3", got)
	}
	if err := pub.PublishOperations(t.Context(), ops...); !errors.Is(err, ErrPublisherClosed) {
		t.Fatalf("PublishOperations(250) after Close = %v, want ErrPublisherClosed", err)
	}
	if got := mon.get(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite); got != 6 {
		t.Errorf("permission_events_total{failure,write} = %d, want 6 (3 prior + 3 closed chunks)", got)
	}
}

func TestGRPCPublisherCloseTimeoutBoundAndQueueDrain(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	client := &fakeIngestionClient{
		fn: func(ctx context.Context, in *v1.PermissionUpdateEnvelope, opts ...grpc.CallOption) (*v1.IngestPermissionUpdateResponse, error) {
			select {
			case <-started:
			default:
				close(started)
			}
			// Deliberately ignore ctx.Done() to exercise the post-cancel waitTimer.C path.
			<-release
			return nil, errors.New("rpc unblocked after close")
		},
	}

	const drainTimeout = 200 * time.Millisecond
	mon := newRecordingMonitor()
	log := newRecordingLogger()
	pub := NewGRPCPublisher(t.Context(), client, &GRPCPublisherOptions{
		ServiceName:  "hook-service",
		Workers:      1,
		QueueSize:    4,
		Timeout:      5 * time.Second,
		DrainTimeout: drainTimeout,
	}, tracing.NewNoopTracer(), mon, log)

	// Block the single worker on the first envelope.
	if err := pub.PublishWrite(t.Context(), "user:in-flight", "member", "group:1"); err != nil {
		t.Fatalf("PublishWrite(in-flight) error = %v", err)
	}
	<-started

	// Queue 3 additional envelopes that will remain un-drained when waitTimer.C fires.
	for i := range 3 {
		if err := pub.PublishWrite(t.Context(), fmt.Sprintf("user:queued-%d", i), "member", "group:1"); err != nil {
			t.Fatalf("PublishWrite(queued-%d) error = %v", i, err)
		}
	}

	start := time.Now()
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	elapsed := time.Since(start)

	// DrainTimeout (200ms) <= postCancelWorkerWait (2s): Close must split DrainTimeout
	// (100ms graceful + 100ms post-cancel) rather than waiting 2*DrainTimeout (400ms).
	const maxAllowed = drainTimeout + 150*time.Millisecond
	if elapsed >= maxAllowed {
		t.Errorf("Close() took %v, want < %v (DrainTimeout=%v)", elapsed, maxAllowed, drainTimeout)
	}

	// Close() must have drained all 3 queued envelopes and recorded them once.
	if got := mon.get(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageDelivery); got != 3 {
		t.Errorf("permission_events_total{failure,delivery} immediately after Close = %d, want 3", got)
	}

	// Unblock the stuck worker and wait for it to exit; it must not re-read or
	// double-count the 3 envelopes already drained from p.queue.
	close(release)
	pub.wg.Wait()

	if got := mon.get(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageDelivery); got != 4 {
		t.Errorf("permission_events_total{failure,delivery} after worker exit = %d, want 4 (3 drained + 1 in-flight)", got)
	}

	warns := log.warnings()
	if len(warns) != 1 {
		t.Fatalf("warnings = %v, want 1 un-drained timeout warning", warns)
	}
	if !strings.Contains(warns[0], "3 queued envelope(s) un-drained") {
		t.Errorf("warning = %q, want substring %q", warns[0], "3 queued envelope(s) un-drained")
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

	const (
		producers          = 20
		writesPerProducer  = 20
		totalWriteAttempts = producers * writesPerProducer
	)

	pub := NewGRPCPublisher(t.Context(), client, &GRPCPublisherOptions{
		ServiceName: "hook-service",
		Workers:     4,
		QueueSize:   totalWriteAttempts,
		Timeout:     2 * time.Second,
	}, tracing.NewNoopTracer(), monitoring.NewNoopMonitor("test", logging.NewNoopLogger()), logging.NewNoopLogger())

	var (
		ready      sync.WaitGroup
		wg         sync.WaitGroup
		enqueued   atomic.Int32
		closedErrs atomic.Int32
	)
	ready.Add(producers)
	for i := range producers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ready.Done()
			for j := range writesPerProducer {
				err := pub.PublishWrite(t.Context(), fmt.Sprintf("user:%d-%d", idx, j), "member", "group:1")
				switch {
				case err == nil:
					enqueued.Add(1)
				case errors.Is(err, ErrPublisherClosed):
					closedErrs.Add(1)
				default:
					t.Errorf("unexpected PublishWrite error: %v", err)
				}
			}
		}(i)
	}

	// Wait until all producer goroutines are running, then Close while they publish concurrently.
	ready.Wait()
	if err := pub.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	wg.Wait()

	if got := enqueued.Load() + closedErrs.Load(); got != totalWriteAttempts {
		t.Errorf("enqueued (%d) + closedErrs (%d) = %d, want %d", enqueued.Load(), closedErrs.Load(), got, totalWriteAttempts)
	}
	if delivered.Load() != enqueued.Load() {
		t.Errorf("delivered = %d, want %d (all enqueued envelopes must drain before Close returns)", delivered.Load(), enqueued.Load())
	}
}
