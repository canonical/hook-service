// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package envelope

import (
	"fmt"
	"strings"
	"testing"

	v1 "github.com/canonical/authorization-service/api/v1"
	"go.opentelemetry.io/otel/trace"
)

func TestBuildEnvelopes(t *testing.T) {
	makeOps := func(n int) []Operation {
		ops := make([]Operation, n)
		for i := range n {
			ops[i] = Operation{
				Op:       v1.PermissionOp_PERMISSION_OP_WRITE,
				Subject:  fmt.Sprintf("user:%d", i),
				Relation: "member",
				Object:   "group:eng",
			}
		}
		return ops
	}

	tests := []struct {
		name           string
		ops            []Operation
		wantChunks     int
		wantChunkSizes []int
	}{
		{name: "empty ops returns nil", ops: nil, wantChunks: 0},
		{name: "single op", ops: makeOps(1), wantChunks: 1, wantChunkSizes: []int{1}},
		{name: "exact boundary 100 ops", ops: makeOps(100), wantChunks: 1, wantChunkSizes: []int{100}},
		{name: "101 ops split into 100 + 1", ops: makeOps(101), wantChunks: 2, wantChunkSizes: []int{100, 1}},
		{name: "250 ops split into 100 + 100 + 50", ops: makeOps(250), wantChunks: 3, wantChunkSizes: []int{100, 100, 50}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			envs := BuildEnvelopes(t.Context(), "portal", tt.ops)
			if len(envs) != tt.wantChunks {
				t.Fatalf("len(BuildEnvelopes) = %d, want %d", len(envs), tt.wantChunks)
			}

			seenMsgIDs := make(map[string]bool)
			for i, env := range envs {
				if env.GetVersion() != SchemaVersion {
					t.Errorf("chunk %d Version = %q, want %q", i, env.GetVersion(), SchemaVersion)
				}
				if env.GetService() != "portal" {
					t.Errorf("chunk %d Service = %q, want %q", i, env.GetService(), "portal")
				}
				if len(env.GetOperations()) != tt.wantChunkSizes[i] {
					t.Errorf("chunk %d len(Operations) = %d, want %d", i, len(env.GetOperations()), tt.wantChunkSizes[i])
				}
				if env.GetMessageId() == "" || seenMsgIDs[env.GetMessageId()] {
					t.Errorf("chunk %d invalid or duplicate MessageId = %q", i, env.GetMessageId())
				}
				seenMsgIDs[env.GetMessageId()] = true
				if !strings.HasSuffix(env.GetIdempotencyKey(), ":"+env.GetMessageId()) {
					t.Errorf("chunk %d IdempotencyKey %q missing messageID suffix", i, env.GetIdempotencyKey())
				}
				if env.CorrelationId != nil {
					t.Errorf("chunk %d expected nil CorrelationId without span context, got %q", i, env.GetCorrelationId())
				}
			}
		})
	}
}

func TestBuildEnvelopesCorrelationIDAndDeleteKey(t *testing.T) {
	traceID, err := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	if err != nil {
		t.Fatalf("TraceIDFromHex error = %v", err)
	}
	spanID, err := trace.SpanIDFromHex("00f067aa0ba902b7")
	if err != nil {
		t.Fatalf("SpanIDFromHex error = %v", err)
	}
	ctx := trace.ContextWithSpanContext(t.Context(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    traceID,
		SpanID:     spanID,
		TraceFlags: trace.FlagsSampled,
	}))

	envs := BuildEnvelopes(ctx, "hook-service", []Operation{{
		Op:       v1.PermissionOp_PERMISSION_OP_DELETE,
		Subject:  "user:alice",
		Relation: "member",
		Object:   "group:admins",
	}})
	if len(envs) != 1 {
		t.Fatalf("len(envs) = %d, want 1", len(envs))
	}
	if envs[0].GetCorrelationId() != traceID.String() {
		t.Errorf("CorrelationId = %q, want %q", envs[0].GetCorrelationId(), traceID.String())
	}
	wantPrefix := "user:alice:member:group:admins:delete:"
	if !strings.HasPrefix(envs[0].GetIdempotencyKey(), wantPrefix) {
		t.Errorf("IdempotencyKey = %q, want prefix %q", envs[0].GetIdempotencyKey(), wantPrefix)
	}
}
