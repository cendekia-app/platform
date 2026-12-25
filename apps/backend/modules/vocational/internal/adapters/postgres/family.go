package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

// WithinFamily runs fn as the guardian or the pupil of the request. The tables themselves are closed to families, so
// everything goes through functions that know the child.
func (s Store) WithinFamily(ctx context.Context, fn func(a.FamilySession) error) error {
	return db.InTenantTx(ctx, s.Pool, "family vocational transaction", func(tx db.TenantTx) error { return fn(session{s, tx}) })
}

func (s session) ChildPlacements(ctx context.Context) ([]a.ChildPlacement, error) {
	out, err := db.List(ctx, s.tx, "read placements of a child", `SELECT id,supervisor_id,mentor,starts_on,ends_on,mode,partner,kind,address,contact,
 coalesce(attitude,0),coalesce(knowledge,0),coalesce(skill,0),coalesce(assessed_by,''),coalesce(assessed_on,ends_on),coalesce(note,''),coalesce(certificate,''),coalesce(assessment_version,0) FROM vocational.family_placements()`, nil, scanChildPlacement)
	if err != nil {
		return nil, err
	}
	at := make(map[value.ID]*a.ChildPlacement, len(out))
	for i := range out {
		at[out[i].ID] = &out[i]
	}
	if _, err = db.List(ctx, s.tx, "read journal of a child", `SELECT placement_id,day,status,body,version,read FROM vocational.family_journal()`, nil, func(row pgx.CollectableRow) (struct{}, error) {
		var placement value.ID
		var e d.Entry
		err := row.Scan(&placement, &e.Day, &e.Status, &e.Text, &e.Version, &e.Read)
		if p := at[placement]; p != nil {
			p.Journal = append(p.Journal, e)
		}
		return struct{}{}, db.Doing("scan journal of a child", err)
	}); err != nil {
		return nil, err
	}
	_, err = db.List(ctx, s.tx, "read visits of a child", `SELECT placement_id,day,way,note FROM vocational.family_visits()`, nil, func(row pgx.CollectableRow) (struct{}, error) {
		var placement value.ID
		var v d.Visit
		err := row.Scan(&placement, &v.Day, &v.Way, &v.Note)
		if p := at[placement]; p != nil {
			p.Visits = append(p.Visits, v)
		}
		return struct{}{}, db.Doing("scan visit of a child", err)
	})
	return out, err
}

func scanChildPlacement(row pgx.CollectableRow) (a.ChildPlacement, error) {
	var p a.ChildPlacement
	x := &p.Assessment
	err := row.Scan(&p.ID, &p.Supervisor, &p.Mentor, &p.Starts, &p.Ends, &p.Mode, &p.Partner.Name, &p.Partner.Kind, &p.Partner.Address, &p.Partner.Contact,
		&x.Attitude, &x.Knowledge, &x.Skill, &x.Mentor, &x.On, &x.Note, &x.Certificate, &x.Version)
	p.Assessed = x.Version > 0
	return p, db.Doing("scan placement of a child", err)
}

func (s session) ChildTests(ctx context.Context) ([]a.ChildTest, error) {
	return db.List(ctx, s.tx, "read tests of a child", `SELECT id,scheme,pattern,body,place,held_on,outcome,score,certificate FROM vocational.family_tests()`, nil, func(row pgx.CollectableRow) (a.ChildTest, error) {
		var t a.ChildTest
		return t, db.Doing("scan test of a child", row.Scan(&t.ID, &t.Scheme, &t.Pattern, &t.Body, &t.Place, &t.On, &t.Outcome, &t.Score, &t.Certificate))
	})
}

func (s session) OpenVacancies(ctx context.Context, on value.Date) ([]a.ChildVacancy, error) {
	return db.List(ctx, s.tx, "read open vacancies", `SELECT id,title,description,how,until,partner,address FROM vocational.family_vacancies($1)`, []any{on}, func(row pgx.CollectableRow) (a.ChildVacancy, error) {
		var v a.ChildVacancy
		return v, db.Doing("scan vacancy", row.Scan(&v.ID, &v.Title, &v.Description, &v.How, &v.Until, &v.PartnerName, &v.PartnerAddress))
	})
}

func (s session) WriteEntry(ctx context.Context, placement value.ID, e d.Entry, at time.Time) error {
	did, err := one(db.List(ctx, s.tx, "write journal", `SELECT vocational.family_write($1,$2,$3,$4,$5,$6)`, []any{placement, e.Day, e.Status, e.Text, e.Version, at}, pgx.RowTo[bool]))
	if err == nil && !did {
		return d.ErrJournalClosed
	}
	return err
}
