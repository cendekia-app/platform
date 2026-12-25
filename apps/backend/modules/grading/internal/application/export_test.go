package application

import (
	"testing"

	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// AC-007 of spec 0067: the worksheet holds the grade under its own head.
func TestWorksheetHoldsTheGrade(t *testing.T) {
	row := scoreRow(d.CardContent{Name: "Siswa Contoh"}, d.CardSubject{Name: "Fisika", Score: new(int32(81)), Grade: "A"}, "Terbit")
	columns := ScoreExport{}.Columns()
	if len(row) != len(columns) {
		t.Fatalf("%d cells under %d heads", len(row), len(columns))
	}
	want := map[string]any{"name": "Siswa Contoh", "subject": "Fisika", "score": int64(81), "grade": "A", "status": "Terbit"}
	for i, column := range columns {
		if w, ok := want[column.Key]; ok && row[i] != w {
			t.Errorf("%s = %v, want %v", column.Header, row[i], w)
		}
	}
}
