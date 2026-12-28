package export

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrMismatch is what a Check returns when a module's own totals disagree.
var ErrMismatch = errors.New("export: the module's totals do not agree")

// errSealed means a query selected bytes that nothing opened. They never leave as they are.
var errSealed = errors.New("export: a cell still holds bytes")

// moments are written with their offset, so a copy reads the same in every time zone.
var jakarta = time.FixedZone("WIB", 7*60*60)

// Dataset is one table of the school's own copy of its data (spec 0050). The
// owning module contributes it to the "export.datasets" group and the importer
// writes the file, so a new module joins the copy without either one changing.
type Dataset struct {
	Name  string // the file name: "siswa"
	Title string // "Siswa"
	// Tables are the database tables this dataset carries, schema first. A test
	// compares them with the schema, so no table is left out unnoticed.
	Tables []string
	// SQL reads only the module's own schema and only tenancy.current_unit().
	// Each selected name is the column's heading.
	SQL string
	// Open replaces the sealed cells of a row with readable text. Nil when a dataset has none.
	Open func(ctx context.Context, row []any) error
}

// Check lets a module refuse a copy of books that do not agree. It reads in the
// same snapshot as the datasets.
type Check struct {
	Name string
	Run  func(ctx context.Context, tx pgx.Tx) error
}

// Read yields the headings, then every row, as text, whole numbers or nil.
func (d Dataset) Read(ctx context.Context, tx pgx.Tx, head func([]string) error, yield func([]any) error) error {
	rows, err := tx.Query(ctx, d.SQL)
	if err != nil {
		return fmt.Errorf("export %s: %w", d.Name, err)
	}
	defer rows.Close()
	fields := rows.FieldDescriptions()
	names := make([]string, len(fields))
	for i, f := range fields {
		names[i] = f.Name
	}
	if err := head(names); err != nil {
		return err
	}
	for rows.Next() {
		row, err := rows.Values()
		if err != nil {
			return fmt.Errorf("export %s: read row: %w", d.Name, err)
		}
		if d.Open != nil {
			if err := d.Open(ctx, row); err != nil {
				return fmt.Errorf("export %s: open row: %w", d.Name, err)
			}
		}
		for i, v := range row {
			if row[i], err = plain(v, fields[i].DataTypeOID); err != nil {
				return fmt.Errorf("export %s, %s: %w", d.Name, names[i], err)
			}
		}
		if err := yield(row); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("export %s: %w", d.Name, err)
	}
	return nil
}

// plain turns a database value into text, a whole number or nil.
func plain(v any, oid uint32) (any, error) {
	switch x := v.(type) {
	case nil, string, int64:
		return x, nil
	case int16:
		return int64(x), nil
	case int32:
		return int64(x), nil
	case bool:
		if x {
			return "ya", nil
		}
		return "tidak", nil
	case [16]byte:
		return value.ID(x).String(), nil
	case time.Time:
		if oid == pgtype.DateOID {
			return x.Format(time.DateOnly), nil
		}
		return x.In(jakarta).Format(time.RFC3339), nil
	case pgtype.Time:
		return time.UnixMicro(x.Microseconds).UTC().Format("15:04"), nil
	case []any:
		return list(x)
	case []byte:
		return nil, errSealed
	}
	return nil, fmt.Errorf("export: a cell holds a %T", v)
}

// list writes an array of texts as one readable cell. A query casts anything richer to text.
func list(items []any) (any, error) {
	texts := make([]string, len(items))
	for i, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("export: a list holds a %T", item)
		}
		texts[i] = s
	}
	return strings.Join(texts, "; "), nil
}
