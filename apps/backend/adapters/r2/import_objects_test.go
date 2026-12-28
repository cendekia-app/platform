package r2

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestImportScope(t *testing.T) {
	unit, id := value.NewID(), value.NewID()
	key := "units/" + unit.String() + "/importer.import/" + id.String()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Write: true, Unit: unit})
	if !importKey(ctx, key) {
		t.Fatal("valid key rejected")
	}
	for _, k := range []string{"units/" + value.NewID().String() + "/importer.import/" + id.String(), "units/" + unit.String() + "/unit_logo/" + id.String(), "uploads/" + unit.String() + "/" + id.String(), key + "/../x"} {
		if importKey(ctx, k) {
			t.Fatal("unscoped key accepted")
		}
	}
	if importKey(t.Context(), key) || importKey(tenancy.With(t.Context(), tenancy.Scope{Unit: unit}), key) {
		t.Fatal("missing writable unit")
	}
}

func TestClaimedImportObject(t *testing.T) {
	unit := value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Write: true})
	key := "units/" + unit.String() + "/importer.import/" + value.NewID().String()
	client, err := New(config.Config{R2AccountID: strings.Repeat("a", 32), R2FilesBucket: "files", R2AccessKeyID: "synthetic", R2SecretAccessKey: "example"}, value.FixedClock{})
	if err != nil {
		t.Fatal(err)
	}
	want := http.MethodGet
	calls := 0
	client.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Method != want || r.URL.Path != "/files/"+key {
			t.Fatal("unexpected import request")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("test"))}, nil
	})
	body, err := client.OpenImport(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	_ = body.Close()
	want = http.MethodDelete
	if err = client.DeleteImport(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err = client.OpenImport(t.Context(), key); err == nil || calls != 2 {
		t.Fatal("unscoped read")
	}
}
