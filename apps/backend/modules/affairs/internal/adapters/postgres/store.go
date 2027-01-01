// Package postgres keeps student affairs under the caller's tenant scope.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx db.TenantTx
}

func (s Store) within(ctx context.Context, write bool, fn func(session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	return db.InTenantTx(ctx, s.Pool, "affairs transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s Store) Conduct(ctx context.Context, write bool, fn func(a.Conduct) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Achievements(ctx context.Context, write bool, fn func(a.Achievements) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

func (s Store) Clubs(ctx context.Context, write bool, fn func(a.Clubs) error) error {
	return s.within(ctx, write, func(x session) error { return fn(x) })
}

// Confidential tells the database that this transaction belongs to a counsellor. The setting ends with the transaction.
func (s Store) Confidential(ctx context.Context, write bool, fn func(a.Counselling) error) error {
	return s.within(ctx, write, func(x session) error {
		if _, err := x.tx.Run(ctx, "open counselling notes", `SELECT set_config('affairs.counsellor','on',true)`); err != nil {
			return err
		}
		return fn(x)
	})
}

// Aid tells the database that this transaction is for the aid register. The setting ends with the transaction.
func (s Store) Aid(ctx context.Context, write bool, fn func(a.AidRegister) error) error {
	return s.within(ctx, write, func(x session) error {
		if _, err := x.tx.Run(ctx, "open aid register", `SELECT set_config('affairs.aid','on',true)`); err != nil {
			return err
		}
		return fn(x)
	})
}

const nobody = "'00000000-0000-0000-0000-000000000000'"

// first returns the one row of a query, or ErrNotFound.
func first[T any](rows []T, err error) (T, error) {
	var none T
	if err != nil {
		return none, err
	}
	if len(rows) == 0 {
		return none, d.ErrNotFound
	}
	return rows[0], nil
}

// added tells whether an insert took place, and otherwise finds what the same request added before.
func (s session) added(ctx context.Context, n int64, id value.ID, earlier string, staff value.ID, key value.Submission) (value.ID, bool, error) {
	if n > 0 {
		return id, true, nil
	}
	var hash []byte
	if err := s.tx.QueryRow(ctx, earlier, staff, key.Key).Scan(&id, &hash); err != nil {
		return id, false, db.Doing("find what the key added", err)
	}
	if !key.Matches(hash) {
		return id, false, d.ErrKeyReused
	}
	return id, false, nil
}

// saved turns a write that found no row at the version before into a conflict.
func saved(n int64, err error, version int32) error {
	if err == nil && n == 0 {
		return &d.VersionError{Current: version}
	}
	return err
}

func (s session) Record(ctx context.Context, c a.Change) error {
	changes, err := audit.NewValues(c.Fields)
	if err != nil {
		return db.Doing("audit affairs", err)
	}
	return db.Doing("audit affairs", s.Audit.Record(ctx, s.tx, audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID, Changes: changes}))
}

func isNone(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
