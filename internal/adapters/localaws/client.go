// Package localaws supports one loopback emulator. No default provider chain,
// environment proxy, metadata lookup, redirects or remote endpoint discovery.
package localaws

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/SteveKO00/ledger-guard/internal/ledger"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const Endpoint = "https://127.0.0.1:9297"

type Client struct {
	http *http.Client
	cred aws.Credentials
}

func ValidQueue(q string) bool {
	u, e := url.Parse(q)
	return e == nil && u.Scheme == "https" && u.Host == "127.0.0.1:9297" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && len(u.Path) > 1 && !strings.Contains(u.Path, "..") && !strings.Contains(u.Path, "//")
}
func New() (*Client, error) {
	if os.Getenv("AWS_ENDPOINT_URL") != Endpoint || os.Getenv("AWS_EC2_METADATA_DISABLED") != "true" {
		return nil, errors.New("local emulator required")
	}
	path := os.Getenv("AWS_SHARED_CREDENTIALS_FILE")
	if !strings.HasSuffix(path, "/.aws/emulator/9297/emulator_credentials") {
		return nil, errors.New("isolated credentials required")
	}
	root, e := os.OpenRoot(strings.TrimSuffix(path, "/emulator_credentials"))
	if e != nil {
		return nil, errors.New("invalid emulator root")
	}
	defer root.Close()
	data, e := root.ReadFile("emulator_credentials")
	if e != nil {
		return nil, errors.New("credentials unavailable")
	}
	cred := aws.Credentials{}
	for _, line := range strings.Split(string(data), "\n") {
		k, v, _ := strings.Cut(line, "=")
		switch strings.TrimSpace(k) {
		case "aws_access_key_id":
			cred.AccessKeyID = strings.TrimSpace(v)
		case "aws_secret_access_key":
			cred.SecretAccessKey = strings.TrimSpace(v)
		}
	}
	if !cred.HasKeys() {
		return nil, errors.New("credentials missing")
	}
	ca, e := root.ReadFile("ca.pem")
	pool := x509.NewCertPool()
	if e != nil || !pool.AppendCertsFromPEM(ca) {
		return nil, errors.New("emulator CA unavailable")
	}
	return &Client{&http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}, cred}, nil
}

type Status int

func (s Status) Error() string { return fmt.Sprintf("emulator HTTP %d", s) }
func (c *Client) call(ctx context.Context, service, op, method, path string, b []byte) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, method, Endpoint+path, bytes.NewReader(b))
	if e != nil {
		return nil, errors.New("bad request")
	}
	if service == "sqs" {
		req.Header.Set("Content-Type", "application/x-amz-json-1.0")
		req.Header.Set("X-Amz-Target", "AmazonSQS."+op)
	}
	digest := ledger.Digest(string(b))
	req.Header.Set("X-Amz-Content-Sha256", digest)
	if e = v4.NewSigner().SignHTTP(ctx, c.cred, req, digest, service, "us-east-1", time.Now().UTC()); e != nil {
		return nil, errors.New("signing failure")
	}
	resp, e := c.http.Do(req)
	if e != nil {
		return nil, errors.New("local transport failure")
	}
	defer resp.Body.Close()
	out, e := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		if service == "sqs" && resp.StatusCode == 400 && (bytes.Contains(out, []byte("NonExistentQueue")) || bytes.Contains(out, []byte("QueueDoesNotExist")) || bytes.Contains(out, []byte("RequestThrottled"))) {
			return nil, Status(503)
		}
		return nil, Status(resp.StatusCode)
	}
	return out, e
}
func (c *Client) Object(ctx context.Context, method, key string, b []byte) ([]byte, error) {
	return c.call(ctx, "s3", "", method, "/"+key, b)
}

type Args map[string]any
type Message struct{ Body, ReceiptHandle string }
type Result struct {
	QueueUrl   string
	Messages   []Message
	Attributes map[string]string
}

func (c *Client) Queue(ctx context.Context, op string, a Args) (r Result, err error) {
	if op != "CreateQueue" && op != "ListQueues" {
		q, ok := a["QueueUrl"].(string)
		if !ok || !ValidQueue(q) {
			return r, errors.New("unsafe queue endpoint")
		}
	}
	b, e := json.Marshal(a)
	if e != nil {
		return r, e
	}
	out, e := c.call(ctx, "sqs", op, "POST", "/", b)
	if e != nil {
		return r, e
	}
	if len(out) > 0 {
		if e = json.Unmarshal(out, &r); e != nil {
			return r, errors.New("invalid queue response")
		}
	}
	if op == "CreateQueue" && !ValidQueue(r.QueueUrl) {
		return Result{}, errors.New("unexpected queue endpoint")
	}
	return r, nil
}
