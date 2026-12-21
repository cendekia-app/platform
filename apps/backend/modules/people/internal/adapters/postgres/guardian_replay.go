package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// createOnce runs write in one transaction and binds the id it returns to key, so a retry of the same command answers
// through replay instead of writing again. The stored fingerprint is a keyed digest: the idempotency table never holds
// a NIK, phone number or match token in a form that can be guessed back. An edit has no key and only writes.
func (s *StudentStore) createOnce(ctx context.Context, key string, command any, replay func(pgx.Tx, value.ID) error, write func(pgx.Tx, value.ID) (value.ID, error)) error {
	if key == "" {
		return s.inTx(ctx, func(tx pgx.Tx, unit value.ID) error {
			_, err := write(tx, unit)
			return err
		})
	}
	body, err := json.Marshal(command)
	if err != nil {
		return fmt.Errorf("creation request: %w", err)
	}
	request, err := s.Vault.Digest(fmt.Sprintf("request.%T:%s", command, body))
	if err != nil {
		return err
	}
	run := func(tx pgx.Tx, unit value.ID) error {
		w := &staffWriter{tx: tx}
		id, found, err := w.Replay(ctx, key, request)
		if err != nil {
			return err
		}
		if found {
			return replay(tx, id)
		}
		if id, err = write(tx, unit); err != nil {
			return err
		}
		return w.Remember(ctx, key, request, id)
	}
	err = s.inTx(ctx, run)
	if errors.Is(err, application.ErrKeyInFlight) {
		err = s.inTx(ctx, run)
	}
	return err
}

func findLink(ctx context.Context, tx pgx.Tx, student, id value.ID, on value.Date) (application.Link, error) {
	rows, err := links(ctx, tx, &student, nil, true, on)
	if err != nil {
		return application.Link{}, err
	}
	for _, row := range rows {
		if row.ID == id {
			return row, nil
		}
	}
	return application.Link{}, domain.ErrNotFound
}
