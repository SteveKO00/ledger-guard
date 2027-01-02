//go:build race

package transport

import (
	"testing"
	"time"
)

// Race instrumentation can dominate the cost of a full password derivation.
// Only in-process tests get extra time. Even a race-built API keeps its limit.
func identityTimeout(path string) time.Duration {
	if testing.Testing() {
		switch path {
		case "/v1/auth/register", "/v1/auth/login":
			return 15 * time.Second
		case "/v1/auth/password":
			// Password rotation verifies the old password and derives the new hash.
			return 30 * time.Second
		}
	}
	return 4 * time.Second
}
