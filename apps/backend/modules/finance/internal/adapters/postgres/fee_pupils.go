package postgres

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

// pupilNames names the pupils of financial records. The record stays listed when consent has ended; the name does not.
func (f *feeTx) pupilNames(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	source, ok := f.Basis.(billingNames)
	if !ok || len(ids) == 0 {
		return nil, nil
	}
	return source.BillingNames(ctx, f.tx, ids)
}

func (f *feeTx) nameReliefs(ctx context.Context, rows []a.FeeRelief) error {
	ids := make([]value.ID, len(rows))
	for i, r := range rows {
		ids[i] = r.StudentID
	}
	names, err := f.pupilNames(ctx, ids)
	for i, r := range rows {
		if name := names[r.StudentID]; name != "" {
			rows[i].StudentDisplay = &name
		}
	}
	return err
}

func (f *feeTx) nameCorrections(ctx context.Context, rows []a.FeeCorrection, students []*value.ID) error {
	var ids []value.ID
	for _, id := range students {
		if id != nil {
			ids = append(ids, *id)
		}
	}
	names, err := f.pupilNames(ctx, ids)
	for i, id := range students {
		if id != nil && names[*id] != "" {
			name := names[*id]
			rows[i].StudentDisplay = &name
		}
	}
	return err
}
