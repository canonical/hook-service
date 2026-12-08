// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package prometheus

import (
	"testing"

	dto "github.com/prometheus/client_model/go"

	"github.com/canonical/hook-service/internal/logging"
	"github.com/canonical/hook-service/internal/monitoring"
)

func TestIncPermissionEvents(t *testing.T) {
	t.Run("uninitialized monitor returns error", func(t *testing.T) {
		m := &Monitor{}
		if err := m.IncPermissionEvents(monitoring.PermissionEventResultSuccess, monitoring.PermissionEventStageDelivery, 1); err == nil {
			t.Fatal("expected error for uninitialized metric, got nil")
		}
	})

	t.Run("increments counter by envelope count", func(t *testing.T) {
		m := NewMonitor("hook-service-test-perm-events", logging.NewNoopLogger())

		if err := m.IncPermissionEvents(monitoring.PermissionEventResultSuccess, monitoring.PermissionEventStageDelivery, 3); err != nil {
			t.Fatalf("IncPermissionEvents() error = %v", err)
		}
		if err := m.IncPermissionEvents(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite, 1); err != nil {
			t.Fatalf("IncPermissionEvents() error = %v", err)
		}
		if err := m.IncPermissionEvents(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageMarshal, 2); err != nil {
			t.Fatalf("IncPermissionEvents() error = %v", err)
		}
		if err := m.IncPermissionEvents(monitoring.PermissionEventResultSuccess, monitoring.PermissionEventStageDelivery, 0); err != nil {
			t.Fatalf("IncPermissionEvents(n=0) error = %v", err)
		}

		var successMetric dto.Metric
		if err := m.permissionEvents.WithLabelValues(monitoring.PermissionEventResultSuccess, monitoring.PermissionEventStageDelivery).Write(&successMetric); err != nil {
			t.Fatalf("Write(success,delivery) error = %v", err)
		}
		if got := successMetric.GetCounter().GetValue(); got != 3 {
			t.Errorf("permission_events_total{success,delivery} = %v, want 3", got)
		}

		var writeFailureMetric dto.Metric
		if err := m.permissionEvents.WithLabelValues(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageWrite).Write(&writeFailureMetric); err != nil {
			t.Fatalf("Write(failure,write) error = %v", err)
		}
		if got := writeFailureMetric.GetCounter().GetValue(); got != 1 {
			t.Errorf("permission_events_total{failure,write} = %v, want 1", got)
		}

		var marshalFailureMetric dto.Metric
		if err := m.permissionEvents.WithLabelValues(monitoring.PermissionEventResultFailure, monitoring.PermissionEventStageMarshal).Write(&marshalFailureMetric); err != nil {
			t.Fatalf("Write(failure,marshal) error = %v", err)
		}
		if got := marshalFailureMetric.GetCounter().GetValue(); got != 2 {
			t.Errorf("permission_events_total{failure,marshal} = %v, want 2", got)
		}
	})
}
