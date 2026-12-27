package ledger

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
)

type Request struct {
	Source      string `json:"source_account_id"`
	Destination string `json:"destination_account_id"`
	Amount      int64  `json:"amount_vnd"`
	Currency    string `json:"currency"`
}
type Result struct {
	ID   string `json:"transfer_id,omitempty"`
	Code string `json:"code"`
}

func ID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}
func Secret() string         { var b [32]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func Digest(s string) string { d := sha256.Sum256([]byte(s)); return hex.EncodeToString(d[:]) }

var uuid = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")

func ValidID(s string) bool { return uuid.MatchString(s) }
func Parse(b []byte) (r Request, err error) {
	invalid := errors.New("invalid transfer")
	d := json.NewDecoder(bytes.NewReader(b))
	if t, e := d.Token(); e != nil || t != json.Delim('{') {
		return r, invalid
	}
	fields := map[string]any{"amount_vnd": &r.Amount, "source_account_id": &r.Source, "destination_account_id": &r.Destination, "currency": &r.Currency}
	for d.More() {
		k, e := d.Token()
		if e != nil {
			return r, invalid
		}
		key, ok := k.(string)
		if !ok || fields[key] == nil || d.Decode(fields[key]) != nil {
			return r, invalid
		}
		delete(fields, key)
	}
	if _, e := d.Token(); e != nil || len(fields) != 0 || d.Decode(new(any)) != io.EOF || !ValidID(r.Source) || !ValidID(r.Destination) || r.Source == r.Destination || r.Amount <= 0 || r.Currency != "VND" {
		return r, invalid
	}
	return r, nil
}
