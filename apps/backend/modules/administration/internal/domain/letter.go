package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// State is where a letter or a graduation stands.
type State string

const (
	Draft     State = "draft"
	Submitted State = "submitted"
	Issued    State = "issued"
	Void      State = "void" // letters only
)

// open tells whether the principal may still decide.
func (s State) open() bool { return s == Draft || s == Submitted }

// Certificate states facts about a pupil. Any other letter has an addressee and a subject.
const Certificate = "certificate"

// Head is the school as a document names it. It is kept with every issued document.
type Head struct {
	School      string `json:"school"`
	Number      string `json:"number"` // NPSN, or NSM without one
	Address     string `json:"address"`
	Contact     string `json:"contact"`
	Place       string `json:"place"`
	Principal   string `json:"principal"`
	PrincipalID string `json:"principalId"` // staff number with its kind
}

// Pupil is a pupil as a document names them. Empty fields are not recorded.
type Pupil struct {
	ID         value.ID   `json:"id"`
	Name       string     `json:"name"`
	NIS        string     `json:"nis"`
	NISN       string     `json:"nisn"`
	BirthPlace string     `json:"birthPlace"`
	BornOn     value.Date `json:"bornOn"`
	ClassName  string     `json:"className"`
}

// LetterText is what the office writes.
type LetterText struct {
	Kind, Subject, Addressee, Attachment, Body string
	Student                                    *value.ID
}

// Clean trims the texts and asks for what each kind needs.
func (t LetterText) Clean() (LetterText, error) {
	t.Subject, t.Addressee = strings.TrimSpace(t.Subject), strings.TrimSpace(t.Addressee)
	t.Attachment, t.Body = strings.TrimSpace(t.Attachment), strings.TrimSpace(t.Body)
	switch {
	case t.Subject == "":
		return t, &FieldError{"body.subject", "Isi perihal surat"}
	case t.Kind != Certificate && t.Addressee == "":
		return t, &FieldError{"body.addressee", "Isi tujuan surat"}
	case t.Body == "":
		return t, &FieldError{"body.body", "Isi surat masih kosong"}
	}
	return t, nil
}

// Letter is an outgoing letter. Head, About, Number and IssuedOn are set when the principal issues it.
type Letter struct {
	ID value.ID
	LetterText
	State    State
	Reason   string // why it was returned or voided
	Number   string
	IssuedOn *value.Date
	Head     *Head
	About    *Pupil
	Version  int32
}

func (l *Letter) next() { l.Version++ }

// Edit replaces the text of a draft.
func (l *Letter) Edit(t LetterText) error {
	if l.State != Draft {
		return ErrState
	}
	l.LetterText = t
	l.next()
	return nil
}

func (l *Letter) Submit() error {
	if l.State != Draft {
		return ErrState
	}
	l.State, l.Reason = Submitted, ""
	l.next()
	return nil
}

// Return sends a submitted letter back to the office.
func (l *Letter) Return(reason string) error {
	if l.State != Submitted {
		return ErrState
	}
	l.State, l.Reason = Draft, reason
	l.next()
	return nil
}

// Issue fixes the letter as it leaves the school. The caller adds the number.
func (l *Letter) Issue(head Head, about *Pupil, on value.Date) error {
	switch {
	case !l.State.open():
		return ErrState
	case head.Principal == "":
		return ErrNoPrincipal
	}
	l.State, l.Reason, l.Head, l.About, l.IssuedOn = Issued, "", &head, about, &on
	l.next()
	return nil
}

// Cancel voids an issued letter. It keeps its text and number.
func (l *Letter) Cancel(reason string) error {
	if l.State != Issued {
		return ErrState
	}
	l.State, l.Reason = Void, reason
	l.next()
	return nil
}

// Incoming is one entry of the register of incoming letters.
type Incoming struct {
	ID                                             value.ID
	Number                                         string
	ReceivedOn, WrittenOn                          value.Date
	LetterNumber, Sender, Summary, Addressee, Note string
	Version                                        int32
}

// Clean trims the texts and checks the days.
func (i Incoming) Clean(today value.Date) (Incoming, error) {
	for _, text := range []*string{&i.LetterNumber, &i.Sender, &i.Summary, &i.Addressee, &i.Note} {
		*text = strings.TrimSpace(*text)
	}
	switch {
	case i.Sender == "":
		return i, &FieldError{"body.sender", "Isi pengirim surat"}
	case i.Summary == "":
		return i, &FieldError{"body.summary", "Isi ringkasan surat"}
	case i.ReceivedOn.After(today):
		return i, &FieldError{"body.receivedOn", "Tanggal belum terjadi"}
	case i.WrittenOn.After(i.ReceivedOn):
		return i, &FieldError{"body.writtenOn", "Tanggal surat harus sebelum tanggal terima"}
	}
	return i, nil
}
