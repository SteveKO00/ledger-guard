package policy

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strconv"
)

// Load permits absent required fields only in the explicit local demo profile.
func Load(lookup func(string) (string, bool), lab bool) (Config, error) {
	c := Default()
	if v, set := lookup("LG_POLICY_VERSION"); (!set && !lab) || (set && v != c.Version) {
		return Config{}, errors.New("invalid LG_POLICY_VERSION")
	}
	for _, field := range []struct {
		name string
		dst  *int64
	}{{"LG_LIMIT", &c.Limit}, {"LG_RPM", &c.RPM}} {
		v, set := lookup(field.name)
		if !set && lab {
			continue
		}
		n, e := strconv.ParseInt(v, 10, 64)
		if !set || e != nil || n <= 0 || v[0] == '+' {
			return Config{}, errors.New("invalid " + field.name)
		}
		*field.dst = n
	}
	if v, set := lookup("LG_STRICT"); set {
		if v != "0" && v != "1" {
			return Config{}, errors.New("invalid LG_STRICT")
		}
		c.Strict = v == "1"
	}
	return c, nil
}
func (c Config) AuditID() string {
	if !c.Valid() {
		return "invalid"
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d/%d/%t", c.Limit, c.RPM, c.Strict)))
	return fmt.Sprintf("%s-%x", c.Version, sum[:12])
}
