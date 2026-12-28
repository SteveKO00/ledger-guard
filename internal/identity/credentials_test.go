package identity

import (
	"strings"
	"testing"
)

func TestPassword(t *testing.T) {
	password := "synthetic test passphrase"
	a, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	b, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if a == b || strings.Contains(a, password) || !VerifyPassword(password, a) || !VerifyPassword(password, b) {
		t.Fatal("password encoding or verification failed")
	}
	for _, value := range []string{"", "unknown" + a, a + "$extra", prefix + "$zz$zz"} {
		if VerifyPassword(password, value) {
			t.Fatal("invalid encoding accepted")
		}
	}
	if VerifyPassword("different passphrase", a) {
		t.Fatal("wrong password accepted")
	}
	for _, value := range []string{"short", strings.Repeat("a", 1025), strings.Repeat("\xff", 16)} {
		if _, err := HashPassword(value); err == nil {
			t.Fatal("invalid password accepted")
		}
	}
}

func TestSession(t *testing.T) {
	a, digest, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	b, other, err := NewSession()
	if err != nil {
		t.Fatal(err)
	}
	got, err := SessionDigest(a)
	if err != nil || got != digest || a == b || digest == other || a == digest || len(digest) != 64 {
		t.Fatal("invalid session generation")
	}
	for _, value := range []string{"", strings.Repeat("z", 64), strings.Repeat("A", 64)} {
		if _, err := SessionDigest(value); err == nil {
			t.Fatal("malformed session accepted")
		}
	}
}
