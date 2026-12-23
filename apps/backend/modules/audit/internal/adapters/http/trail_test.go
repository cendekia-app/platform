package http

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

func TestEntryOmitsSecretValues(t *testing.T) {
	t.Parallel()
	entry := toEntry(application.Entry{Changes: []application.Kept{
		{Field: "pin", Secret: true, Old: json.RawMessage(`"private"`)},
		{Field: "status", New: json.RawMessage(`"active"`)},
	}})
	b, err := json.Marshal(entry.Changes)
	if err != nil || strings.Contains(string(b), "private") || !strings.Contains(string(b), `"new":"active"`) {
		t.Fatal("invalid change projection")
	}
}
