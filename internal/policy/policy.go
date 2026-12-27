package policy

import "math"

type Config struct {
	Limit, RPM int64
	Version    string
	Strict     bool
}

func Default() Config        { return Config{500000, 30, "lab-v1", false} }
func (c Config) Valid() bool { return c.Limit > 0 && c.RPM > 0 && c.Version == "lab-v1" }
func (c Config) Decide(n, from, to int64, frozen bool) string {
	switch {
	case !c.Valid():
		return "POLICY_INVALID"
	case frozen:
		return "FROZEN"
	case n > c.Limit:
		return "LIMIT_EXCEEDED"
	case from < n:
		return "INSUFFICIENT_FUNDS"
	case to > math.MaxInt64-n:
		return "OVERFLOW"
	}
	return "POSTED"
}
