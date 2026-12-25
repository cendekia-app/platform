package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational/internal/domain"
)

// each maps a list and never answers null.
func each[A, B any](in []A, to func(A) B) []B {
	out := make([]B, len(in))
	for i, x := range in {
		out[i] = to(x)
	}
	return out
}

// some leaves an empty text out of the answer.
func some(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func (f PartnerForm) partner(id value.ID, version int32) domain.Partner {
	return domain.Partner{ID: id, Name: f.Name, Kind: f.Kind, Address: f.Address, Contact: f.Contact, Agreement: f.Agreement, AgreementUntil: f.AgreementUntil, Archived: f.Archived, Version: version}
}

func partnerBody(p domain.Partner) VocationalPartner {
	return VocationalPartner{ID: p.ID, PartnerForm: PartnerForm{Name: p.Name, Kind: p.Kind, Address: p.Address, Contact: p.Contact, Agreement: p.Agreement, AgreementUntil: p.AgreementUntil, Archived: p.Archived}, Version: p.Version}
}

func (t VacancyText) vacancy() domain.Vacancy {
	return domain.Vacancy{Title: t.Title, Description: t.Description, How: t.How, Until: t.Until}
}

func vacancyText(v domain.Vacancy) VacancyText {
	return VacancyText{Title: v.Title, Description: v.Description, How: v.How, Until: v.Until}
}

func vacancyBody(v domain.Vacancy) VocationalVacancy {
	return VocationalVacancy{ID: v.ID, VacancyForm: VacancyForm{PartnerID: v.Partner, VacancyText: vacancyText(v)}, Closed: v.Closed, Version: v.Version}
}

func (t PlacementTerms) placement() domain.Placement {
	return domain.Placement{Supervisor: t.SupervisorID, Mentor: t.Mentor, Ends: t.Ends, Mode: t.Mode, Consent: t.Consent}
}

func placementBody(p application.PlacementLine) VocationalPlacement {
	return VocationalPlacement{ID: p.ID, StudentID: p.Student, Name: p.Name, PartnerID: p.Partner, Partner: p.PartnerName, Starts: p.Starts,
		PlacementTerms: PlacementTerms{SupervisorID: p.Supervisor, Mentor: p.Mentor, Ends: p.Ends, Mode: p.Mode, Consent: p.Consent}, Supervisor: p.SupervisorName,
		Entries: p.Entries, Unread: p.Unread, Visits: p.Visits, Assessed: p.Assessed, Needs: PlacementNeeds(p.Needs), CancelReason: some(p.Reason), Version: p.Version}
}

func entryBody(e domain.Entry) InternshipEntry {
	return InternshipEntry{Day: e.Day, InternshipEntryText: InternshipEntryText{Status: e.Status, Text: e.Text}, Version: e.Version, Read: e.Read}
}

func visitBody(v domain.Visit) PlacementVisit {
	return PlacementVisit{Day: v.Day, VisitForm: VisitForm{Way: v.Way, Note: v.Note}}
}

func assessmentBody(a domain.Assessment) *InternshipAssessment {
	if a.Version == 0 {
		return nil
	}
	return &InternshipAssessment{InternshipAssessmentForm: InternshipAssessmentForm{Goals: each(a.Goals, func(g domain.Goal) InternshipGoal { return InternshipGoal(g) }), Absent: a.Absent, Mentor: a.Mentor, On: a.On, Note: a.Note, Certificate: a.Certificate}, Version: a.Version}
}

func placementPageBody(p application.PlacementPage) VocationalPlacementPage {
	return VocationalPlacementPage{VocationalPlacement: placementBody(p.PlacementLine), Address: p.Partner.Address, Contact: p.Partner.Contact, Mine: p.Mine,
		Journal: each(p.Journal, entryBody), Followed: each(p.Visits, visitBody), Assessment: assessmentBody(p.Assessment), Goals: p.Goals, NISN: p.Card.NISN, Class: p.Card.Class, Today: p.Today}
}

func (f CompetencyTestForm) test(id value.ID, version int32) domain.Test {
	return domain.Test{ID: id, Scheme: f.Scheme, Pattern: f.Pattern, Body: f.Body, Examiner: f.Examiner, Place: f.Place, On: f.On, Version: version}
}

func testBody(t application.TestRow) CompetencyTest {
	return CompetencyTest{ID: t.ID, TestPlan: TestPlan{Scheme: t.Scheme, Pattern: t.Pattern, Body: t.Body, Examiner: t.Examiner, Place: t.Place, On: t.On},
		Students: t.Students, Competent: t.Competent, Judged: t.Judged, CancelReason: some(t.Reason), Version: t.Version}
}

func (f CompetencyResultForm) result() domain.Result {
	return domain.Result{Student: f.StudentID, Outcome: f.Outcome, Score: f.Score, Certificate: f.Certificate}
}

func markBody(r domain.Result) *CompetencyMark {
	if r.Outcome == "" {
		return nil
	}
	return &CompetencyMark{Outcome: r.Outcome, Score: r.Score, Certificate: r.Certificate}
}

func testPageBody(p application.TestPage) CompetencyTestPage {
	row := application.TestRow{Test: p.Test, Students: int32(len(p.Sitters))} //nolint:gosec // at most 100
	for _, s := range p.Sitters {
		row.Judged = row.Judged || s.Outcome != ""
		if s.Outcome == domain.Competent {
			row.Competent++
		}
	}
	return CompetencyTestPage{CompetencyTest: testBody(row), Today: p.Today, Sitters: each(p.Sitters, func(s application.Sitter) CompetencySitter {
		return CompetencySitter{StudentID: s.Student, Name: s.Name, Result: markBody(s.Result)}
	})}
}

func overviewBody(o application.Overview) ChildVocational {
	return ChildVocational{
		Internships: each(o.Placements, func(p application.ChildPlacement) ChildInternship {
			return ChildInternship{ID: p.ID, Partner: p.Partner.Name, Address: p.Partner.Address, Contact: p.Partner.Contact, Mentor: p.Mentor, Supervisor: p.SupervisorName, Starts: p.Starts, Ends: p.Ends, Mode: p.Mode,
				Journal: each(p.Journal, entryBody), Writable: p.Writable, Followed: each(p.Visits, visitBody), Assessment: assessmentBody(p.Assessment)}
		}),
		Tests: each(o.Tests, func(t application.ChildTest) ChildCompetencyTest {
			return ChildCompetencyTest{ID: t.ID, Scheme: t.Scheme, Pattern: t.Pattern, Body: t.Body, Place: t.Place, On: t.On, Result: markBody(t.Result)}
		}),
		Vacancies: each(o.Vacancies, func(v application.ChildVacancy) ChildVacancy {
			return ChildVacancy{ID: v.ID, VacancyText: vacancyText(v.Vacancy), Partner: v.PartnerName, Address: v.PartnerAddress}
		}),
		Today: o.Today,
	}
}
