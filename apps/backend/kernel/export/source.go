// Package export is how a module offers one of its lists for download. The
// owning module registers a Source, and the importer writes the file, so
// neither module depends on the other (spec 0008).
package export

import "context"

// Column kinds decide how a cell is written to CSV and Excel.
const (
	Text   = "text"
	Number = "number"
	Money  = "money"
	Date   = "date"
	Phone  = "phone"
	NIK    = "nik" // always written masked (FR-035)
)

// Column is one column of an exported list.
type Column struct {
	Key, Header string // Header in Indonesian
	Kind        string
}

// Source is a list that can be exported.
type Source interface {
	Name() string       // "people.students"
	Title() string      // "Daftar siswa"
	Permission() string // the list operation's permission; the relation is applied inside Rows
	Filters() []string  // the list operation's query parameter names
	Columns() []Column
	// Rows yields the list in the caller's scope and in list order, one value per column.
	Rows(ctx context.Context, filters map[string]string, yield func(row []any) error) error
}
