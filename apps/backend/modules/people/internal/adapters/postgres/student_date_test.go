package postgres

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestStudentDate(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{"0001-01-01", "2028-02-29"} {
		d, err := value.ParseDate(raw)
		if err != nil {
			t.Fatal(err)
		}
		want := d
		if raw == "0001-01-01" {
			want = value.Date{}
		}
		if got := studentDate(d); got != want {
			t.Errorf("studentDate(%s) = %s, want %s", raw, got, want)
		}
	}
}
