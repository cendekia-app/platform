package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
)

// AddFile keeps a file once: the same bytes of the same author are the same file.
func (s session) AddFile(ctx context.Context, author value.ID, f *d.File) error {
	_, err := s.tx.Run(ctx, "add file", `INSERT INTO exam.file(id,author_id,media_type,bytes) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, f.ID, author, f.Type, f.Bytes)
	if err != nil {
		return err
	}
	return found("read added file", s.tx.QueryRow(ctx, `SELECT id FROM exam.file WHERE unit_id=tenancy.current_unit() AND author_id=$1 AND digest=sha256($2)`, author, f.Bytes).Scan(&f.ID))
}

func (s session) File(ctx context.Context, id value.ID) (d.File, error) {
	out := d.File{ID: id}
	return out, found("read file", s.tx.QueryRow(ctx, `SELECT media_type,bytes FROM exam.file WHERE unit_id=`+db.ReadableUnit+` AND id=$1`, id).Scan(&out.Type, &out.Bytes))
}

func (s session) FileTypes(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	rows, err := db.List(ctx, s.tx, "read file types", `SELECT id,media_type FROM exam.file WHERE unit_id=`+db.ReadableUnit+` AND id=ANY($1)`, []any{ids}, func(row pgx.CollectableRow) (d.File, error) {
		var x d.File
		return x, db.Doing("scan file type", row.Scan(&x.ID, &x.Type))
	})
	out := make(map[value.ID]string, len(rows))
	for _, x := range rows {
		out[x.ID] = x.Type
	}
	return out, err
}

func found(doing string, err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return d.ErrNotFound
	}
	return db.Doing(doing, err)
}
