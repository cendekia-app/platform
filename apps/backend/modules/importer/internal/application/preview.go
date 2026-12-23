package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type Provenance struct {
	Origin, Namespace, Identifier, Revision string
	Extracted                               value.Date
}

var npsn = regexp.MustCompile("^[A-Z0-9]{8}$")
var nsm = regexp.MustCompile("^[0-9]{12}$")

func (p Provenance) Valid(unit value.ID, today value.Date) bool {
	if p.Extracted.IsZero() || p.Extracted.After(today) || p.Revision != "1" {
		return false
	}
	switch p.Origin {
	case "emis", "dapodik", "school_workbook":
	default:
		return false
	}
	switch p.Namespace {
	case "npsn":
		return npsn.MatchString(p.Identifier)
	case "nsm":
		return nsm.MatchString(p.Identifier)
	case "local_unit":
		return p.Identifier == unit.String()
	}
	return false
}

type People interface {
	ImportStaff(context.Context, []people.StaffRow) ([]people.RowOutcome, error)
	ImportStudents(context.Context, []people.StudentRow) ([]people.RowOutcome, error)
	ImportGuardians(context.Context, []people.GuardianRow) ([]people.RowOutcome, error)
}

type Roster interface {
	ImportClassGroups(context.Context, []roster.ClassGroupRow) ([]people.RowOutcome, error)
	ImportPlacements(context.Context, []roster.PlacementRow) ([]people.RowOutcome, error)
}

type Engine struct {
	Semester value.ID
	People   People
	Roster   Roster
}

type Outcome struct {
	ChangedFields []string
	Row
	Action   string
	RecordID *value.ID
	Issues   []people.RowIssue
}

func (o Outcome) Has(severity string) bool {
	for _, i := range o.Issues {
		if i.Severity == severity {
			return true
		}
	}
	return false
}

func (o Outcome) Display() map[string]string {
	d := map[string]string{}
	for _, k := range []string{"Nama Lengkap", "Nama Rombel", "Nama Wali", "NIS", "NIS Siswa", "NIK", "NIK Wali", "NISN", "NISN Siswa", "NIP", "NUPTK"} {
		if v := o.Cells[k]; v != "" {
			if identifier(k) && !strings.HasPrefix(k, "NIS ") && k != "NIS" {
				v = "••••"
			}
			runes := []rune(strings.Join(strings.Fields(v), " "))
			d[k] = string(runes[:min(150, len(runes))])
		}
	}
	return d
}

type Preview struct {
	Issues         []people.RowIssue
	Rows           []Outcome
	Status, Digest string
	Counts         map[string]map[string]int32
	Warnings       int32
}

func summarize(rows []Outcome) Preview {
	h := sha256.New()
	p := Preview{Issues: []people.RowIssue{}, Rows: rows, Status: "ready", Counts: map[string]map[string]int32{}}
	for _, o := range rows {
		c := p.Counts[o.Sheet]
		if c == nil {
			c = map[string]int32{}
			p.Counts[o.Sheet] = c
		}
		if o.Excluded {
			c["excluded"]++
			continue
		}
		if o.Action == "reject" {
			p.Status = "has_errors"
			c["error"]++
		} else {
			c[o.Action]++
		}
		fmt.Fprintf(h, "%s/%d/%s/%v", o.Sheet, o.Number, o.Action, o.RecordID)
		fields := slices.Clone(o.ChangedFields)
		slices.Sort(fields)
		for _, field := range fields {
			fmt.Fprintf(h, "/field:%q", field)
		}
		for _, i := range o.Issues {
			fmt.Fprintf(h, "/%s", i.Code)
			if i.Code == "student-quota-exceeded" && len(p.Issues) == 0 {
				p.Issues = append(p.Issues, i)
			}

		}
		fmt.Fprintln(h)
		if o.Has("warning") {
			c["warning"]++
			p.Warnings++
		}
	}
	p.Digest = hex.EncodeToString(h.Sum(nil))
	return p
}

type batch struct {
	rows      []Outcome
	groups    []roster.ClassGroupRow
	staff     []people.StaffRow
	students  []people.StudentRow
	guardians []people.GuardianRow
	index     map[string]map[int32]*Outcome
}

func parsed(s string) value.Date { d, _ := value.ParseDate(s); return d }
func prepare(rows []Row, today value.Date) *batch {
	b := &batch{rows: make([]Outcome, len(rows)), index: map[string]map[int32]*Outcome{}}
	order := map[string]int{}
	for i, s := range sheets {
		order[s.kind] = i
		b.index[s.kind] = map[int32]*Outcome{}
	}
	for i, r := range rows {
		b.rows[i] = Outcome{Row: r, Action: "unchanged", Issues: append([]people.RowIssue{}, r.Problems...)}
	}
	sort.Slice(b.rows, func(i, j int) bool {
		a, z := b.rows[i], b.rows[j]
		if a.Sheet == z.Sheet {
			return a.Number < z.Number
		}
		return order[a.Sheet] < order[z.Sheet]
	})
	for i := range b.rows {
		o := &b.rows[i]
		if o.Excluded {
			o.Issues = []people.RowIssue{}
			continue
		}
		if o.Has("error") {
			o.Action = "reject"
			continue
		}
		b.index[o.Sheet][o.Number] = o
		b.add(o.Row, today)
	}
	return b
}

func (b *batch) add(r Row, today value.Date) {
	c, n := r.Cells, r.Number
	switch r.Sheet {
	case "staff":
		start := parsed(c["Mulai Bertugas"])
		if start.IsZero() {
			start = today
		}
		b.staff = append(b.staff, people.StaffRow{ProposedID: r.ProposedID, Row: n, FullName: c["Nama Lengkap"], Gender: c["Jenis Kelamin"], NIK: c["NIK"], NIP: c["NIP"], NUPTK: c["NUPTK"], Email: c["Email"], Phone: c["No. HP"], Position: c["Jabatan"], StartsOn: start})
	case "class_groups":
		var capacity *int32
		if c["Kapasitas"] != "" {
			v, _ := strconv.ParseInt(c["Kapasitas"], 10, 32)
			capacity = new(int32(v))
		}
		b.groups = append(b.groups, roster.ClassGroupRow{ProposedID: r.ProposedID, Row: n, SchoolYearName: c["Tahun Ajaran"], GradeLevel: c["Tingkat"], Name: c["Nama Rombel"], HomeroomIdentifier: c["Wali Kelas"], Capacity: capacity})
	case "students":
		b.students = append(b.students, people.StudentRow{ProposedID: r.ProposedID, Row: n, FullName: c["Nama Lengkap"], Gender: c["Jenis Kelamin"], BirthDate: parsed(c["Tanggal Lahir"]), BirthPlace: c["Tempat Lahir"], NIS: c["NIS"], NISN: c["NISN"], NIK: c["NIK"], Address: c["Alamat"], OriginSchoolName: c["Asal Sekolah"], OriginSchoolNPSN: c["NPSN Asal Sekolah"]})
	case "guardians":
		b.guardians = append(b.guardians, people.GuardianRow{ProposedID: r.ProposedID, Row: n, StudentNIS: c["NIS Siswa"], StudentNISN: c["NISN Siswa"], FullName: c["Nama Wali"], Relationship: c["Hubungan"], HasPrimary: c["Wali Utama"] != "", IsPrimary: c["Wali Utama"] == "true", NIK: c["NIK Wali"], Phone: c["No. HP Wali"], Email: c["Email Wali"]})
	}
}

var errOutcomes = errors.New("inconsistent import outcomes")

func apply[T any](ctx context.Context, rows []T, idx map[int32]*Outcome, fn func(context.Context, []T) ([]people.RowOutcome, error), placement bool) error {
	if len(rows) == 0 {
		return nil
	}
	out, err := fn(ctx, rows)
	if err != nil {
		return err
	}
	if len(out) != len(rows) {
		return errOutcomes
	}
	seen := map[int32]bool{}
	for _, r := range out {
		o := idx[r.Row]
		if o == nil || seen[r.Row] {
			return errOutcomes
		}
		seen[r.Row] = true
		a := map[string]string{"created": "create", "updated": "update", "unchanged": "unchanged", "rejected": "reject"}[r.Action]
		if invalidOutcome(a, placement, r) {
			return errOutcomes
		}
		o.Issues = append(o.Issues, r.Issues...)
		if !placement || o.Action != "create" {
			o.ChangedFields = append(o.ChangedFields, r.ChangedFields...)
		}
		if !placement {
			o.RecordID = r.RecordID
			o.Action = a
		} else if a != "unchanged" && o.Action == "unchanged" {
			o.Action = "update"
		}
		if a == "reject" || o.Has("error") {
			o.Action = "reject"
		}
	}
	return nil
}

// Apply uses the caller's transaction. Validation always rolls it back.
func (e Engine) Apply(ctx context.Context, rows []Row, today value.Date) (Preview, error) {
	b := prepare(rows, today)
	if err := apply(ctx, b.staff, b.index["staff"], e.People.ImportStaff, false); err != nil {
		return Preview{}, err
	}
	b.resolveStaff()
	if err := apply(ctx, b.groups, b.index["class_groups"], e.Roster.ImportClassGroups, false); err != nil {
		return Preview{}, err
	}
	students := b.index["students"]
	if err := apply(ctx, b.students, students, e.People.ImportStudents, false); err != nil {
		return Preview{}, err
	}
	var placements []roster.PlacementRow
	for _, s := range b.students {
		o := students[s.Row]
		if o.Action != "reject" && o.Cells["Rombel"] != "" {
			placements = append(placements, roster.PlacementRow{SemesterID: e.Semester, Row: s.Row, StudentID: *o.RecordID, ClassGroupName: o.Cells["Rombel"], EffectiveFrom: parsed(o.Cells["Tanggal Masuk Rombel"])})
		}
	}
	if err := apply(ctx, placements, students, e.Roster.ImportPlacements, true); err != nil {
		return Preview{}, err
	}
	b.resolveStudents()
	if err := apply(ctx, b.guardians, b.index["guardians"], e.People.ImportGuardians, false); err != nil {
		return Preview{}, err
	}
	return summarize(b.rows), nil
}

func invalidOutcome(a string, placement bool, r people.RowOutcome) bool {
	return a == "" || (!placement && a != "reject" && r.RecordID == nil)
}

func (b *batch) resolveStaff() {
	refs := map[string]value.ID{}
	for _, r := range b.staff {
		o := b.index["staff"][r.Row]
		if o.Action == "reject" || o.RecordID == nil {
			continue
		}
		for _, k := range []string{r.NIP, r.NUPTK, r.Email} {
			if k != "" {
				refs[strings.ToLower(k)] = *o.RecordID
			}
		}
	}
	for i, g := range b.groups {
		b.groups[i].Teacher = refs[strings.ToLower(g.HomeroomIdentifier)]
	}
}
func (b *batch) resolveStudents() {
	nis := map[string]value.ID{}
	nisn := map[string]value.ID{}
	for _, r := range b.students {
		o := b.index["students"][r.Row]
		if o.Action == "reject" || o.RecordID == nil {
			continue
		}
		if r.NIS != "" {
			nis[r.NIS] = *o.RecordID
		}
		if r.NISN != "" {
			nisn[r.NISN] = *o.RecordID
		}
	}
	for i, r := range b.guardians {
		if r.StudentNIS != "" {
			b.guardians[i].StudentID = nis[r.StudentNIS]
		} else {
			b.guardians[i].StudentID = nisn[r.StudentNISN]
		}
	}
}
