package r2

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestBackupBucket(t *testing.T) {
	ctx := t.Context()
	c, err := NewBackups(strings.Repeat("a", 32), "archive", "synthetic", "fake", value.FixedClock{T: time.Unix(1, 0)})
	if err != nil {
		t.Fatal(err)
	}
	key := "daily/2026-12-01-" + strings.Repeat("f", 64) + ".age"
	c.signer.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if !strings.HasPrefix(r.URL.Path, "/archive/") || r.URL.Query().Get("X-Amz-Expires") != "1800" || r.URL.Query().Get("X-Amz-Signature") == "" {
			t.Fatal("unexpected signing scope")
		}
		if r.Method == http.MethodPut {
			data, err := io.ReadAll(r.Body)
			if err != nil || string(data) != "test" || r.ContentLength != 4 {
				t.Fatal("bad upload")
			}
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
		return w.Result(), nil
	})
	if err := c.Put(ctx, key, strings.NewReader("test"), 4); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "daily/2026-12-01.json"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	if _, err := c.Get(ctx, "units/other/secret"); !errors.Is(err, errInvalid) {
		t.Fatal("accepted files key")
	}
}
