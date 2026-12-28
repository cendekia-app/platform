package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// ScoreExport is the worksheet a school copies into e-Rapor or RDM: one row per pupil and subject.
type ScoreExport struct{ Service *Service }

func (ScoreExport) Name() string       { return "grading.report_scores" }
func (ScoreExport) Title() string      { return "Nilai rapor" }
func (ScoreExport) Permission() string { return ReadReports }
func (ScoreExport) Filters() []string  { return []string{"classGroupId", "semesterId"} }
func (ScoreExport) Columns() []export.Column {
	return []export.Column{
		{Key: "nis", Header: "NIS", Kind: export.Text}, {Key: "nisn", Header: "NISN", Kind: export.Text},
		{Key: "name", Header: "Nama", Kind: export.Text}, {Key: "class", Header: "Rombel", Kind: export.Text},
		{Key: "subject", Header: "Mata pelajaran", Kind: export.Text}, {Key: "score", Header: "Nilai akhir", Kind: export.Number},
		{Key: "grade", Header: "Predikat", Kind: export.Text},
		{Key: "description", Header: "Uraian", Kind: export.Text}, {Key: "status", Header: "Status", Kind: export.Text},
	}
}

func (e ScoreExport) Rows(ctx context.Context, filters map[string]string, yield func([]any) error) error {
	if e.Service == nil {
		return d.ErrUnavailable
	}
	class, err := value.ParseID(filters["classGroupId"])
	if err != nil {
		return d.ErrNotFound
	}
	semester, err := value.ParseID(filters["semesterId"])
	if err != nil {
		return d.ErrNotFound
	}
	cards, err := e.Service.Cards(ctx, class, semester)
	if err != nil {
		return err
	}
	for _, card := range cards {
		c, status := card.Content, "Terbit"
		if card.Revision == 0 {
			status = "Konsep"
		}
		for _, s := range c.Subjects {
			if err := yield(scoreRow(c, s, status)); err != nil {
				return err
			}
		}
	}
	return nil
}

func scoreRow(c d.CardContent, s d.CardSubject, status string) []any {
	var score any
	if s.Score != nil {
		score = int64(*s.Score)
	}
	return []any{c.NIS, c.NISN, c.Name, c.ClassName, s.Name, score, s.Grade, s.Description, status}
}
