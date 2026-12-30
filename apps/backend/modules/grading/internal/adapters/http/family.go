package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

func (h Handler) familyContracts(c app.Contracts) {
	app.Handle[struct{}, result[ReportCards]](c, app.ChildScope, "grading.report_card.read", huma.Operation{
		OperationID: "listChildReportCards", Method: "GET", Path: "/family/report-cards", Summary: "Read the report cards of one's own child",
		Description: "The latest issued revision of each semester, newest first; never a draft. The read is audited. Problems: child-not-found" + always + ".",
	}, h.childCards)
	app.Handle[listRubricsInput, result[ChildRubricResults]](c, app.ChildScope, "grading.report_card.read", huma.Operation{
		OperationID: "listChildRubricResults", Method: "GET", Path: "/family/rubric-results", Summary: "Baca hasil rubrik anak sendiri",
		Description: "Grade book columns scored with a rubric, as published with the report cards, newest first. The read is audited. Problems: child-not-found" + always + ".",
	}, h.childRubrics)
}

func (h Handler) childCards(ctx context.Context, _ *struct{}) (*result[ReportCards], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	return h.cards(func() ([]domain.Card, error) { return h.family.Cards(ctx) })
}
