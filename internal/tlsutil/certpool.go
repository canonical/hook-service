// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package tlsutil

import (
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"strings"
)

// LoadCertPool reads PEM-encoded CA certificates from caFile into a dedicated x509.CertPool.
// If caFile is empty or whitespace, it returns (nil, nil) so callers can fall back to the
// system truststore. The label parameter is included in error messages for context.
func LoadCertPool(caFile, label string) (*x509.CertPool, error) {
	trimmed := strings.TrimSpace(caFile)
	if trimmed == "" {
		return nil, nil
	}

	pemData, err := os.ReadFile(trimmed)
	if err != nil {
		if pathErr, ok := errors.AsType[*os.PathError](err); ok {
			return nil, fmt.Errorf("failed to read %s ca certificate file %q (path error: %v): %w", label, pathErr.Path, pathErr.Err, err)
		}
		return nil, fmt.Errorf("failed to read %s ca certificate file %q: %w", label, trimmed, err)
	}

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemData) {
		return nil, fmt.Errorf("failed to parse %s ca certificates from %q: no valid PEM certificates found", label, trimmed)
	}

	return pool, nil
}
