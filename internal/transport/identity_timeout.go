//go:build !race

package transport

import "time"

func identityTimeout(_ string) time.Duration { return 4 * time.Second }
