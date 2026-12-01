// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package permissions

import (
	"context"
	"errors"
	"fmt"

	"github.com/canonical/hook-service/internal/monitoring"
	"github.com/canonical/hook-service/internal/permissions/envelope"
)

// Operation represents a single permission update operation.
type Operation = envelope.Operation

// EventRecorder records permission envelope processing metrics by result and stage.
type EventRecorder = monitoring.EventRecorder

// Sentinel errors returned by publishers on non-blocking write drops.
var (
	ErrPublisherClosed = errors.New("permission publisher is closed")
	ErrQueueFull       = errors.New("permission publisher queue is full")
)

// PartialEnqueueError reports that a multi-chunk publish hit ErrQueueFull after
// enqueueing Enqueued out of Total chunks.
type PartialEnqueueError struct {
	Enqueued int
	Total    int
	Err      error
}

// Error returns a descriptive message including the partial enqueue count.
func (e *PartialEnqueueError) Error() string {
	return fmt.Sprintf("enqueued %d of %d permission envelopes: %v", e.Enqueued, e.Total, e.Err)
}

// Unwrap returns the underlying sentinel error (ErrQueueFull).
func (e *PartialEnqueueError) Unwrap() error {
	return e.Err
}

// Publisher publishes authorization permission updates to the configured transport.
type Publisher interface {
	PublishWrite(ctx context.Context, subject, relation, object string) error
	PublishDelete(ctx context.Context, subject, relation, object string) error
	PublishOperations(ctx context.Context, ops ...Operation) error
	Close() error
}
