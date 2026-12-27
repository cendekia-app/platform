package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var monday = value.DayOf(time.Date(2027, time.February, 1, 5, 0, 0, 0, time.UTC))

func TestCreditsWeighTheWayOfLearning(t *testing.T) {
	t.Parallel()
	l := Learner{ID: value.NewID(), Joined: monday}
	for name, c := range map[string]struct {
		kind, mode string
		minutes    int32
		want       int32
	}{
		"one hour of Paket A":            {PaketA, FaceToFace, 35, 10},
		"two hours of tutorial":          {PaketB, Tutorial, 80, 10},
		"three hours alone":              {PaketC, Independent, 135, 10},
		"half an hour is rounded down":   {PaketC, FaceToFace, 22, 4},
		"a skills programme has no such": {Skill, FaceToFace, 90, 0},
	} {
		s := Session{ID: value.NewID(), Day: monday, Minutes: c.minutes, Mode: c.mode, Version: 1}
		got := Programme{Kind: c.kind}.Follow(l, []Session{s}, Marks{s.ID: {l.ID: Present}})
		if got.CreditTenths != c.want {
			t.Errorf("%s: %d tenths, want %d", name, got.CreditTenths, c.want)
		}
	}
}

// AC-005: one point under the pass or one session short gives no certificate, and the title follows kind and accreditation.
func TestCertificateNeedsEverything(t *testing.T) {
	t.Parallel()
	cut, sew := Material{value.NewID(), "Pola"}, Material{value.NewID(), "Jahit"}
	p := Programme{Name: "Menjahit", Kind: Skill, Materials: []Material{cut, sew}, Pass: 70, Share: 75}
	good := map[value.ID]int32{cut.ID: 70, sew.ID: 88}
	enough := Progress{Held: 4, Attended: 3}
	if c, err := p.Certify(Learner{Joined: monday}, enough, good); err != nil || len(c.Materials) != 2 || c.Materials[0] != (MaterialScore{"Pola", 70}) {
		t.Fatalf("certificate %+v: %v", c, err)
	}
	for name, c := range map[string]struct {
		progress Progress
		scores   map[value.ID]int32
	}{
		"one point under":   {enough, map[value.ID]int32{cut.ID: 69, sew.ID: 88}},
		"a missing score":   {enough, map[value.ID]int32{sew.ID: 88}},
		"one session short": {Progress{Held: 4, Attended: 2}, good},
		"no session held":   {Progress{}, good},
	} {
		if _, err := p.Certify(Learner{}, c.progress, c.scores); !errors.Is(err, ErrNotReady) {
			t.Errorf("%s: %v", name, err)
		}
	}
	paket := p
	paket.Kind = PaketB
	if _, err := paket.Certify(Learner{}, enough, good); !errors.Is(err, ErrNoCertificate) {
		t.Errorf("Paket B: %v", err)
	}
	held := Accreditation{Number: "A-1", Until: monday}
	tutoring := p
	tutoring.Kind = Tutoring
	for name, c := range map[string]struct {
		p    Programme
		a    Accreditation
		on   value.Date
		want string
	}{
		"the last valid day": {p, held, monday, Competency},
		"a day late":         {p, held, monday.AddDays(1), Completion},
		"no accreditation":   {p, Accreditation{}, monday, Completion},
		"tutoring":           {tutoring, held, monday, Completion},
	} {
		if got := c.p.CertificateKind(c.a, c.on); got != c.want {
			t.Errorf("%s: %s", name, got)
		}
	}
}

func TestSessionsClashOnlyWhenTheyOverlap(t *testing.T) {
	t.Parallel()
	tutor := value.NewID()
	first := Session{Day: monday, Begins: 13 * 60, Minutes: 90, Tutor: tutor}
	for name, c := range map[string]struct {
		change func(*Session)
		want   bool
	}{
		"the same time":   {func(*Session) {}, true},
		"right after":     {func(s *Session) { s.Begins += 90 }, false},
		"a minute early":  {func(s *Session) { s.Begins += 89 }, true},
		"right before":    {func(s *Session) { s.Begins -= 90 }, false},
		"another day":     {func(s *Session) { s.Day = monday.AddDays(1) }, false},
		"another tutor":   {func(s *Session) { s.Tutor = value.NewID() }, false},
		"a cancelled one": {func(s *Session) { s.Cancelled = true }, false},
	} {
		other := first
		c.change(&other)
		if first.Clashes(other) != c.want || other.Clashes(first) != c.want {
			t.Errorf("%s: want %t", name, c.want)
		}
	}
	begins := time.Date(2027, time.February, 1, 6, 0, 0, 0, time.UTC) // 13:00 WIB
	if first.Begun(begins.Add(-time.Second)) || !first.Begun(begins) {
		t.Error("a session begins at its time in WIB")
	}
}

func TestMaterialsKeepTheirIDs(t *testing.T) {
	t.Parallel()
	p, err := Programme{Name: " Bahasa  Inggris ", Materials: []Material{{Name: "Menyimak"}}}.Clean(nil)
	if err != nil || p.Name != "Bahasa Inggris" || p.Materials[0].ID == (value.ID{}) {
		t.Fatalf("%+v: %v", p, err)
	}
	before := p.Materials
	p.Materials = []Material{{ID: before[0].ID, Name: "Listening"}, {Name: "Berbicara"}}
	if p, err = p.Clean(before); err != nil || p.Materials[0].ID != before[0].ID {
		t.Fatalf("%+v: %v", p, err)
	}
	for name, materials := range map[string][]Material{
		"a stranger's ID": {{ID: value.NewID(), Name: "X"}},
		"the same twice":  {{ID: before[0].ID, Name: "X"}, {ID: before[0].ID, Name: "Y"}},
		"the same name":   {{Name: "X"}, {Name: " x"}},
		"none":            {},
	} {
		var field *FieldError
		if _, err := (Programme{Name: "P", Materials: materials}).Clean(before); !errors.As(err, &field) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
