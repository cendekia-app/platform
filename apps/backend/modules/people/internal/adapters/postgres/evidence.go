package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

func (s *StudentStore) RegisterGuardianEvidence(ctx context.Context, id value.ID) error {
	if id == (value.ID{}) {
		return application.ErrEvidence
	}
	return s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		_, err := tx.Exec(ctx, `INSERT INTO people.guardian_evidence(id) VALUES ($1) ON CONFLICT DO NOTHING`, id)
		return peopleError("register guardian evidence", err)
	})
}
