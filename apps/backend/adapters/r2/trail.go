package r2

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

func (c *Client) PutTrail(ctx context.Context, key string, data io.Reader, size int64) error {
	if !durable.MatchString(key) || !strings.Contains(key, "/audit.export/") || size <= 0 {
		return errInvalid
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.sign(http.MethodPut, key, c.clock.Now().UTC(), 5*time.Minute, "", 0), data)
	if err != nil {
		return errInvalid
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", "text/csv")
	req.Header.Set("Content-Disposition", "attachment")
	client := *c.http
	client.Timeout = 5 * time.Minute
	res, err := client.Do(req)
	if err != nil {
		return errors.New("upload audit CSV")
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return errors.New("audit CSV rejected")
	}
	return nil
}
