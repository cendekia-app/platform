//go:build e2e

// Package e2e builds the real backend commands and drives them the way
// production does: `job migrate` as the owner, then `api` as a role that
// row-level security applies to, exercised only over HTTP.
package e2e

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var (
	pg  *testpg.Server
	bin string // folder holding the built api and job binaries
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "cendekia-e2e-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	bin = dir
	build := exec.CommandContext(context.Background(), "go", "build", "-o", bin+string(os.PathSeparator), "../../cmd/...")
	build.Stdout, build.Stderr = os.Stderr, os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "e2e: build commands:", err)
		os.Exit(1)
	}
	code := testpg.Main(m, &pg)
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// job runs the job binary to completion with env added to a minimal environment.
func job(t *testing.T, env []string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), filepath.Join(bin, "job"), args...)
	cmd.Env = append([]string{"APP_ENV=local", "LOG_LEVEL=warn"}, env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("job %v: %v\n%s", args, err, out)
	}
}

// serve starts the api and returns its base URL once /health answers.
// The process gets SIGTERM when the test ends, as Cloud Run sends it.
func serve(t *testing.T, env []string) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	_ = l.Close()

	// Not t.Context(): it is cancelled before cleanup, which would SIGKILL the
	// process instead of letting it shut down gracefully on SIGINT.
	cmd := exec.CommandContext(context.Background(), filepath.Join(bin, "api"))
	cmd.Env = append([]string{"APP_ENV=local", "LOG_LEVEL=warn", fmt.Sprintf("PORT=%d", port)}, env...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		done := make(chan error, 1)
		go func() { done <- cmd.Wait() }()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("the api did not shut down cleanly: %v", err)
			}
		case <-time.After(15 * time.Second):
			_ = cmd.Process.Kill()
			t.Error("the api did not stop within 15 s of SIGINT")
		}
	})

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	for {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, base+"/health", nil)
		if res, err := http.DefaultClient.Do(req); err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return base
			}
		}
		select {
		case <-ctx.Done():
			t.Fatal("the api did not become healthy within 15 s")
		case <-time.After(100 * time.Millisecond):
		}
	}
}
