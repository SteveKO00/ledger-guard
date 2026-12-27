package tests

import (
	"context"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestStartup(t *testing.T) {
	f := setup(t)
	bin := t.TempDir() + "/api"
	if b, e := exec.Command("go", "build", "-o", bin, "../cmd/api").CombinedOutput(); e != nil {
		t.Fatalf("build: %s", b)
	}
	for _, port := range []string{"8080", "9091"} {
		l, e := net.Listen("tcp", "127.0.0.1:"+port)
		check(t, e)
		defer l.Close()
	}
	const counts = "SELECT (SELECT count(*) FROM entries)+(SELECT count(*) FROM transfers)+(SELECT count(*) FROM outbox)+(SELECT count(*) FROM audit_events)"
	var before int64
	check(t, f.db.QueryRow(counts).Scan(&before))
	for _, bad := range []string{"LG_LIMIT=9223372036854775808", "LG_RPM=9223372036854775808", "LG_STRICT=true", "LG_STRICT=", "LG_POLICY_VERSION=canary", "LG_LIMIT=0", "LG_RPM=-1"} {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		c := exec.CommandContext(ctx, bin)
		c.Env = append(c.Environ(), "LG_POLICY_VERSION=lab-v1", "LG_LIMIT=500000", "LG_RPM=30", "LG_STRICT=0", bad)
		b, e := c.CombinedOutput()
		cancel()
		field, _, _ := strings.Cut(bad, "=")
		if e == nil || !strings.HasSuffix(string(b), "invalid "+field+"\n") || strings.Contains(string(b), "listener") || strings.Contains(string(b), "canary") {
			t.Errorf("%s: %s", field, b)
		}
		f.expect(t, before, counts)
	}
}
