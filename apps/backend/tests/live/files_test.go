//go:build e2e

package live

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
)

// files stands in for the object store: it keeps what the api stages and serves it to the browser under a name.
type files struct {
	mu   sync.Mutex
	kept map[string][]byte
}

// The browser opens the link on the role's own origin, so it has no host.
const filesPath = "/api/live-files/"

func (*files) OpenImport(context.Context, string) (io.ReadCloser, error) {
	return nil, errors.New("live: uploads are not kept")
}
func (*files) DeleteImport(context.Context, string) error { return nil }

func (f *files) Stage(_ context.Context, _ pgx.Tx, key string, data []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.kept[key] = data
	return nil
}

func (f *files) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.kept, key)
	return nil
}

func (*files) DownloadURL(_ context.Context, key string) (string, error) {
	return filesPath + key, nil
}

func (*files) DownloadFile(_ context.Context, key, name string) (string, error) {
	return filesPath + key + "?name=" + name, nil
}

// over serves the kept files in front of next.
func (f *files) over(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.URL.Path, filesPath)
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		f.mu.Lock()
		data, found := f.kept[key]
		f.mu.Unlock()
		if !found {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", http.DetectContentType(data))
		if name := r.URL.Query().Get("name"); name != "" {
			w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		}
		_, _ = w.Write(data)
	})
}
