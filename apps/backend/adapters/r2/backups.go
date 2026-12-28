package r2

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"regexp"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Backups has no access to the files API or to its credentials.
type Backups struct{ signer Client }

var backupKey = regexp.MustCompile(`^((daily|monthly)/[0-9]{4}-[0-9]{2}-[0-9]{2}(\.json|-[a-f0-9]{64}\.age)|drills/[0-9]{4}-[0-9]{2}\.json)$`)

func NewBackups(id, bucket, access, secret string, clock value.Clock) (*Backups, error) {
	if !account.MatchString(id) || !bucketName.MatchString(bucket) || access == "" || secret == "" {
		return nil, errors.New("invalid backup bucket credentials")
	}
	return &Backups{signer: Client{host: id + ".r2.cloudflarestorage.com", bucket: bucket, access: access, secret: secret, clock: clock, http: &http.Client{Timeout: 30 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}}, nil
}

func (b *Backups) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	return b.transfer(ctx, http.MethodGet, key, nil, 0)
}

func (b *Backups) Put(ctx context.Context, key string, data io.Reader, size int64) error {
	if size <= 0 {
		return errInvalid
	}
	body, err := b.transfer(ctx, http.MethodPut, key, io.NopCloser(data), size)
	if err != nil {
		return err
	}
	if err := body.Close(); err != nil {
		return fmt.Errorf("close backup response: %w", err)
	}
	return nil
}

func (b *Backups) transfer(ctx context.Context, method, key string, data io.Reader, size int64) (io.ReadCloser, error) {
	if !backupKey.MatchString(key) {
		return nil, errInvalid
	}
	c := &b.signer
	signed := c.sign(method, key, c.clock.Now().UTC(), 30*time.Minute, "", 0)
	req, err := http.NewRequestWithContext(ctx, method, signed, data)
	if err != nil {
		return nil, errInvalid
	}
	req.ContentLength = size
	res, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("backup bucket request failed")
	}
	if res.StatusCode == http.StatusOK {
		return res.Body, nil
	}
	_ = res.Body.Close()
	if res.StatusCode == http.StatusNotFound && method == http.MethodGet {
		return nil, fs.ErrNotExist
	}
	return nil, fmt.Errorf("backup bucket %s status %d", method, res.StatusCode)
}
