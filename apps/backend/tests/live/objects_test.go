//go:build e2e

package live

import (
	"bytes"
	"context"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission"
	"github.com/cendekia-app/platform/apps/backend/modules/communication"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
)

// Only the live browser stack gets local storage. Each link is a random,
// expiring capability for a single operation on one synthetic object.
type browserFiles struct {
	mu    sync.Mutex
	data  map[string][]byte
	links map[string]fileLease
}
type fileLease struct {
	key, kind string
	name      string // of the download; empty leaves it to the browser
	size      int32
	until     time.Time
}
type liveHost struct{}

const fileRoute = "/api/live-files/"

func (f *browserFiles) providers() fx.Option {
	return fx.Provide(func() document.LogoObjects { return f }, func() importer.Objects { return f }, func() admission.Files { return f }, func() communication.Files { return f })
}
func (f *browserFiles) serve(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, fileRoute) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), liveHost{}, r.Host)))
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		l, ok := f.links[r.URL.Path]
		if !ok || !time.Now().Before(l.until) {
			http.NotFound(w, r)
			return
		}
		if l.kind == "" && r.Method == http.MethodGet {
			data, ok := f.data[l.key]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": l.name}))
			w.Header().Set("Content-Type", http.DetectContentType(data))
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(data)
			return
		}
		if r.Method != http.MethodPut || l.kind == "" || r.Header.Get("Content-Type") != l.kind || r.ContentLength != int64(l.size) {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, int64(l.size)+1))
		if err != nil || int64(len(b)) != r.ContentLength {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		f.data[l.key] = b
		delete(f.links, r.URL.Path)
		w.WriteHeader(http.StatusOK)
	})
}
func (f *browserFiles) SignUpload(ctx context.Context, key, kind string, size int32, until time.Time) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lease(ctx, fileLease{key: key, kind: kind, size: size, until: until}), nil
}

func (f *browserFiles) lease(ctx context.Context, l fileLease) string {
	path := fileRoute + value.NewID().String()
	f.links[path] = l
	host, _ := ctx.Value(liveHost{}).(string)
	return "http://" + host + path
}
func (f *browserFiles) DownloadURL(ctx context.Context, key string) (string, error) {
	return f.SignUpload(ctx, key, "", 0, time.Now().Add(15*time.Minute))
}
func (f *browserFiles) DownloadFile(ctx context.Context, key, name string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lease(ctx, fileLease{key: key, name: name, until: time.Now().Add(15 * time.Minute)}), nil
}
func (f *browserFiles) Open(_ context.Context, key string) (io.ReadCloser, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.data[key]
	if !ok {
		return nil, document.ErrUploadNotFound
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}
func (f *browserFiles) OpenLogo(ctx context.Context, key string) (io.ReadCloser, error) {
	return f.Open(ctx, key)
}
func (f *browserFiles) OpenImport(ctx context.Context, key string) (io.ReadCloser, error) {
	return f.Open(ctx, key)
}
func (f *browserFiles) Stage(_ context.Context, _ pgx.Tx, key string, b []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data[key] = bytes.Clone(b)
	return nil
}
func (f *browserFiles) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.data, key)
	return nil
}
func (f *browserFiles) DeleteImport(ctx context.Context, key string) error { return f.Delete(ctx, key) }
