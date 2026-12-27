package r2

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"regexp"
	"time"
)

var digestKey = regexp.MustCompile(`^audit/[0-9a-f-]{36}/[0-9]{4}/[0-9]{2}/[0-9]{2}\.json$`)

// CreateDigest is conditional even in development. A collision without a database
// receipt must be investigated by the reader. The writer has no read privilege.
func (c *Client) CreateDigest(ctx context.Context, key string, data []byte) error {
	if !digestKey.MatchString(key) {
		return errInvalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.sign(http.MethodPut, key, c.clock.Now().UTC(), time.Minute, "", 0), bytes.NewReader(data))
	if err != nil {
		return errInvalid
	}
	req.Header.Set("If-None-Match", "*")
	res, err := c.http.Do(req)
	if err != nil {
		return errors.New("digest write failed")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("digest write status %d", res.StatusCode)
	}
	return nil
}
func (c *Client) ReadDigest(ctx context.Context, key string) ([]byte, error) {
	if !digestKey.MatchString(key) {
		return nil, errInvalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.sign(http.MethodGet, key, c.clock.Now().UTC(), time.Minute, "", 0), nil)
	if err != nil {
		return nil, errInvalid
	}
	res, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("digest read failed")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode == http.StatusNotFound {
		return nil, fs.ErrNotExist
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("digest read status %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 4096))
	if err != nil {
		return nil, errors.New("short digest read")
	}
	return data, nil
}
