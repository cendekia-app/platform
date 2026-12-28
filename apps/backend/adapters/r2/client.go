// Package r2 stores temporary uploads and their verified copies in the files bucket.
package r2

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Client struct {
	host, bucket, access, secret string
	clock                        value.Clock
	http                         *http.Client
}

var (
	account    = regexp.MustCompile("^[a-f0-9]{32}$")
	bucketName = regexp.MustCompile("^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$")
	logoKey    = regexp.MustCompile("^units/[a-f0-9-]{36}/unit_logo/[a-f0-9-]{36}$")
	durable    = regexp.MustCompile("^units/[a-f0-9-]{36}/[a-z][a-z_.]+/[a-f0-9-]{36}$")
	pending    = regexp.MustCompile("^uploads/[a-f0-9-]{36}/[a-f0-9-]{36}$")
	fileName   = regexp.MustCompile("^[a-z0-9][a-z0-9.-]{0,119}$")
	errInvalid = errors.New("invalid R2 object or expiry")
)

// New leaves storage disabled if entirely unset. A partial deployment fails closed.
func New(cfg config.Config, clock value.Clock) (*Client, error) {
	if cfg.R2AccountID == "" && cfg.R2FilesBucket == "" && cfg.R2AccessKeyID == "" && cfg.R2SecretAccessKey == "" {
		return nil, nil
	}
	if !account.MatchString(cfg.R2AccountID) || !bucketName.MatchString(cfg.R2FilesBucket) || cfg.R2AccessKeyID == "" || cfg.R2SecretAccessKey == "" {
		return nil, errors.New("invalid R2 configuration")
	}
	return &Client{host: cfg.R2AccountID + ".r2.cloudflarestorage.com", bucket: cfg.R2FilesBucket, access: cfg.R2AccessKeyID, secret: cfg.R2SecretAccessKey, clock: clock, http: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) SignUpload(_ context.Context, key, kind string, size int32, until time.Time) (string, error) {
	now := c.clock.Now().UTC()
	ttl := until.Sub(now.Truncate(time.Second))
	if !pending.MatchString(key) || !until.After(now) || ttl < time.Second || ttl > 10*time.Minute+time.Second || size <= 0 || strings.ContainsAny(kind, "\r\n") {
		return "", errInvalid
	}
	return c.sign(http.MethodPut, key, now, min(ttl, 10*time.Minute), kind, size), nil
}

func (c *Client) DownloadURL(_ context.Context, key string) (string, error) {
	if !durable.MatchString(key) {
		return "", errInvalid
	}
	return c.sign(http.MethodGet, key, c.clock.Now().UTC(), 15*time.Minute, "", 0), nil
}

// DownloadFile signs a permanent key like DownloadURL, for no longer than until, and makes the browser save it under name.
func (c *Client) DownloadFile(_ context.Context, key, name string, until time.Time) (string, error) {
	now := c.clock.Now().UTC()
	ttl := min(until.Sub(now), 15*time.Minute)
	if !durable.MatchString(key) || !fileName.MatchString(name) || ttl < time.Second {
		return "", errInvalid
	}
	return c.signNamed(http.MethodGet, key, now, ttl, "", 0, name), nil
}

// S3 Signature Version 4 query authentication, restricted to ASCII object keys.
// R2 uses the auto region. Browser PUTs bind both declared headers.
func (c *Client) sign(method, key string, now time.Time, ttl time.Duration, kind string, size int32) string {
	return c.signNamed(method, key, now, ttl, kind, size, "")
}

func (c *Client) signNamed(method, key string, now time.Time, ttl time.Duration, kind string, size int32, name string) string {
	const algorithm = "AWS4-HMAC-SHA256"
	day, stamp := now.Format("20060102"), now.Format("20060102T150405Z")
	scope := day + "/auto/s3/aws4_request"
	names, headers := "host", "host:"+c.host+"\n"
	if kind != "" {
		names = "content-length;content-type;host"
		headers = fmt.Sprintf("content-length:%d\ncontent-type:%s\n", size, kind) + headers
	}
	values := url.Values{
		"X-Amz-Algorithm": {algorithm}, "X-Amz-Credential": {c.access + "/" + scope},
		"X-Amz-Date": {stamp}, "X-Amz-Expires": {strconv.FormatInt(int64(ttl/time.Second), 10)}, "X-Amz-SignedHeaders": {names},
	}
	if name != "" {
		values.Set("response-content-disposition", `attachment; filename="`+name+`"`)
	}
	query := strings.ReplaceAll(values.Encode(), "+", "%20") // the signature needs %20 for a space
	path := "/" + c.bucket + "/" + key
	request := strings.Join([]string{method, path, query, headers, names, "UNSIGNED-PAYLOAD"}, "\n")
	toSign := fmt.Sprintf("%s\n%s\n%s\n%x", algorithm, stamp, scope, sha256.Sum256([]byte(request)))
	sig := []byte("AWS4" + c.secret)
	for _, part := range []string{day, "auto", "s3", "aws4_request", toSign} {
		mac := hmac.New(sha256.New, sig)
		mac.Write([]byte(part))
		sig = mac.Sum(nil)
	}
	return fmt.Sprintf("https://%s%s?%s&X-Amz-Signature=%x", c.host, path, query, sig)
}

// smallUpload is what fits in the usual ten seconds. A school's whole archive does not.
const smallUpload = 5 << 20

func (c *Client) request(ctx context.Context, method, key string, data []byte) (io.ReadCloser, error) {
	raw := c.sign(method, key, c.clock.Now().UTC(), time.Minute, "", 0)
	req, err := http.NewRequestWithContext(ctx, method, raw, bytes.NewReader(data))
	if err != nil {
		return nil, errInvalid
	}
	if method == http.MethodPut {
		req.Header.Set("Content-Type", http.DetectContentType(data))
	}
	client := *c.http
	if len(data) > smallUpload {
		client.Timeout = 5 * time.Minute
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, errors.New("R2 request failed")
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_ = res.Body.Close()
		return nil, fmt.Errorf("R2 %s status %d", method, res.StatusCode)
	}
	return res.Body, nil
}

func (c *Client) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !pending.MatchString(key) {
		return nil, errInvalid
	}
	return c.request(ctx, http.MethodGet, key, nil)
}

func (c *Client) Stage(ctx context.Context, _ pgx.Tx, key string, data []byte) error {
	if !durable.MatchString(key) {
		return errInvalid
	}
	body, err := c.request(ctx, http.MethodPut, key, data)
	if err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return fmt.Errorf("close R2 response: %w", err)
	}
	return nil
}

// Delete removes a pending upload or an abandoned staged object. The caller
// proves a permanent key is not committed evidence.
func (c *Client) Delete(ctx context.Context, key string) error {
	if !pending.MatchString(key) && !durable.MatchString(key) {
		return errInvalid
	}
	body, err := c.request(ctx, http.MethodDelete, key, nil)
	if err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return fmt.Errorf("close R2 response: %w", err)
	}
	return nil
}

// OpenLogo reads a permanent unit logo. Pending uploads and other purposes are excluded.
func (c *Client) OpenLogo(ctx context.Context, key string) (io.ReadCloser, error) {
	if !logoKey.MatchString(key) {
		return nil, errInvalid
	}
	return c.request(ctx, http.MethodGet, key, nil)
}
