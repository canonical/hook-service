// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package tlsutil

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func generateTestCertPEM(t *testing.T) []byte {
	t.Helper()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("ecdsa.GenerateKey() error = %v", err)
	}

	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatalf("x509.CreateCertificate() error = %v", err)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: der,
	})
}

func TestLoadCertPool(t *testing.T) {
	t.Run("empty path returns nil pool", func(t *testing.T) {
		pool, err := LoadCertPool("   ", "test")
		if err != nil {
			t.Fatalf("LoadCertPool() error = %v", err)
		}
		if pool != nil {
			t.Errorf("expected nil pool for empty path, got %v", pool)
		}
	})

	t.Run("valid PEM loads dedicated pool", func(t *testing.T) {
		caFile := filepath.Join(t.TempDir(), "ca.pem")
		if err := os.WriteFile(caFile, generateTestCertPEM(t), 0o600); err != nil {
			t.Fatalf("os.WriteFile() error = %v", err)
		}

		pool, err := LoadCertPool(caFile, "test")
		if err != nil {
			t.Fatalf("LoadCertPool() error = %v", err)
		}
		if pool == nil {
			t.Fatal("expected non-nil pool")
		}
	})

	t.Run("missing file returns wrapped path error with label", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.pem")
		pool, err := LoadCertPool(missing, "broker")
		if err == nil {
			t.Fatal("expected error for missing file, got nil")
		}
		if pool != nil {
			t.Errorf("expected nil pool on error, got %v", pool)
		}
		if pathErr, ok := errors.AsType[*os.PathError](err); !ok || pathErr == nil {
			t.Errorf("expected error to wrap *os.PathError, got %T (%v)", err, err)
		}
		if !strings.Contains(err.Error(), "broker") {
			t.Errorf("error = %q, want containing label %q", err.Error(), "broker")
		}
	})

	t.Run("invalid PEM returns descriptive error", func(t *testing.T) {
		badFile := filepath.Join(t.TempDir(), "bad.pem")
		if err := os.WriteFile(badFile, []byte("not a cert"), 0o600); err != nil {
			t.Fatalf("os.WriteFile() error = %v", err)
		}

		pool, err := LoadCertPool(badFile, "oauth")
		if err == nil {
			t.Fatal("expected error for invalid PEM, got nil")
		}
		if pool != nil {
			t.Errorf("expected nil pool on error, got %v", pool)
		}
		if !strings.Contains(err.Error(), "no valid PEM certificates found") {
			t.Errorf("error = %q, want containing %q", err.Error(), "no valid PEM certificates found")
		}
	})
}
