package domain

import (
	"crypto/sha256"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Statement is a text the guardian agrees to when the child takes the seat (0059/FR-012). Its place in the list, from 1, is its number,
// because an open wave never changes.
type Statement struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Version names the exact words somebody agreed to.
func (s Statement) Version() Digest { return sha256.Sum256([]byte(s.Title + "\n" + s.Text)) }

// Agreement is one statement a guardian agreed to. By names no staff when the family did it online.
type Agreement struct {
	Statement int32
	Version   Digest
	Name      string // of the guardian who agreed
	By        Person
}

func (f *Form) checkStatements() error {
	if len(f.Statements) > maxStatements {
		return &FieldError{"body.form.statements", "Paling banyak 8 pernyataan"}
	}
	for n := range f.Statements {
		s, at := &f.Statements[n], "body.form.statements."+strconv.Itoa(n)
		title, err := line(s.Title, at+".title", "Isi judul pernyataan", maxLabel)
		if err != nil {
			return err
		}
		text, ok := form.CleanText(s.Text, true)
		if !ok || text == "" || utf8.RuneCountInString(text) > maxStatement {
			return &FieldError{at + ".text", "Tulis isi pernyataan, paling banyak 3.000 huruf"}
		}
		s.Title, s.Text = title, text
	}
	return nil
}

// Asked is the form as it stands for this child: the later questions open once the family took the seat (FR-012).
func (a Application) Asked(sections []Section) []Section {
	if a.Status == Accepted || a.Status == Enrolled {
		return sections
	}
	return AtRegistration(sections)
}

// ReRegisters refuses the later part before the family took the seat and after the child became a pupil (BR-008).
func (a Application) ReRegisters() error {
	if a.Status != Accepted {
		return ErrState
	}
	return nil
}

// CountOpen notes what a child with a seat still owes: required answers, papers the office has not seen and statements.
func (a *Application) CountOpen(i Intake, sections []Section, given []Answers) {
	papers := slices.Concat(i.Documents, i.LaterDocuments)
	n := len(Missing(a.Asked(sections), given)) + len(i.Form.Statements) - len(a.Agreed) + len(papers) - a.SeenOf(papers)
	a.Open = &n
}

// Agree returns the agreements that are new. Somebody who agreed twice agreed once.
func (a Application) Agree(f Form, numbers []int32, name string, by Person) ([]Agreement, error) {
	var out []Agreement
	for _, n := range numbers {
		if n < 1 || int(n) > len(f.Statements) {
			return nil, &FieldError{"body.statements", "Pilih pernyataan dari gelombang ini"}
		}
		same := func(x Agreement) bool { return x.Statement == n }
		if slices.ContainsFunc(a.Agreed, same) || slices.ContainsFunc(out, same) {
			continue
		}
		out = append(out, Agreement{Statement: n, Version: f.Statements[n-1].Version(), Name: name, By: by})
	}
	return out, nil
}

// Agreer tidies the name of the guardian who agreed at the counter.
func Agreer(name string) (string, error) {
	return line(name, "body.agreedBy", "Isi nama wali yang menyetujui", 150)
}

// decide notes the day of the letter (FR-020).
func (a *Application) decide(by Person) {
	day := value.DayOf(by.At)
	a.DecidedOn = &day
}
