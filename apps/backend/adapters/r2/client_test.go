package r2

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBoundUploads(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cfg := config.Config{R2AccountID: strings.Repeat("a", 32), R2FilesBucket: "files", R2AccessKeyID: "synthetic", R2SecretAccessKey: "example"}
	c, err := New(cfg, value.FixedClock{T: now})
	if err != nil {
		t.Fatal(err)
	}
	key := "uploads/11111111-1111-1111-1111-111111111111/22222222-2222-2222-2222-222222222222"
	ctx := t.Context()
	raw, err := c.SignUpload(ctx, key, "image/png", 8, now.Add(10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("X-Amz-Signature") != "808c06db1ec873b455c0995014b4f628a58f4c130b7b081a6c1271f97411a02f" || u.Query().Get("X-Amz-Expires") != "600" || u.Query().Get("X-Amz-SignedHeaders") != "content-length;content-type;host" {
		t.Fatal("unexpected PUT signature")
	}
	permanent := "units/" + strings.TrimPrefix(key, "uploads/")
	if _, err := c.SignUpload(ctx, permanent, "image/png", 8, now.Add(time.Minute)); err == nil {
		t.Fatal("signed permanent upload")
	}
	if _, err := c.SignUpload(ctx, key, "image/png", 8, now); err == nil {
		t.Fatal("signed expired upload")
	}
	if err := c.Delete(ctx, permanent); err == nil {
		t.Fatal("deleted malformed units key")
	}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodDelete || r.URL.Path != "/files/"+key {
			t.Fatal("unexpected delete")
		}
		return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	if err := c.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	c.http.Transport = transport(func(*http.Request) (*http.Response, error) { return nil, errors.New("network failure") })
	if _, err := c.Open(ctx, key); err == nil || strings.Contains(err.Error(), "Signature") {
		t.Fatal("unsafe error")
	}
}

func TestOpenLogo(t *testing.T) {
	const base = "units/11111111-1111-1111-1111-111111111111/"
	const id = "22222222-2222-2222-2222-222222222222"
	const key = base + "unit_logo/" + id
	cfg := config.Config{R2AccountID: strings.Repeat("a", 32), R2FilesBucket: "files", R2AccessKeyID: "synthetic", R2SecretAccessKey: "example"}
	c, err := New(cfg, value.FixedClock{T: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.Path != "/files/"+key {
			t.Fatal("unexpected object read")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("logo"))}, nil
	})
	for _, bad := range []string{base + "other/" + id, base + "unit_logo/../" + id, "uploads/" + id + "/" + id} {
		if _, err := c.OpenLogo(t.Context(), bad); err == nil {
			t.Fatal("invalid key accepted")
		}
	}
	stream, err := c.OpenLogo(t.Context(), key)
	if err != nil {
		t.Fatal(err)
	}
	_ = stream.Close()
}

// Abandoned staged evidence lives under its permanent key, so cleanup must delete there.
func TestDeleteStagedObject(t *testing.T) {
	cfg := config.Config{R2AccountID: strings.Repeat("a", 32), R2FilesBucket: "files", R2AccessKeyID: "synthetic", R2SecretAccessKey: "example"}
	c, err := New(cfg, value.FixedClock{T: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	var deleted []string
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		deleted = append(deleted, r.Method+" "+r.URL.Path)
		return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader(""))}, nil
	})
	const unit, id = "11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222"
	for _, purpose := range []string{"unit_logo", "billing.activation_evidence"} {
		if err := c.Delete(t.Context(), "units/"+unit+"/"+purpose+"/"+id); err != nil {
			t.Errorf("%s: %v", purpose, err)
		}
	}
	if err := c.Delete(t.Context(), "units/"+unit+"/../"+id); err == nil || len(deleted) != 2 {
		t.Errorf("deleted %v", deleted)
	}
}

func TestDownloadFileName(t *testing.T) {
	cfg := config.Config{R2AccountID: strings.Repeat("a", 32), R2FilesBucket: "files", R2AccessKeyID: "synthetic", R2SecretAccessKey: "example"}
	c, err := New(cfg, value.FixedClock{T: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	key := "units/" + value.NewID().String() + "/importer.export/" + value.NewID().String()
	raw, err := c.DownloadFile(t.Context(), key, "salinan-data-sekolah-2026-12-24.zip", c.clock.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil || strings.Contains(u.RawQuery, "+") || u.Query().Get("response-content-disposition") != `attachment; filename="salinan-data-sekolah-2026-12-24.zip"` {
		t.Fatalf("wrong file name in %s", u.RawQuery)
	}
	for _, name := range []string{"", "a\"b.zip", "../a.zip", "a\r\nb.zip"} {
		if _, err := c.DownloadFile(t.Context(), key, name, c.clock.Now().Add(time.Hour)); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestExportLinkLifetime(t *testing.T) {
	cfg := config.Config{R2AccountID: strings.Repeat("a", 32), R2FilesBucket: "files", R2AccessKeyID: "synthetic", R2SecretAccessKey: "example"}
	c, err := New(cfg, value.FixedClock{T: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	key := "units/" + value.NewID().String() + "/importer.export/" + value.NewID().String()
	now := c.clock.Now()
	for left, want := range map[time.Duration]string{24 * time.Hour: "900", 15 * time.Minute: "900", 90 * time.Second: "90", time.Millisecond: "", -time.Minute: ""} {
		raw, err := c.DownloadFile(t.Context(), key, "wali.csv", now.Add(left))
		if (err != nil) != (want == "") {
			t.Fatalf("%s left: %v", left, err)
		}
		u, err := url.Parse(raw)
		if err != nil || u.Query().Get("X-Amz-Expires") != want {
			t.Errorf("%s left: the link lives %q seconds, want %q", left, u.Query().Get("X-Amz-Expires"), want)
		}
	}
}
