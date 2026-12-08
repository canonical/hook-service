// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package kafka

import (
	"context"

	kafkago "github.com/segmentio/kafka-go"

	"github.com/canonical/hook-service/internal/permissions/envelope"
)

// Operation represents a single permission update operation.
type Operation = envelope.Operation

// KafkaWriterInterface defines the interface for low-level Kafka message writing.
type KafkaWriterInterface interface {
	WriteMessages(ctx context.Context, msgs ...kafkago.Message) error
	Close() error
}

// PermissionPublisherInterface publishes authorization permission updates to Kafka.
type PermissionPublisherInterface interface {
	PublishWrite(ctx context.Context, subject, relation, object string) error
	PublishDelete(ctx context.Context, subject, relation, object string) error
	PublishOperations(ctx context.Context, ops ...Operation) error
	Close() error
}
