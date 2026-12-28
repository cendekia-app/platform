//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

var pg *testpg.Server

func TestMain(m *testing.M) { os.Exit(testpg.Main(m, &pg)) }

type consentAudit struct{ audit.Service }

func (consentAudit) Record(context.Context, pgx.Tx, audit.Entry) error { return nil }

// A link was revoked after the request was checked. Only the transaction sees the new state.
type authorityChange struct {
	people.Service
	pair     people.ChildGuardian
	previous value.ID
	held     pgx.Tx
}

func (a *authorityChange) GuardianAuthorities(context.Context, []people.ChildGuardian, value.Date) (map[people.ChildGuardian]value.ID, error) {
	return map[people.ChildGuardian]value.ID{a.pair: a.previous}, nil
}
func (a *authorityChange) GuardianAuthoritiesIn(_ context.Context, tx pgx.Tx, _ []people.ChildGuardian, _ value.Date) (map[people.ChildGuardian]value.ID, error) {
	a.held = tx
	return map[people.ChildGuardian]value.ID{}, nil
}

func TestAuthorityChangeDuringConsent(t *testing.T) {
	d := pg.NewDatabase(t)
	pg.Migrate(t, d.OwnerURL, privacy.Module)
	unit, foundation, notice, purpose := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: unit, Foundation: foundation, Write: true})
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: value.NewID().String()})
	pool, err := db.OpenPool(ctx, d.AppURL, "privacy", 2)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	clock := value.FixedClock{T: time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC)}
	today := value.Today(clock)
	if _, err := d.Owner.Exec(ctx, `INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key)
 VALUES($1,$2,1,$3,'Test',repeat('x',100),'system','notice')`, notice, foundation, today); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(ctx, `INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key)
 VALUES($1,$2,'fee_administration','Test','Test purpose','purpose')`, purpose, foundation); err != nil {
		t.Fatal(err)
	}
	pair := people.ChildGuardian{Student: value.NewID(), Guardian: value.NewID()}
	change := &authorityChange{pair: pair, previous: value.NewID()}
	store := postgres.Consent{Pool: pool, People: change, Clock: clock, Audit: consentAudit{}}
	decision := application.Decision{ID: value.NewID(), StudentID: pair.Student, GuardianID: pair.Guardian, AuthorityID: change.previous, NoticeID: notice, PurposeID: purpose, Decision: "given", Evidence: "witnessed_in_person", DecidedOn: today}
	t.Run("append", func(t *testing.T) {
		_, err := store.Append(ctx, decision, "late", value.NewID(), value.NewID())
		if !errors.Is(err, application.Authority) || change.held == nil {
			t.Fatalf("revoked decision: %v", err)
		}
	})
	if _, err := d.Owner.Exec(ctx, `INSERT INTO privacy.consent_decision(id,unit_id,student_id,guardian_id,authority_id,purpose_id,notice_id,controller_ref,processor_ref,decision,evidence,decided_on,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'given','witnessed_in_person',$10,'system','before')`, value.NewID(), unit, pair.Student, pair.Guardian, change.previous, purpose, notice, value.NewID(), value.NewID(), today); err != nil {
		t.Fatal(err)
	}
	t.Run("processing", func(t *testing.T) {
		reader := postgres.ChildProcessing{Consent: store, People: change, Clock: clock, Enabled: true}
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			err := reader.CheckChildProcessing(ctx, tx, pair.Student, "fee_administration")
			if !errors.Is(err, application.Refused) || change.held != tx {
				t.Errorf("used a decision outside its authority: %v", err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}
