// Copyright 2026 Canonical Ltd.
// SPDX-License-Identifier: AGPL-3.0-only

package grpcutil

import "context"

// TokenProvider acquires and invalidates bearer access tokens for gRPC RPCs.
type TokenProvider interface {
	Token(ctx context.Context) (string, error)
	InvalidateIfMatch(token string) bool
}

// credentialsRejectedError is an optional error capability implemented by token
// errors that carry a pre-sanitized Error() message and indicate whether the
// token endpoint rejected the caller's credentials. Declaring it here keeps
// grpcutil decoupled from OAuth2/HTTP packages; errors.As matches the first
// such error in the chain.
type credentialsRejectedError interface {
	error
	CredentialsRejected() bool
}
