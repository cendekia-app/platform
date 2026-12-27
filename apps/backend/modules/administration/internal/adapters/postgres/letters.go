package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

const letterQuery = `SELECT id,kind,subject,addressee,attachment,body,student_id,state,reason,coalesce(number,''),issued_on,head,about,version
 FROM administration.letter WHERE unit_id=` + db.ReadableUnit

func scanLetter(row pgx.CollectableRow) (d.Letter, error) {
	var l d.Letter
	err := row.Scan(&l.ID, &l.Kind, &l.Subject, &l.Addressee, &l.Attachment, &l.Body, &l.Student, &l.State, &l.Reason, &l.Number, &l.IssuedOn, &l.Head, &l.About, &l.Version)
	return l, db.Doing("scan letter", err)
}

func (s session) Letters(ctx context.Context, f a.LetterFilter) ([]d.Letter, error) {
	return db.List(ctx, s.tx, "read letters", letterQuery+page+matches+`number,subject,addressee,about->>'name')))>0) AND ($3='' OR state=$3) ORDER BY id DESC LIMIT $4`,
		[]any{f.Before, f.Search, f.State, f.Limit}, scanLetter)
}

func (s session) Letter(ctx context.Context, id value.ID, lock bool) (d.Letter, error) {
	query := letterQuery + ` AND id=$1`
	if lock {
		query += ` FOR UPDATE`
	}
	return first(db.List(ctx, s.tx, "read letter", query, []any{id}, scanLetter))
}

func (s session) AddLetter(ctx context.Context, l d.Letter, by value.ID, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add letter", `INSERT INTO administration.letter(id,kind,subject,addressee,attachment,body,student_id,created_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT (unit_id,created_by,submission_key) DO NOTHING`,
		l.ID, l.Kind, l.Subject, l.Addressee, l.Attachment, l.Body, l.Student, by, key)
	if err != nil || n > 0 {
		return l.ID, err == nil, err
	}
	var id value.ID
	err = s.tx.QueryRow(ctx, `SELECT id FROM administration.letter WHERE unit_id=tenancy.current_unit() AND created_by=$1 AND submission_key=$2`, by, key).Scan(&id)
	return id, false, db.Doing("find what the key added", err)
}

func (s session) SaveLetter(ctx context.Context, l d.Letter) error {
	n, err := s.tx.Run(ctx, "save letter", `UPDATE administration.letter SET kind=$2,subject=$3,addressee=$4,attachment=$5,body=$6,student_id=$7,state=$8,reason=$9,
 number=nullif($10,''),issued_on=$11,head=$12,about=$13,version=$14 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$14-1`,
		l.ID, l.Kind, l.Subject, l.Addressee, l.Attachment, l.Body, l.Student, l.State, l.Reason, l.Number, l.IssuedOn, l.Head, l.About, l.Version)
	return saved(n, err, l.Version)
}

func (s session) RemoveLetter(ctx context.Context, id value.ID) error {
	_, err := s.tx.Run(ctx, "remove letter", `DELETE FROM administration.letter WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
	return err
}

const incomingQuery = `SELECT id,number,received_on,written_on,letter_number,sender,summary,addressee,note,version
 FROM administration.incoming_letter WHERE unit_id=` + db.ReadableUnit

func scanIncoming(row pgx.CollectableRow) (d.Incoming, error) {
	var i d.Incoming
	err := row.Scan(&i.ID, &i.Number, &i.ReceivedOn, &i.WrittenOn, &i.LetterNumber, &i.Sender, &i.Summary, &i.Addressee, &i.Note, &i.Version)
	return i, db.Doing("scan incoming letter", err)
}

func (s session) IncomingLetters(ctx context.Context, search string, p a.Page) ([]d.Incoming, error) {
	return db.List(ctx, s.tx, "read incoming letters", incomingQuery+page+matches+`number,letter_number,sender,summary,addressee)))>0) ORDER BY id DESC LIMIT $3`,
		[]any{p.Before, search, p.Limit}, scanIncoming)
}

func (s session) IncomingLetter(ctx context.Context, id value.ID) (d.Incoming, error) {
	return first(db.List(ctx, s.tx, "read incoming letter", incomingQuery+` AND id=$1 FOR UPDATE`, []any{id}, scanIncoming))
}

func (s session) EarlierIncoming(ctx context.Context, by value.ID, key string) (d.Incoming, error) {
	if err := s.holdCreation(ctx, by, "administration.incoming_letter", key); err != nil {
		return d.Incoming{}, err
	}
	return first(db.List(ctx, s.tx, "find what the key added", incomingQuery+` AND created_by=$1 AND submission_key=$2`, []any{by, key}, scanIncoming))
}

func (s session) AddIncoming(ctx context.Context, i d.Incoming, by value.ID, key string) error {
	_, err := s.tx.Run(ctx, "add incoming letter", `INSERT INTO administration.incoming_letter(id,number,received_on,written_on,letter_number,sender,summary,addressee,note,created_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, i.ID, i.Number, i.ReceivedOn, i.WrittenOn, i.LetterNumber, i.Sender, i.Summary, i.Addressee, i.Note, by, key)
	return err
}

func (s session) SaveIncoming(ctx context.Context, i d.Incoming) error {
	n, err := s.tx.Run(ctx, "save incoming letter", `UPDATE administration.incoming_letter SET received_on=$2,written_on=$3,letter_number=$4,sender=$5,summary=$6,addressee=$7,note=$8,version=$9
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$9-1`, i.ID, i.ReceivedOn, i.WrittenOn, i.LetterNumber, i.Sender, i.Summary, i.Addressee, i.Note, i.Version)
	return saved(n, err, i.Version)
}
