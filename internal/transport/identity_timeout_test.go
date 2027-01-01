package transport

import (
	"testing"
	"time"
)

func TestIdentityDeadlines(t *testing.T) {
	for _, path := range []string{"/v1/auth/logout", "/v1/auth/reset", "/v1/admin/identities/test/lock", "/v1/auth/unknown"} {
		if got := identityTimeout(path); got != 4*time.Second {
			t.Errorf("%s deadline = %v", path, got)
		}
	}
}
