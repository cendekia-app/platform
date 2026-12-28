package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// answerPurpose binds sealed answers to their owner and part, so one part never opens as another.
func answerPurpose(part string) string { return "admission.answer." + part }

func (s session) Answers(ctx context.Context, of d.Owner) ([]d.Answers, error) {
	return readAnswers(ctx, s.tx, s.Store, of)
}

func (s session) SaveAnswers(ctx context.Context, of d.Owner, x d.Answers, now time.Time) error {
	scope, _ := tenancy.From(ctx)
	return saveAnswers(ctx, s.tx, s.Store, scope.Unit, of, x, now)
}

type sealedAnswers struct {
	d.Answers
	sealed  []byte
	version int16
}

// readAnswers leaves the unit to the policies: the office and a family name it differently.
func readAnswers(ctx context.Context, tx pgx.Tx, store Store, of d.Owner) ([]d.Answers, error) {
	rows, err := tx.Query(ctx, `SELECT part,ciphertext,key_version,agreed_at FROM admission.answer
 WHERE submission_id IS NOT DISTINCT FROM $1 AND application_id IS NOT DISTINCT FROM $2 ORDER BY part`, of.Submission, of.Application)
	if err != nil {
		return nil, failed("read answers", err)
	}
	kept, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (sealedAnswers, error) {
		var x sealedAnswers
		return x, failed("scan answers", row.Scan(&x.Part, &x.sealed, &x.version, &x.Agreed))
	})
	if err != nil {
		return nil, failed("read answers", err)
	}
	out := make([]d.Answers, len(kept))
	for n, x := range kept {
		out[n] = x.Answers
		if out[n].Values, err = openAnswers(ctx, store, of.Record(), x.Part, x.sealed, x.version); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func openAnswers(ctx context.Context, store Store, record value.ID, part string, sealed []byte, version int16) (map[string]string, error) {
	plain, err := store.People.OpenText(ctx, answerPurpose(part), record, sealed, version)
	if err != nil {
		return nil, failed("open answers", err)
	}
	var out map[string]string
	if json.Unmarshal([]byte(plain), &out) != nil {
		return nil, errors.New("admission: unreadable answers") // the cause could quote an answer
	}
	return out, nil
}

func saveAnswers(ctx context.Context, tx pgx.Tx, store Store, unit value.ID, of d.Owner, x d.Answers, now time.Time) error {
	if len(x.Values) == 0 {
		_, err := tx.Exec(ctx, `DELETE FROM admission.answer WHERE unit_id=$1 AND submission_id IS NOT DISTINCT FROM $2 AND application_id IS NOT DISTINCT FROM $3 AND part=$4`,
			unit, of.Submission, of.Application, x.Part)
		return failed("remove answers", err)
	}
	plain, err := json.Marshal(x.Values)
	if err != nil {
		return errors.New("admission: answers cannot be written")
	}
	sealed, version, err := store.People.SealText(ctx, answerPurpose(x.Part), of.Record(), string(plain))
	if err != nil {
		return failed("seal answers", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO admission.answer(unit_id,submission_id,application_id,part,ciphertext,key_version,agreed_at,saved_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT (unit_id,submission_id,application_id,part) DO UPDATE SET ciphertext=excluded.ciphertext,key_version=excluded.key_version,agreed_at=excluded.agreed_at,saved_at=excluded.saved_at`,
		unit, of.Submission, of.Application, x.Part, sealed, version, x.Agreed, now)
	return failed("save answers", err)
}
