// Copyright 2025 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package monitoring

//go:generate mockgen -build_flags=--mod=mod -package monitoring -destination ./mock_monitor.go -source=./interfaces.go

// Permission event metric label values for permission_events_total{result, stage}.
const (
	PermissionEventResultSuccess = "success"
	PermissionEventResultFailure = "failure"

	PermissionEventStageMarshal  = "marshal"
	PermissionEventStageWrite    = "write"
	PermissionEventStageDelivery = "delivery"
)

type MonitorInterface interface {
	GetService() string
	SetResponseTimeMetric(map[string]string, float64) error
	SetDependencyAvailability(map[string]string, float64) error
}

// EventRecorder records permission envelope processing metrics by result and stage.
type EventRecorder interface {
	IncPermissionEvents(result, stage string, n int) error
}

