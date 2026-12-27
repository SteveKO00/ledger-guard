package policy

import "testing"

func TestLoad(t *testing.T) {
	env := map[string]string{"LG_POLICY_VERSION": "lab-v1", "LG_LIMIT": "500000", "LG_RPM": "30"}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	c, e := Load(lookup, false)
	if e != nil || c != Default() {
		t.Fatal(c, e)
	}
	ids := map[string]bool{c.AuditID(): true}
	for _, k := range []string{"LG_LIMIT", "LG_RPM", "LG_POLICY_VERSION", "LG_STRICT"} {
		orig, exists := env[k]
		delete(env, k)
		if _, e := Load(lookup, false); (e != nil) != exists {
			t.Fatal(k)
		}
		if c, e := Load(lookup, true); e != nil || c != Default() {
			t.Fatal(k)
		}
		bad := []string{"", "-1", "true", "1.5", "+1", " 1", "9223372036854775808", "-9223372036854775809"}
		if k != "LG_STRICT" {
			bad = append(bad, "0")
		} else {
			bad = append(bad, "2")
		}
		for _, v := range bad {
			env[k] = v
			for _, lab := range []bool{true, false} {
				if _, e := Load(lookup, lab); e == nil || e.Error() != "invalid "+k {
					t.Fatal(k, v, e)
				}
			}
		}
		if k != "LG_POLICY_VERSION" {
			env[k] = "9223372036854775807"
			if !exists {
				env[k] = "0"
				if v, e := Load(lookup, false); e != nil || v != c {
					t.Fatal(k)
				}
				env[k] = "1"
			}
			v, e := Load(lookup, false)
			if e != nil || ids[v.AuditID()] {
				t.Fatal(k, e)
			}
			ids[v.AuditID()] = true
		}
		if exists {
			env[k] = orig
		} else {
			delete(env, k)
		}
	}
}
