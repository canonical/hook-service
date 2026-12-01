// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package kafka

import (
	"crypto/tls"

	"github.com/canonical/hook-service/internal/tlsutil"
)

// BuildBrokerTLSConfig constructs a TLS configuration for Kafka broker transport.
// If caFile is non-empty, a dedicated certificate pool is created containing only the
// certificates from that file, guaranteeing truststore isolation without polluting system pools.
// If caFile is empty, RootCAs remains nil to fall back to the host system truststore.
func BuildBrokerTLSConfig(caFile string, insecureSkipVerify bool) (*tls.Config, error) {
	pool, err := tlsutil.LoadCertPool(caFile, "broker")
	if err != nil {
		return nil, err
	}

	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecureSkipVerify,
		RootCAs:            pool,
	}, nil
}
