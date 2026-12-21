package audit

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type capturedOfficial struct {
	Service
	entry Entry
}

func (c *capturedOfficial) Record(_ context.Context, _ pgx.Tx, e Entry) error {
	c.entry = e
	return nil
}
func TestOfficialSecrets(t *testing.T) {
	for _, field := range []string{"identifier", "identifierEvidenceRef"} {
		c := &capturedOfficial{}
		err := (officialAudit{c}).RecordOfficial(t.Context(), nil, "org.official.update", value.NewID(), map[string]string{field: "old"}, map[string]string{field: "new"})
		if err != nil || len(c.entry.Changes) != 1 || c.entry.Changes[0].Field != field || !c.entry.Changes[0].Secret {
			t.Fatal(field, err)
		}
	}
}
