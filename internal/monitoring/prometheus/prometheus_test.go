// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package prometheus

import (
	"testing"

	dto "github.com/prometheus/client_model/go"

	"github.com/canonical/hook-service/internal/logging"
)

func TestIncPermissionEvents(t *testing.T) {
	t.Run("uninitialized monitor returns error", func(t *testing.T) {
		m := &Monitor{}
		if err := m.IncPermissionEvents("success", "delivery", 1); err == nil {
			t.Fatal("expected error for uninitialized metric, got nil")
		}
	})

	t.Run("increments counter by envelope count", func(t *testing.T) {
		m := NewMonitor("hook-service-test-perm-events", logging.NewNoopLogger())

		if err := m.IncPermissionEvents("success", "delivery", 3); err != nil {
			t.Fatalf("IncPermissionEvents() error = %v", err)
		}
		if err := m.IncPermissionEvents("error", "write", 1); err != nil {
			t.Fatalf("IncPermissionEvents() error = %v", err)
		}
		if err := m.IncPermissionEvents("success", "delivery", 0); err != nil {
			t.Fatalf("IncPermissionEvents(n=0) error = %v", err)
		}

		var successMetric dto.Metric
		if err := m.permissionEvents.WithLabelValues("success", "delivery").Write(&successMetric); err != nil {
			t.Fatalf("Write(success,delivery) error = %v", err)
		}
		if got := successMetric.GetCounter().GetValue(); got != 3 {
			t.Errorf("permission_events_total{success,delivery} = %v, want 3", got)
		}

		var errorMetric dto.Metric
		if err := m.permissionEvents.WithLabelValues("error", "write").Write(&errorMetric); err != nil {
			t.Fatalf("Write(error,write) error = %v", err)
		}
		if got := errorMetric.GetCounter().GetValue(); got != 1 {
			t.Errorf("permission_events_total{error,write} = %v, want 1", got)
		}
	})
}
