package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

const bookColumns = "b.id,b.title,b.authors,b.publisher,b.year,b.isbn,b.call_number,b.subject,b.lendable,b.version"

func intoBook(b *d.Book) []any {
	return []any{&b.ID, &b.Title, &b.Authors, &b.Publisher, &b.Year, &b.ISBN, &b.CallNumber, &b.Subject, &b.Lendable, &b.Version}
}

// Books searches with strpos, so what a person types is never a pattern.
func (s session) Books(ctx context.Context, f a.BookFilter) ([]a.Shelf, error) {
	return db.List(ctx, s.tx, "read books", `SELECT `+bookColumns+`,n.copies,n.on_shelf FROM library.book b
 CROSS JOIN LATERAL (SELECT count(*)::int AS copies,(count(*) FILTER (WHERE NOT EXISTS (
  SELECT 1 FROM library.loan l WHERE (l.unit_id,l.copy_id)=(c.unit_id,c.id) AND l.ended_at IS NULL)))::int AS on_shelf
  FROM library.copy c WHERE (c.unit_id,c.book_id)=(b.unit_id,b.id) AND c.state='available') n
 WHERE b.unit_id=`+db.ReadableUnit+` AND ($1='' OR strpos(lower(b.title),$1)>0 OR strpos(lower(b.authors),$1)>0 OR strpos(lower(b.call_number),$1)>0
  OR (length($2)>=5 AND strpos(regexp_replace(b.isbn,'[^0-9Xx]','','g'),$2)>0)
  OR EXISTS (SELECT 1 FROM library.copy c WHERE (c.unit_id,c.book_id)=(b.unit_id,b.id) AND c.code=upper($1)))
 AND ($3::uuid IS NULL OR (lower(b.title),b.id)>(SELECT lower(p.title),p.id FROM library.book p WHERE p.unit_id=b.unit_id AND p.id=$3))
 ORDER BY lower(b.title),b.id LIMIT $4`, []any{strings.ToLower(strings.TrimSpace(f.Text)), digits(f.Text), optional(f.After), f.Limit},
		func(row pgx.CollectableRow) (a.Shelf, error) {
			var b a.Shelf
			err := row.Scan(append(intoBook(&b.Book), &b.Copies, &b.OnShelf)...)
			return b, db.Doing("scan book", err)
		})
}

// digits keeps what an ISBN is made of, so that its dashes do not matter.
func digits(text string) string {
	return strings.Map(func(r rune) rune {
		if (r >= '0' && r <= '9') || r == 'X' || r == 'x' {
			return r
		}
		return -1
	}, text)
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}

func (s session) Book(ctx context.Context, id value.ID, lock bool) (d.Book, error) {
	query := `SELECT ` + bookColumns + ` FROM library.book b WHERE b.unit_id=` + db.ReadableUnit + ` AND b.id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	var b d.Book
	err := s.tx.QueryRow(ctx, query, id).Scan(intoBook(&b)...)
	return b, one("read book", err, d.ErrNotFound)
}

func (s session) Alike(ctx context.Context, b d.Book) (d.Book, error) {
	var known d.Book
	err := s.tx.QueryRow(ctx, `SELECT `+bookColumns+` FROM library.book b WHERE b.unit_id=tenancy.current_unit()
 AND lower(b.title)=lower($1) AND lower(b.authors)=lower($2) AND b.isbn=$3 ORDER BY b.id LIMIT 1`, b.Title, b.Authors, b.ISBN).Scan(intoBook(&known)...)
	return known, one("find book", err, d.ErrNotFound)
}

func (s session) Copies(ctx context.Context, book value.ID) ([]a.CopyState, error) {
	return db.List(ctx, s.tx, "read copies", `SELECT c.id,c.book_id,c.code,c.state,c.version,l.due_on FROM library.copy c
 LEFT JOIN library.loan l ON (l.unit_id,l.copy_id)=(c.unit_id,c.id) AND l.ended_at IS NULL
 WHERE c.unit_id=`+db.ReadableUnit+` AND c.book_id=$1 ORDER BY c.code LIMIT 1000`, []any{book}, func(row pgx.CollectableRow) (a.CopyState, error) {
		var c a.CopyState
		var due *value.Date
		err := row.Scan(&c.ID, &c.Book, &c.Code, &c.State, &c.Version, &due)
		if due != nil {
			c.DueOn = *due
		}
		return c, db.Doing("scan copy", err)
	})
}

func (s session) AddBook(ctx context.Context, b d.Book, by value.ID, request a.Submission) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add book", `INSERT INTO library.book(id,title,authors,publisher,year,isbn,call_number,subject,lendable,recorded_by,submission_key,request_digest)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) ON CONFLICT (unit_id,recorded_by,submission_key) DO NOTHING`,
		b.ID, b.Title, b.Authors, b.Publisher, b.Year, b.ISBN, b.CallNumber, b.Subject, b.Lendable, by, request.Key, request.Digest)
	if err != nil || n > 0 {
		return b.ID, n > 0, err
	}
	err = s.tx.QueryRow(ctx, `SELECT id FROM library.book WHERE unit_id=tenancy.current_unit() AND recorded_by=$1
 AND submission_key=$2 AND request_digest=$3`, by, request.Key, request.Digest).Scan(&b.ID)
	return b.ID, false, one("find what the key added", err, d.ErrKeyReused)
}

func (s session) SaveBook(ctx context.Context, b d.Book) error {
	n, err := s.tx.Run(ctx, "save book", `UPDATE library.book SET title=$2,authors=$3,publisher=$4,year=$5,isbn=$6,call_number=$7,subject=$8,lendable=$9,version=$10
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$10-1`, b.ID, b.Title, b.Authors, b.Publisher, b.Year, b.ISBN, b.CallNumber, b.Subject, b.Lendable, b.Version)
	return saved(n, err, b.Version)
}

func (s session) TakenCodes(ctx context.Context, codes []string) (map[string]bool, error) {
	rows, err := db.List(ctx, s.tx, "read taken codes", `SELECT code FROM library.copy WHERE unit_id=tenancy.current_unit() AND code=ANY(coalesce($1::text[],'{}'))`, []any{codes}, pgx.RowTo[string])
	out := make(map[string]bool, len(rows))
	for _, code := range rows {
		out[code] = true
	}
	return out, err
}

// NextCodes counts on from the highest code of the library's own kind. The lock lasts until the transaction ends.
func (s session) NextCodes(ctx context.Context, count int32) ([]string, error) {
	if _, err := s.tx.Run(ctx, "lock codes", `SELECT pg_advisory_xact_lock(hashtextextended('library.codes:'||tenancy.current_unit()::text,0))`); err != nil {
		return nil, err
	}
	var last int
	err := s.tx.QueryRow(ctx, `SELECT coalesce(max(substr(code,2)::int),0) FROM library.copy WHERE unit_id=tenancy.current_unit() AND code ~ '^B[0-9]{6}$'`).Scan(&last)
	if err != nil {
		return nil, db.Doing("read last code", err)
	}
	if last+int(count) > 999999 {
		return nil, d.ErrCodeTaken
	}
	out := make([]string, count)
	for i := range out {
		out[i] = fmt.Sprintf("B%06d", last+i+1)
	}
	return out, nil
}

func (s session) AddCopies(ctx context.Context, book value.ID, codes []string) error {
	ids := make([]value.ID, len(codes))
	for i := range ids {
		ids[i] = value.NewID()
	}
	_, err := s.tx.Run(ctx, "add copies", `INSERT INTO library.copy(id,book_id,code) SELECT u,$1,t FROM unnest($2::uuid[],$3::text[]) AS x(u,t)`, book, ids, codes)
	return unless(err, "copy_unit_id_code_key", d.ErrCodeTaken)
}

const copyColumns = "id,book_id,code,state,version"

func (s session) copyWhere(ctx context.Context, condition string, by any, absent error) (d.Copy, error) {
	var c d.Copy
	err := s.tx.QueryRow(ctx, `SELECT `+copyColumns+` FROM library.copy WHERE unit_id=tenancy.current_unit() AND `+condition+` FOR UPDATE`, by).Scan(&c.ID, &c.Book, &c.Code, &c.State, &c.Version)
	return c, one("read copy", err, absent)
}

func (s session) Copy(ctx context.Context, id value.ID) (d.Copy, error) {
	return s.copyWhere(ctx, "id=$1", id, d.ErrNotFound)
}

func (s session) CopyByCode(ctx context.Context, code string) (d.Copy, error) {
	return s.copyWhere(ctx, "code=$1", code, d.ErrCopyUnknown)
}

func (s session) SaveCopy(ctx context.Context, c d.Copy) error {
	n, err := s.tx.Run(ctx, "save copy", `UPDATE library.copy SET state=$2,version=$3 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$3-1`, c.ID, c.State, c.Version)
	return saved(n, err, c.Version)
}

func (s session) OpenLoan(ctx context.Context, copyID value.ID) (d.Loan, error) {
	l, err := only(s.lent(ctx, `l.ended_at IS NULL AND l.copy_id=$1`, copyID))
	return l.Loan, err
}
