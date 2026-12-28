package http

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

func TestEntryOmitsSecretValues(t *testing.T) {
	t.Parallel()
	entry, err := wireEntry(application.Entry{Changes: json.RawMessage(
		`[{"field":"pin","secret":true,"old":"private"},{"field":"status","secret":false,"new":"active"}]`)})
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(entry.Changes)
	if err != nil || strings.Contains(string(b), "private") || !strings.Contains(string(b), `"new":"active"`) {
		t.Fatalf("changes: %s %v", b, err)
	}
}
