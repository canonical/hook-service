// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package envelope

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"

	v1 "github.com/canonical/authorization-service/api/v1"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// SchemaVersion is the PermissionUpdateEnvelope payload schema version.
const SchemaVersion = "1"

// MaxOperationsPerEnvelope is the maximum number of operations packed into a single envelope.
const MaxOperationsPerEnvelope = 100

// Operation represents a single permission update operation.
type Operation struct {
	Op       v1.PermissionOp
	Subject  string
	Relation string
	Object   string
}

// EventRecorder records permission envelope processing metrics by result and stage.
type EventRecorder interface {
	IncPermissionEvents(result, stage string, n int) error
}

// BuildEnvelopes splits ops into PermissionUpdateEnvelope chunks of at most
// MaxOperationsPerEnvelope operations each, stamping serviceName, active OpenTelemetry
// trace ID (as correlation_id when valid), a unique message_id, and a per-chunk
// idempotency_key preserved across retries.
func BuildEnvelopes(ctx context.Context, serviceName string, ops []Operation) []*v1.PermissionUpdateEnvelope {
	if len(ops) == 0 {
		return nil
	}

	var correlationID *string
	if spanCtx := trace.SpanContextFromContext(ctx); spanCtx.HasTraceID() {
		correlationID = proto.String(spanCtx.TraceID().String())
	}

	numChunks := (len(ops) + MaxOperationsPerEnvelope - 1) / MaxOperationsPerEnvelope
	envelopes := make([]*v1.PermissionUpdateEnvelope, 0, numChunks)

	for start := 0; start < len(ops); start += MaxOperationsPerEnvelope {
		end := min(start+MaxOperationsPerEnvelope, len(ops))
		chunk := ops[start:end]

		messageID := uuid.New().String()
		idempotencyKey := buildIdempotencyKey(chunk, messageID)

		protoOps := make([]*v1.PermissionOperation, len(chunk))
		for i, op := range chunk {
			protoOps[i] = &v1.PermissionOperation{
				Op:       op.Op,
				Subject:  op.Subject,
				Relation: op.Relation,
				Object:   op.Object,
			}
		}

		envelopes = append(envelopes, &v1.PermissionUpdateEnvelope{
			Version:        SchemaVersion,
			Service:        serviceName,
			MessageId:      messageID,
			IdempotencyKey: idempotencyKey,
			CorrelationId:  correlationID,
			EventTime:      timestamppb.Now(),
			Operations:     protoOps,
		})
	}

	return envelopes
}

// buildIdempotencyKey constructs a per-chunk idempotency key preserving hook-service's
// single-operation and SHA-256 batch formats.
func buildIdempotencyKey(ops []Operation, messageID string) string {
	if len(ops) == 1 {
		opName := "write"
		if ops[0].Op == v1.PermissionOp_PERMISSION_OP_DELETE {
			opName = "delete"
		}
		return fmt.Sprintf("%s:%s:%s:%s:%s", ops[0].Subject, ops[0].Relation, ops[0].Object, opName, messageID)
	}

	opStrs := make([]string, len(ops))
	for i, op := range ops {
		opStrs[i] = fmt.Sprintf("%d:%s:%s:%s", op.Op, op.Subject, op.Relation, op.Object)
	}
	slices.Sort(opStrs)

	hasher := sha256.New()
	for _, s := range opStrs {
		hasher.Write([]byte(s + ";"))
	}
	hashHex := hex.EncodeToString(hasher.Sum(nil))
	return fmt.Sprintf("%s:batch:%s:%s", ops[0].Object, hashHex[:16], messageID)
}
