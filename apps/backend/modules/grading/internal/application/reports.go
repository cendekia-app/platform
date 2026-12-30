package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// ReportLine is one class in the list of reports.
type ReportLine struct {
	Class              Class
	Report             d.Report
	Subjects, HandedIn int
}

// ReportPupil is a pupil with what the homeroom teacher filled in. Register holds the days away of the daily register
// when every school day so far has a mark.
type ReportPupil struct {
	Pupil    Pupil
	Entry    d.Entry
	Register *Absences
}

// ReportSheet is the report work of one class.
type ReportSheet struct {
	ReportLine
	Term   Term
	Books  []BookLine
	Pupils []ReportPupil
	Mine   bool
	// Diniyah asks for the three words of an MDT report book (0062).
	Diniyah bool
}

func reportOf(reports map[value.ID]d.Report, class, semester value.ID) d.Report {
	if r, ok := reports[class]; ok {
		return r
	}
	return d.Report{Class: class, Semester: semester, Status: d.Draft}
}

// Reports lists the classes of a semester the caller may read.
func (s *Service) Reports(ctx context.Context, semester value.ID) (Term, []ReportLine, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return Term{}, nil, err
	}
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return term, nil, err
	}
	reach, err := s.School.Reach(ctx, ReadReports, term.On)
	if err != nil {
		return term, nil, err
	}
	teaching, err := s.School.Teaching(ctx, TeachingFilter{Year: term.SchoolYear})
	if err != nil {
		return term, nil, err
	}
	out := []ReportLine{}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		reports, err := tx.Reports(ctx, semester)
		if err != nil {
			return err
		}
		books, err := tx.Books(ctx, semester, ids(teaching))
		if err != nil {
			return err
		}
		for _, c := range term.Classes {
			if !reach.covers(c.ID) {
				continue
			}
			line := ReportLine{Class: c, Report: reportOf(reports, c.ID, semester)}
			for _, t := range teaching {
				if t.Class == c.ID {
					line.Subjects++
					if books[t.ID].Status == d.Submitted {
						line.HandedIn++
					}
				}
			}
			out = append(out, line)
		}
		return nil
	})
	return term, out, err
}

type classWork struct {
	sheet    ReportSheet
	teaching []Teaching
	pupils   []Pupil
	head     Letterhead
	homeroom string
	// homeroomID is the staff number under the homeroom teacher's signature.
	homeroomID string
}

// class finds a class the caller may act on under permission.
func (s *Service) class(ctx context.Context, class, semester value.ID, permission string) (classWork, error) {
	var w classWork
	if _, err := s.School.Caller(ctx); err != nil {
		return w, err
	}
	term, err := s.School.Term(ctx, semester)
	if err != nil {
		return w, err
	}
	w.sheet.Term = term
	reach, err := s.School.Reach(ctx, permission, term.On)
	if err != nil {
		return w, err
	}
	c, ok := term.class(class)
	if !ok || !reach.covers(class) {
		return w, d.ErrNotFound
	}
	w.sheet.Class = c
	if w.teaching, err = s.School.Teaching(ctx, TeachingFilter{Year: term.SchoolYear, Class: class}); err != nil {
		return w, err
	}
	if w.pupils, err = s.School.Pupils(ctx, class, term.On); err != nil {
		return w, err
	}
	if w.head, err = s.School.Letterhead(ctx, term.On); err != nil {
		return w, err
	}
	w.sheet.Diniyah = d.Diniyah(w.head.Level)
	if h := c.Homeroom; h != nil {
		names, err := s.School.StaffNames(ctx, []value.ID{*h})
		if err != nil {
			return w, err
		}
		w.homeroom = names[*h]
		if w.homeroomID, err = s.School.StaffNumber(ctx, *h, term.On); err != nil {
			return w, err
		}
	}
	return w, nil
}

func (w *classWork) load(ctx context.Context, tx Session) error {
	sheet := &w.sheet
	reports, err := tx.Reports(ctx, sheet.Term.ID)
	if err != nil {
		return err
	}
	sheet.Report = reportOf(reports, sheet.Class.ID, sheet.Term.ID)
	books, err := tx.Books(ctx, sheet.Term.ID, ids(w.teaching))
	if err != nil {
		return err
	}
	sheet.Subjects, sheet.HandedIn, sheet.Books = len(w.teaching), 0, make([]BookLine, len(w.teaching))
	for i, t := range w.teaching {
		sheet.Books[i] = BookLine{Teaching: t, Class: sheet.Class, Book: bookOf(books, t, sheet.Term.ID), Pupils: len(w.pupils)}
		if sheet.Books[i].Book.Status == d.Submitted {
			sheet.HandedIn++
		}
	}
	entries := map[value.ID]d.Entry{}
	if sheet.Report.Version > 0 {
		if entries, err = tx.Entries(ctx, sheet.Report.ID); err != nil {
			return err
		}
	}
	sheet.Pupils = make([]ReportPupil, len(w.pupils))
	for i, p := range w.pupils {
		e := entries[p.ID]
		e.Student = p.ID
		sheet.Pupils[i] = ReportPupil{Pupil: p, Entry: e}
	}
	return nil
}

// Report opens the report work of a class.
func (s *Service) Report(ctx context.Context, class, semester value.ID) (ReportSheet, error) {
	w, err := s.class(ctx, class, semester, ReadReports)
	if err != nil {
		return w.sheet, err
	}
	if err := s.Store.Within(ctx, false, func(tx Session) error { return w.load(ctx, tx) }); err != nil {
		return w.sheet, err
	}
	if err := s.offer(ctx, &w.sheet); err != nil {
		return w.sheet, err
	}
	return w.sheet, s.School.Seen(ctx, "getClassReport", w.pupilIDs())
}

// offer adds the days away the daily register knows, while the class can still change.
func (s *Service) offer(ctx context.Context, sheet *ReportSheet) error {
	reach, err := s.School.Reach(ctx, EditReports, sheet.Term.On)
	if err != nil || !reach.covers(sheet.Class.ID) {
		return nil //nolint:nilerr // whoever may not edit gets no offer
	}
	sheet.Mine = true
	if sheet.Report.Status != d.Draft {
		return nil
	}
	days, err := s.School.Absences(ctx, sheet.Class.ID, sheet.Term.First, sheet.Term.On)
	if err != nil {
		return err
	}
	for i, p := range sheet.Pupils {
		if a, ok := days[p.Pupil.ID]; ok && a.Complete {
			sheet.Pupils[i].Register = &a
		}
	}
	return nil
}

func (w *classWork) pupilIDs() []value.ID {
	out := make([]value.ID, len(w.pupils))
	for i, p := range w.pupils {
		out[i] = p.ID
	}
	return out
}

// move runs one write on the reports of a class under its lock.
func (s *Service) move(ctx context.Context, class, semester value.ID, version int32, permission string, fn func(tx Session, w *classWork, by d.Person) (Change, error)) (ReportSheet, error) {
	w, err := s.class(ctx, class, semester, permission)
	if err != nil {
		return w.sheet, err
	}
	by, err := s.School.Caller(ctx)
	if err != nil {
		return w.sheet, err
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		if err := tx.Hold(ctx, class, semester); err != nil {
			return err
		}
		if err := w.load(ctx, tx); err != nil {
			return err
		}
		if w.sheet.Report.Version != version {
			return &d.VersionError{Current: w.sheet.Report.Version}
		}
		c, err := fn(tx, &w, by)
		if err != nil {
			return err
		}
		c.Target, c.ID = "grading.class_report", w.sheet.Report.ID
		if err := tx.Record(ctx, c); err != nil {
			return err
		}
		return w.load(ctx, tx)
	})
	if err != nil {
		return w.sheet, err
	}
	return w.sheet, s.offer(ctx, &w.sheet)
}

// SaveReport saves what the homeroom teacher filled in for the pupils that changed.
func (s *Service) SaveReport(ctx context.Context, class, semester value.ID, version int32, entries []d.Entry) (ReportSheet, error) {
	seen := map[value.ID]bool{}
	for i, e := range entries {
		clean, err := e.Clean()
		if err != nil {
			return ReportSheet{}, err
		}
		if seen[e.Student] {
			return ReportSheet{}, d.ErrNotFound
		}
		entries[i], seen[e.Student] = clean, true
	}
	return s.move(ctx, class, semester, version, EditReports, func(tx Session, w *classWork, by d.Person) (Change, error) {
		if w.sheet.Report.Status != d.Draft {
			return Change{}, d.ErrReportLocked
		}
		for _, e := range entries {
			if !slices.ContainsFunc(w.pupils, func(p Pupil) bool { return p.ID == e.Student }) {
				return Change{}, d.ErrNotFound
			}
		}
		if err := tx.SaveReport(ctx, &w.sheet.Report, by); err != nil {
			return Change{}, err
		}
		return Change{Action: "grading.report_card.update", Fields: map[string]any{"pupils": len(entries)}}, tx.SaveEntries(ctx, w.sheet.Report.ID, entries)
	})
}

// complete refuses a class with a subject that is not handed in or a pupil whose absences are missing (FR-010).
func (sheet *ReportSheet) complete() error {
	short := &d.IncompleteError{Subjects: sheet.Subjects - sheet.HandedIn}
	for _, p := range sheet.Pupils {
		if !p.Entry.Counted() || sheet.Diniyah && !p.Entry.Given() {
			short.Pupils++
		}
	}
	if short.Subjects > 0 || short.Pupils > 0 || sheet.Subjects == 0 || len(sheet.Pupils) == 0 {
		return short
	}
	return nil
}

// SubmitReport sends a complete class to the principal.
func (s *Service) SubmitReport(ctx context.Context, class, semester value.ID, version int32) (ReportSheet, error) {
	return s.move(ctx, class, semester, version, "grading.report_card.submit", func(tx Session, w *classWork, by d.Person) (Change, error) {
		sheet := &w.sheet
		if sheet.Report.Status != d.Draft {
			return Change{}, d.ErrReportState
		}
		if err := sheet.complete(); err != nil {
			return Change{}, err
		}
		sheet.Report.Status, sheet.Report.Reason = d.Submitted, ""
		return Change{Action: "grading.report_card.submit", Fields: map[string]any{"status": d.Submitted, "pupils": len(sheet.Pupils)}}, tx.SaveReport(ctx, &sheet.Report, by)
	})
}

// ReturnReport sends a class back to its homeroom teacher, also after it was published.
func (s *Service) ReturnReport(ctx context.Context, class, semester value.ID, version int32, reason string) (ReportSheet, error) {
	return s.move(ctx, class, semester, version, "grading.report_card.return", func(tx Session, w *classWork, by d.Person) (Change, error) {
		if w.sheet.Report.Status == d.Draft {
			return Change{}, d.ErrReportState
		}
		from := w.sheet.Report.Status
		w.sheet.Report.Status, w.sheet.Report.Reason = d.Draft, strings.TrimSpace(reason)
		return Change{Action: "grading.report_card.return", Fields: map[string]any{"status": d.Draft, "from": from}}, tx.SaveReport(ctx, &w.sheet.Report, by)
	})
}

// PublishReport issues the cards of a class that differ from what the family already has.
func (s *Service) PublishReport(ctx context.Context, class, semester value.ID, version int32) (ReportSheet, error) {
	return s.move(ctx, class, semester, version, "grading.report_card.publish", func(tx Session, w *classWork, by d.Person) (Change, error) {
		if w.sheet.Report.Status != d.Submitted {
			return Change{}, d.ErrReportState
		}
		// A subject or a pupil may have come to the class since it was handed in.
		if err := w.sheet.complete(); err != nil {
			return Change{}, err
		}
		cards, err := w.compose(ctx, tx)
		if err != nil {
			return Change{}, err
		}
		held, err := tx.Cards(ctx, class, semester)
		if err != nil {
			return Change{}, err
		}
		issue := make([]d.Card, 0, len(cards))
		for _, c := range cards {
			if last, ok := held[c.Student]; ok {
				same, err := equal(last.Content, c.Content)
				if err != nil {
					return Change{}, err
				}
				if same {
					continue
				}
			}
			last, err := tx.LatestRevision(ctx, c.Student, semester)
			if err != nil {
				return Change{}, err
			}
			c.Revision, c.IssuedOn = last+1, value.DayOf(by.At)
			issue = append(issue, c)
		}
		if err := tx.Issue(ctx, issue, by); err != nil {
			return Change{}, err
		}
		if err := publishRubrics(ctx, tx, w.sheet); err != nil {
			return Change{}, err
		}
		w.sheet.Report.Status, w.sheet.Report.Reason = d.Published, ""
		return Change{Action: "grading.report_card.publish", Fields: map[string]any{"status": d.Published, "pupils": len(cards), "issued": len(issue)}}, tx.SaveReport(ctx, &w.sheet.Report, by)
	})
}

func equal(a, b d.CardContent) (bool, error) {
	x, err := json.Marshal(a)
	if err != nil {
		return false, fmt.Errorf("compare report cards: %w", err)
	}
	y, err := json.Marshal(b)
	if err != nil {
		return false, fmt.Errorf("compare report cards: %w", err)
	}
	return bytes.Equal(x, y), nil
}

// cardSubjects is one subject as it stands on the card of each pupil of a class.
func cardSubjects(line BookLine, pupils []Row, diniyah bool) []d.CardSubject {
	finals, out := make([]*int32, len(pupils)), make([]d.CardSubject, len(pupils))
	for i, row := range pupils {
		text, english := row.Text, ""
		if text == "" {
			text, english = row.Composed, row.ComposedEnglish
		}
		finals[i] = row.Final
		out[i] = d.CardSubject{Name: line.Teaching.Subject, NameArabic: line.Teaching.SubjectArabic, NameEnglish: line.Teaching.SubjectEnglish, Category: line.Teaching.Category, Reporting: line.Teaching.Reporting, Score: row.Final, Description: text, DescriptionEnglish: english}
		if row.Final != nil && len(line.Teaching.Grades) > 0 {
			out[i].Grade, out[i].Scale = d.GradeOf(line.Teaching.Grades, *row.Final), line.Teaching.Scale
		}
	}
	if !diniyah {
		return out
	}
	average := d.ClassAverage(finals)
	for i, final := range finals {
		out[i].ClassAverage = average
		if final != nil {
			out[i].Letter = d.Letter(*final, line.Book.Plan.Passing)
		}
	}
	return out
}

// compose builds the card of every pupil from the scores and entries as they stand.
func (w *classWork) compose(ctx context.Context, tx Session) ([]d.Card, error) {
	sheet, head := &w.sheet, w.head
	subjects := make([][]d.CardSubject, len(w.pupils))
	for i, line := range sheet.Books {
		var r Results
		if line.Book.Version > 0 {
			var err error
			if r, err = tx.Results(ctx, line.Book.ID); err != nil {
				return nil, err
			}
		}
		all, _ := rows(w.teaching[i], line.Book, w.pupils, r)
		for n, subject := range cardSubjects(line, all, sheet.Diniyah) {
			subjects[n] = append(subjects[n], subject)
		}
	}
	cards := make([]d.Card, len(w.pupils))
	for i, p := range sheet.Pupils {
		e := p.Entry
		if !sheet.Diniyah {
			e.Manners = d.Manners{}
		}
		cards[i] = d.Card{Student: p.Pupil.ID, Semester: sheet.Term.ID, Class: sheet.Class.ID, Content: d.CardContent{
			SchoolName: head.Name, SchoolNumber: head.Number, Address: head.Address, Place: head.Place, Principal: head.Principal, PrincipalID: head.PrincipalID, Homeroom: w.homeroom, HomeroomID: w.homeroomID,
			Name: p.Pupil.Name, NIS: p.Pupil.NIS, NISN: p.Pupil.NISN,
			ClassName: sheet.Class.Name, Phase: d.Phase(head.Level, sheet.Class.Grade), SchoolYear: sheet.Term.YearName, Semester: sheet.Term.Number,
			Subjects: append([]d.CardSubject{}, subjects[i]...), Cocurricular: e.Cocurricular, Activities: append([]d.Activity{}, e.Activities...),
			Sick: count(e.Sick), Excused: count(e.Excused), Unexcused: count(e.Unexcused), Note: e.Note, Height: d.Tenths(e.Height), Weight: d.Tenths(e.Weight),
			Diniyah: sheet.Diniyah, Manners: e.Manners,
		}}
	}
	return cards, nil
}

func count(v *int32) int32 {
	if v == nil {
		return 0
	}
	return *v
}

// Cards returns the reports of a class as they will be printed: what was issued once the class is published, else a
// draft with revision 0.
func (s *Service) Cards(ctx context.Context, class, semester value.ID) ([]d.Card, error) {
	w, err := s.class(ctx, class, semester, ReadReports)
	if err != nil {
		return nil, err
	}
	var out []d.Card
	err = s.Store.Within(ctx, false, func(tx Session) error {
		if err := w.load(ctx, tx); err != nil {
			return err
		}
		if w.sheet.Report.Status != d.Published {
			out, err = w.compose(ctx, tx)
			return err
		}
		held, err := tx.Cards(ctx, class, semester)
		for _, c := range held {
			out = append(out, c)
		}
		slices.SortFunc(out, func(a, b d.Card) int {
			return strings.Compare(strings.ToLower(a.Content.Name)+a.Student.String(), strings.ToLower(b.Content.Name)+b.Student.String())
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	seen := make([]value.ID, len(out))
	for i, c := range out {
		seen[i] = c.Student
	}
	return out, s.School.Seen(ctx, "listClassCards", seen)
}

// IssuedScore is one subject of an issued report card.
type IssuedScore struct {
	Subject string
	Score   int32
}

// IssuedScores answers what pupils scored on their issued report cards, newest semester first.
func (s *Service) IssuedScores(ctx context.Context, students []value.ID) (map[value.ID][]IssuedScore, error) {
	var cards []d.Card
	if err := s.Store.Within(ctx, false, func(tx Session) (err error) {
		cards, err = tx.IssuedCards(ctx, students)
		return err
	}); err != nil {
		return nil, err
	}
	out := make(map[value.ID][]IssuedScore, len(students))
	for _, c := range cards {
		for _, line := range c.Content.Subjects {
			if line.Score != nil {
				out[c.Student] = append(out[c.Student], IssuedScore{Subject: line.Name, Score: *line.Score})
			}
		}
	}
	return out, nil
}

// PupilCards lists what a pupil was issued: the latest card of each semester, newest first, or every revision of the
// semester that is given (FR-012).
func (s *Service) PupilCards(ctx context.Context, student, semester value.ID) ([]d.Card, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return nil, err
	}
	if err := s.School.MayRead(ctx, student); err != nil {
		return nil, err
	}
	var out []d.Card
	if err := s.Store.Within(ctx, false, func(tx Session) (err error) {
		if semester != (value.ID{}) {
			out, err = tx.Revisions(ctx, student, semester)
			return err
		}
		out, err = tx.PupilCards(ctx, student)
		return err
	}); err != nil {
		return nil, err
	}
	return out, s.School.Seen(ctx, "listPupilCards", []value.ID{student})
}
