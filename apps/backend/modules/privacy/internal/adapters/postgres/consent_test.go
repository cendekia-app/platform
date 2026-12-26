package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

type answer struct {
	ok  bool
	err error
}

func (a answer) Scan(dest ...any) error {
	*dest[0].(*bool) = a.ok //nolint:forcetypeassert // the only caller scans a bool
	return a.err
}

func TestConsentCheckKeepsDatabaseErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		row  answer
		want error
	}{
		"yes":     {answer{ok: true}, nil},
		"no":      {answer{}, application.Inactive},
		"missing": {answer{err: pgx.ErrNoRows}, application.Inactive},
		"failed":  {answer{err: context.DeadlineExceeded}, context.DeadlineExceeded},
	} {
		err := allowed(tc.row, application.Inactive)
		if !errors.Is(err, tc.want) || name == "failed" && errors.Is(err, application.Inactive) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
}
