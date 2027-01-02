//go:build !race

package transport

import (
	"testing"
	"time"
)

func TestPasswordRequestDeadlines(t *testing.T) {
	for _, path := range []string{"/v1/auth/login", "/v1/auth/register", "/v1/auth/password"} {
		if got := identityTimeout(path); got != 4*time.Second {
			t.Errorf("%s deadline = %v", path, got)
		}
	}
}
