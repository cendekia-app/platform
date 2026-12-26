package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	a "github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func issue(col, code, message string) a.RowIssue {
	return a.RowIssue{Column: col, Code: code, Message: message, Severity: "error"}
}

func warning(col, code, message string) a.RowIssue {
	return a.RowIssue{Column: col, Code: code, Message: message, Severity: "warning"}
}

func reject(n int32, problems ...a.RowIssue) a.RowOutcome {
	return a.RowOutcome{Row: n, Action: "rejected", Issues: problems}
}

func invalid(n int32, err error) a.RowOutcome {
	var fields *domain.ValidationError
	if !errors.As(err, &fields) {
		return reject(n, issue("", "rule-violation", "Periksa kembali data pada baris ini."))
	}
	labels := map[string]string{"guardianName": "Nama Wali", "guardianPhone": "No. HP Wali", "guardianEmail": "Email Wali", "fullName": "Nama Lengkap", "gender": "Jenis Kelamin", "birthDate": "Tanggal Lahir", "nis": "NIS", "nisn": "NISN", "nik": "NIK", "nip": "NIP", "nuptk": "NUPTK", "email": "Email", "phone": "No. HP", "address": "Alamat", "birthPlace": "Tempat Lahir", "assignment.position": "Jabatan", "assignment.startsOn": "Mulai Bertugas", "admission.originNpsn": "NPSN Asal Sekolah"}
	out := reject(n)
	for _, f := range fields.Fields {
		out.Issues = append(out.Issues, issue(labels[strings.TrimPrefix(f.Location, "body.")], "invalid-format", f.Message))
	}
	return out
}

func optionalImport(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func duplicates(keys [][]string) map[int]bool {
	seen := map[string]int{}
	dup := map[int]bool{}
	for i, row := range keys {
		for col, v := range row {
			if v == "" {
				continue
			}
			key := fmt.Sprintf("%d/%s", col, strings.ToLower(strings.TrimSpace(v)))
			if prev, ok := seen[key]; ok {
				dup[prev] = true
				dup[i] = true
			}
			seen[key] = i
		}
	}
	return dup
}

func duplicate(n int32) a.RowOutcome {
	return reject(n, issue("", "duplicate-in-file", "Data yang sama muncul lebih dari sekali di file ini."))
}

func changeNames(changes []domain.Change) []string {
	names := make([]string, len(changes))
	for i, c := range changes {
		names[i] = c.Field
	}
	return names
}

func (s *StudentStore) ImportStudents(ctx context.Context, tx pgx.Tx, rows []a.StudentRow, now time.Time) ([]a.RowOutcome, error) {
	scope, e := peopleImportScope(ctx, tx)
	if e != nil {
		return nil, e
	}
	w := &writer{store: s, tx: tx, q: New(tx), unit: scope.Unit, subject: scope.Subject}
	if e := w.q.LockStudents(ctx, "people.student:"+scope.Unit.String()); e != nil {
		return nil, fmt.Errorf("lock import: %w", e)
	}
	active, err := w.importActive(ctx, scope.Foundation)
	if err != nil {
		return nil, err
	}
	keys := make([][]string, len(rows))
	names := map[string]int{}
	for i, r := range rows {
		keys[i] = []string{r.NIS, r.NISN}
		names[domain.NameKey(r.FullName)+"/"+r.BirthDate.String()]++
	}
	dup := duplicates(keys)
	out := make([]a.RowOutcome, len(rows))
	today := value.DayOf(now)
	var adding int32
	for i, r := range rows {
		if dup[i] {
			out[i] = duplicate(r.Row)
			continue
		}
		o, e := w.studentImport(ctx, r, now, names[domain.NameKey(r.FullName)+"/"+r.BirthDate.String()] > 1)
		if e != nil {
			return nil, e
		}
		if o.Action == "created" {
			adding++
		}
		out[i] = o
	}
	if adding > 0 {
		if e := s.Quota.CheckStudentQuota(ctx, active, adding, today); e != nil {
			if !errors.Is(e, entitlement.ErrQuotaExceeded) {
				return nil, e
			}
			for i := range out {
				if out[i].Action == "created" {
					out[i] = reject(out[i].Row, issue("", "student-quota-exceeded", "Jumlah siswa melebihi kuota yayasan."))
				}
			}
		}
	}
	return out, nil
}

func (w *writer) studentImport(ctx context.Context, r a.StudentRow, now time.Time, same bool) (a.RowOutcome, error) {
	today := value.DayOf(now)
	input := domain.StudentInput{FullName: r.FullName, Gender: r.Gender, BirthDate: r.BirthDate, BirthPlace: r.BirthPlace, NIS: r.NIS, NISN: r.NISN, NIK: r.NIK, Address: r.Address}
	input.Admission.Kind = "new"
	if r.OriginSchoolName != "" {
		input.Admission.Kind = "transfer_in"
		input.Admission.OriginSchoolName = r.OriginSchoolName
		input.Admission.OriginNPSN = r.OriginSchoolNPSN
	}
	student, first, e := domain.NewStudent(input, today)
	if e != nil {
		return invalid(r.Row, e), nil
	}
	var id value.ID
	// A submitted national identifier is a pending candidate, never a match key.
	e = w.tx.QueryRow(ctx, `SELECT id FROM student WHERE nis=$1 AND $1<>''`, student.NIS).Scan(&id)
	if student.NISN != "" {
		var collision bool
		if err := w.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM student WHERE nisn=$1 AND id<>$2)", student.NISN, id).Scan(&collision); err != nil {
			return a.RowOutcome{}, fmt.Errorf("check student identifier: %w", err)
		}
		if collision {
			return reject(r.Row, issue("NISN", "rule-violation", "NISN sudah terdaftar. Periksa data siswa.")), nil
		}
	}
	if e == nil {
		return w.updateImport(ctx, id, r, today)
	}
	if !errors.Is(e, pgx.ErrNoRows) {
		return a.RowOutcome{}, fmt.Errorf("find student: %w", e)
	}
	matches, e := w.DuplicateCandidates(ctx, student.NameKey, r.BirthDate)
	if e != nil {
		return a.RowOutcome{}, e
	}
	student.ID = value.NewID()
	if r.ProposedID != (value.ID{}) {
		student.ID = r.ProposedID
	}
	student.CreatedAt = now
	student.NISN = ""
	student.NIK = ""
	student.Admission.OriginNPSN = ""
	if _, e = w.Insert(ctx, student, nil, first); e != nil {
		return a.RowOutcome{}, e
	}
	o := a.RowOutcome{Row: r.Row, Action: "created", RecordID: &student.ID}
	if same || len(matches) > 0 {
		o.Issues = append(o.Issues, warning("Nama Lengkap", "possible-duplicate", "Mungkin siswa ini sudah terdaftar dengan nama dan tanggal lahir yang sama."))
	}
	_, e = w.reviewImport(ctx, student.ID, r, today)
	return o, e
}

// reviewImport keeps each new national identifier for review and names the ones it kept. A repeat of the last number adds nothing.
func (w *writer) reviewImport(ctx context.Context, id value.ID, r a.StudentRow, today value.Date) ([]string, error) {
	var ids a.Identifiers
	var kept []string
	for _, item := range []struct {
		namespace, field, raw string
		into                  **string
	}{{"nisn", "nisn", r.NISN, &ids.NISN}, {"nik", "nik", r.NIK, &ids.NIK}, {"origin_npsn", "originNpsn", r.OriginSchoolNPSN, &ids.Origin}} {
		if item.raw == "" {
			continue
		}
		last, e := w.store.lastCandidate(ctx, w.tx, "student", id, item.namespace)
		if e != nil {
			return nil, e
		}
		if last != item.raw {
			*item.into = &item.raw
			kept = append(kept, item.field)
		}
	}
	if len(kept) == 0 {
		return nil, nil
	}
	by, e := value.ParseID(w.subject)
	if e != nil {
		return nil, errors.New("missing import actor")
	}
	_, e = w.Review(ctx, id, a.Intake{By: by}, ids, today)
	return kept, e
}

func (w *writer) updateImport(ctx context.Context, id value.ID, r a.StudentRow, today value.Date) (a.RowOutcome, error) {
	s, e := w.Get(ctx, id)
	if e != nil {
		return a.RowOutcome{}, e
	}
	if errors.Is(s.Writable(), domain.ErrStudentReadOnly) {
		return reject(r.Row, issue("", "student-read-only", "Siswa ini tidak aktif dan tidak bisa diubah.")), nil
	}
	previous := s.Version
	changes, e := s.Edit(domain.StudentPatch{FullName: &r.FullName, Gender: &r.Gender, BirthDate: &r.BirthDate, BirthPlace: optionalImport(r.BirthPlace), Address: optionalImport(r.Address)}, previous, today)
	if e != nil {
		return invalid(r.Row, e), nil
	}
	o := a.RowOutcome{Row: r.Row, Action: "unchanged", RecordID: &id, ChangedFields: changeNames(changes)}
	if len(changes) > 0 {
		o.Action = "updated"
		if e = w.Update(ctx, s, previous, a.NIKChange{}); e != nil {
			return o, e
		}
	}
	if r.NISN == s.NISN {
		r.NISN = ""
	}
	kept, e := w.reviewImport(ctx, id, r, today)
	if len(kept) > 0 {
		o.Action = "updated"
		o.ChangedFields = append(o.ChangedFields, kept...)
	}
	return o, e
}

func (s *StudentStore) ImportStaff(ctx context.Context, tx pgx.Tx, rows []a.StaffRow, _ time.Time) ([]a.RowOutcome, error) {
	scope, e := peopleImportScope(ctx, tx)
	if e != nil {
		return nil, e
	}
	w := staffWriter{store: NewStaffStore(s), tx: tx, unit: scope.Unit}
	keys := make([][]string, len(rows))
	for i, r := range rows {
		keys[i] = []string{r.NIK, r.NIP, r.NUPTK, r.Email}
	}
	dup := duplicates(keys)
	out := make([]a.RowOutcome, len(rows))
	for i, r := range rows {
		if dup[i] {
			out[i] = duplicate(r.Row)
			continue
		}
		o, e := w.staffImport(ctx, r)
		if e != nil {
			return nil, e
		}
		if e = s.pendingNIK(ctx, tx, scope.Subject, "staff", &o, r.NIK); e != nil {
			return nil, e
		}
		out[i] = o
	}
	return out, nil
}

func (w *staffWriter) staffImport(ctx context.Context, r a.StaffRow) (a.RowOutcome, error) {
	staff, _, e := domain.NewStaff(domain.StaffInput{FullName: r.FullName, Gender: r.Gender, NIK: r.NIK, NIP: r.NIP, NUPTK: r.NUPTK, Email: r.Email, Phone: r.Phone, Position: r.Position, StartsOn: r.StartsOn})
	if e != nil {
		return invalid(r.Row, e), nil
	}
	found, e := w.Match(ctx, nil, staff.NIP, staff.NUPTK, staff.Email)
	if e != nil {
		return a.RowOutcome{}, e
	}
	if len(found) > 1 {
		return reject(r.Row, issue("Email", "rule-violation", "Data pegawai cocok dengan beberapa orang.")), nil
	}
	if len(found) == 0 {
		return w.localStaff(ctx, r, staff)
	}
	return w.updateImportStaff(ctx, r, staff, found[0])
}

// A name alone cannot establish identity. A second local occurrence needs
// an operator to supply a stable contact or staff identifier.
func (w *staffWriter) localStaff(ctx context.Context, r a.StaffRow, staff domain.Staff) (a.RowOutcome, error) {
	if staff.NIP != "" || staff.NUPTK != "" || staff.Email != "" {
		return w.insertImportStaff(ctx, r, staff)
	}
	var digest []byte
	if staff.Phone != "" {
		var err error
		digest, err = w.store.Vault.Digest("staff.phone:" + staff.Phone)
		if err != nil {
			return a.RowOutcome{}, err
		}
	}
	rows, err := w.tx.Query(ctx, `SELECT DISTINCT s.id FROM people.staff s JOIN people.staff_assignment a ON a.staff_id=s.id
 WHERE a.unit_id=tenancy.current_unit() AND s.name_key=$1 AND ($2::bytea IS NULL OR s.phone_digest=$2) LIMIT 2`, staff.NameKey, digest)
	if err != nil {
		return a.RowOutcome{}, fmt.Errorf("find local staff: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return a.RowOutcome{}, fmt.Errorf("read local staff: %w", err)
	}
	if len(ids) == 0 {
		return w.insertImportStaff(ctx, r, staff)
	}
	if len(ids) > 1 || digest == nil {
		return reject(r.Row, issue("Email", "rule-violation", "Periksa data pegawai dan lengkapi email, NIP, atau NUPTK.")), nil
	}
	return w.updateImportStaff(ctx, r, staff, a.StaffMatchRow{ID: ids[0], Assigned: true})
}

func (w *staffWriter) insertImportStaff(ctx context.Context, r a.StaffRow, staff domain.Staff) (a.RowOutcome, error) {
	if r.ProposedID != (value.ID{}) {
		staff.ID = r.ProposedID
	}
	if e := w.Insert(ctx, staff, ""); e != nil {
		return a.RowOutcome{}, e
	}
	return a.RowOutcome{Row: r.Row, Action: "created", RecordID: &staff.ID}, nil
}

func (w *staffWriter) updateImportStaff(ctx context.Context, r a.StaffRow, staff domain.Staff, match a.StaffMatchRow) (a.RowOutcome, error) {
	id := match.ID
	o := a.RowOutcome{Row: r.Row, Action: "unchanged", RecordID: &id}
	if !match.Assigned {
		o.Action = "updated"
		o.ChangedFields = []string{"position"}
		return o, w.AddAssignment(ctx, id, staff.Assignments[0])
	}
	old, e := w.Get(ctx, id)
	if e != nil {
		return o, e
	}
	version := old.Version
	edit, e := old.Edit(domain.StaffPatch{FullName: &r.FullName, Gender: &r.Gender, NIP: optionalImport(r.NIP), NUPTK: optionalImport(r.NUPTK), Phone: optionalImport(r.Phone), Email: optionalImport(r.Email)}, version)
	if e != nil {
		return invalid(r.Row, e), nil
	}
	if len(edit.Changes) > 0 {
		o.Action = "updated"
		o.ChangedFields = changeNames(edit.Changes)
		if e = w.Update(ctx, old, version, a.StaffNIKChange{}); e != nil {
			return o, e
		}
	}
	for _, assignment := range old.Assignments {
		if assignment.Position == r.Position && assignment.Active(r.StartsOn) {
			return o, nil
		}
	}
	o.Action = "updated"
	o.ChangedFields = append(o.ChangedFields, "position")
	assignment, err := old.AddAssignment(r.Position, r.StartsOn)
	if err != nil {
		return invalid(r.Row, err), nil
	}
	return o, w.AddAssignment(ctx, id, assignment)
}

func (s *StudentStore) ImportGuardians(ctx context.Context, tx pgx.Tx, rows []a.GuardianRow, now time.Time) ([]a.RowOutcome, error) {
	scope, e := peopleImportScope(ctx, tx)
	if e != nil {
		return nil, e
	}
	counts := map[value.ID]int{}
	for i, r := range rows {
		if r.StudentID == (value.ID{}) {
			// Only a verified NISN stands in student.nisn. A pending one never finds a child.
			e := tx.QueryRow(ctx, `SELECT id FROM student WHERE status='active' AND unit_id=tenancy.current_unit()
 AND (nis=nullif($1,'') OR $1='' AND nisn=nullif($2,''))`, r.StudentNIS, r.StudentNISN).Scan(&rows[i].StudentID)
			if e != nil && !errors.Is(e, pgx.ErrNoRows) {
				return nil, fmt.Errorf("resolve guardian student: %w", e)
			}
		}
		if r.IsPrimary {
			counts[rows[i].StudentID]++
		}
	}
	out := make([]a.RowOutcome, len(rows))
	for i, r := range rows {
		switch {
		case r.StudentID == (value.ID{}):
			out[i] = reject(r.Row, issue("NIS Siswa", "reference-not-found", "Data rujukan tidak ditemukan di file ini atau di Cendekia."))
		case r.IsPrimary && counts[r.StudentID] > 1:
			out[i] = reject(r.Row, issue("Wali Utama", "multiple-primary", "Siswa ini punya lebih dari satu wali utama."))
		default:
			o, e := s.guardianImport(ctx, tx, scope.Unit, r, now)
			if e != nil {
				return nil, e
			}
			if e = s.pendingNIK(ctx, tx, scope.Subject, "guardian", &o, r.NIK); e != nil {
				return nil, e
			}
			out[i] = o
		}
	}
	return out, nil
}

func (s *StudentStore) guardianImport(ctx context.Context, tx pgx.Tx, unit value.ID, r a.GuardianRow, now time.Time) (a.RowOutcome, error) {
	name, err := domain.ImportContact(r.FullName, r.Phone, r.Email)
	if err != nil {
		return invalid(r.Row, err), nil
	}
	r.FullName = name
	switch r.Relationship {
	case "father", "mother", "guardian", "other":
	default:
		return reject(r.Row, issue("Hubungan", "invalid-format", "Pilih hubungan wali dengan siswa.")), nil
	}
	in := a.GuardianEdit{ID: value.NewID(), Name: &r.FullName, NIK: optionalImport(r.NIK), Phone: optionalImport(r.Phone), Email: optionalImport(r.Email), Acknowledge: true, First: a.LinkEdit{Student: r.StudentID, Relationship: r.Relationship, Primary: &r.IsPrimary}}
	if r.ProposedID != (value.ID{}) {
		in.ID = r.ProposedID
	}
	_, e := guardianTail(in.NIK)
	if e != nil {
		return invalid(r.Row, e), nil
	}
	in.NIK = nil
	phone, e := s.sealGuardian("phone", in.ID, in.Phone)
	if e != nil {
		return a.RowOutcome{}, e
	}
	email, e := s.sealGuardian("email", in.ID, in.Email)
	if e != nil {
		return a.RowOutcome{}, e
	}
	return s.saveGuardianImport(ctx, tx, unit, r, now, in, phone, email)
}

func (s *StudentStore) saveGuardianImport(ctx context.Context, tx pgx.Tx, unit value.ID, r a.GuardianRow, now time.Time, in a.GuardianEdit, phone, email sealed) (a.RowOutcome, error) {
	o := a.RowOutcome{Row: r.Row, Action: "created", RecordID: &in.ID}
	rows, err := tx.Query(ctx, `SELECT DISTINCT g.id FROM people.guardian g JOIN people.guardian_link l ON l.guardian_id=g.id
 WHERE l.unit_id=tenancy.current_unit() AND l.ended_at IS NULL AND g.name_key=$1
 AND (($2::bytea IS NULL AND l.student_id=$3) OR g.phone_digest=$2) LIMIT 2`, domain.NameKey(r.FullName), phone.digest, r.StudentID)
	if err != nil {
		return o, fmt.Errorf("find linked guardian: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return o, fmt.Errorf("read linked guardian: %w", err)
	}
	if len(ids) > 1 {
		return reject(r.Row, issue("Nama Wali", "rule-violation", "Periksa nama dan nomor HP wali.")), nil
	}
	if len(ids) == 1 {
		return s.matchGuardianImport(ctx, tx, unit, ids[0], in.First, r, now)
	}
	if r.Phone == "" {
		o.Issues = []a.RowIssue{warning("No. HP Wali", "guardian-unmatched", "Wali belum ditemukan. Periksa data sebelum menambahkan wali baru.")}
	}
	return o, saveGuardian(ctx, tx, unit, in, now, sealed{}, phone, email, "")
}
func (s *StudentStore) matchGuardianImport(ctx context.Context, tx pgx.Tx, unit, id value.ID, link a.LinkEdit, row a.GuardianRow, now time.Time) (a.RowOutcome, error) {
	o, e := linkExisting(ctx, tx, unit, id, link, row, now)
	if e != nil || row.Email == "" {
		return o, e
	}
	g, e := s.guardian(ctx, tx, id, now)
	if e != nil || g.Email == row.Email {
		return o, e
	}
	email, e := s.sealGuardian("email", id, &row.Email)
	if e != nil {
		return o, e
	}
	o.Action = "updated"
	o.ChangedFields = append(o.ChangedFields, "email")
	return o, saveGuardian(ctx, tx, unit, a.GuardianEdit{ID: id, Version: g.Version, Email: &row.Email}, now, sealed{}, sealed{}, email, "")
}

func linkExisting(ctx context.Context, tx pgx.Tx, unit, id value.ID, link a.LinkEdit, row a.GuardianRow, now time.Time) (a.RowOutcome, error) {
	var rel string
	var primary bool
	e := tx.QueryRow(ctx, `SELECT id,version,relationship,is_primary FROM people.guardian_link WHERE guardian_id=$1 AND student_id=$2 AND ended_at IS NULL`, id, link.Student).Scan(&link.ID, &link.Version, &rel, &primary)
	o := a.RowOutcome{Row: row.Row, RecordID: &id, Action: "unchanged"}
	if e == nil && !row.HasPrimary && !row.IsPrimary {
		link.Primary = &primary
	}
	if e == nil && rel == link.Relationship && primary == *link.Primary {
		return o, nil
	}
	if e != nil && !errors.Is(e, pgx.ErrNoRows) {
		return o, fmt.Errorf("find guardian link: %w", e)
	}
	link.Guardian = id
	o.Action = "updated"
	if rel != link.Relationship {
		o.ChangedFields = append(o.ChangedFields, "relationship")
	}
	if primary != *link.Primary {
		o.ChangedFields = append(o.ChangedFields, "isPrimary")
	}
	_, e = editLink(ctx, tx, unit, link, now, true)
	return o, e
}

func peopleImportScope(ctx context.Context, tx pgx.Tx) (tenancy.Scope, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) {
		return scope, tenancy.ErrForbidden
	}
	if _, e := tx.Exec(ctx, "SET LOCAL search_path = people"); e != nil {
		return scope, fmt.Errorf("select people schema: %w", e)
	}
	return scope, nil
}

func (s *StudentStore) ImportTeacher(ctx context.Context, tx pgx.Tx, key string, on value.Date) (value.ID, error) {
	var id value.ID
	e := tx.QueryRow(ctx, `SELECT DISTINCT s.id FROM people.staff s JOIN people.staff_assignment a ON a.staff_id=s.id
 WHERE a.unit_id=tenancy.current_unit() AND a.starts_on<=$2 AND (a.ends_on IS NULL OR a.ends_on>=$2)
 AND (lower(s.email)=lower($1) OR s.nip=$1 OR s.nuptk=$1)`, key, on).Scan(&id)
	if errors.Is(e, pgx.ErrNoRows) {
		return value.ID{}, nil
	}
	if e != nil {
		return id, fmt.Errorf("resolve teacher: %w", e)
	}
	return id, nil
}

// Read the count before trial inserts under the same foundation lock as Admit.
func (w *writer) importActive(ctx context.Context, foundation value.ID) (int32, error) {
	if w.store.Quota == nil || foundation == (value.ID{}) {
		return 0, a.ErrUnavailable
	}
	if err := w.q.LockStudents(ctx, "people.quota:"+foundation.String()); err != nil {
		return 0, fmt.Errorf("lock student quota: %w", err)
	}
	n, err := w.q.ActiveTotal(ctx, foundation)
	if err != nil {
		return 0, fmt.Errorf("count active students: %w", err)
	}
	return n, nil
}

// A spreadsheet cannot verify a NIK. Never query the foundation digest or
// publish a last-four value. Keep the same encrypted review evidence for
// a new identifier and one already registered elsewhere.
func (s *StudentStore) pendingNIK(ctx context.Context, tx pgx.Tx, subject, kind string, o *a.RowOutcome, raw string) error {
	if raw == "" || o.RecordID == nil || o.Action == "rejected" {
		return nil
	}
	raw = strings.TrimSpace(raw)
	last, err := s.lastCandidate(ctx, tx, kind, *o.RecordID, "nik")
	if err != nil || last == raw {
		return err
	}
	by, err := value.ParseID(subject)
	if err != nil {
		return errors.New("missing import actor")
	}
	id := value.NewID()
	ciphertext, err := s.Vault.encrypt([]byte(strings.TrimSpace(raw)), []byte(id.String()))
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO people.identifier_candidate(id,entity_kind,entity_id,namespace,version,ciphertext,key_version,recorded_by)
 SELECT $1,$2,$3,'nik',coalesce(max(version),0)+1,$4,1,$5 FROM people.identifier_candidate
 WHERE unit_id=tenancy.current_unit() AND entity_kind=$2 AND entity_id=$3 AND namespace='nik'`, id, kind, *o.RecordID, ciphertext, by)
	if err != nil {
		return fmt.Errorf("store pending identifier: %w", err)
	}
	if o.Action == "unchanged" {
		o.Action = "updated"
	}
	o.ChangedFields = append(o.ChangedFields, "nik")
	return nil
}

// lastCandidate returns the number this person last submitted to the current school, or "" when there is none to read.
// The ciphertext is authenticated against its own record ID.
func (s *StudentStore) lastCandidate(ctx context.Context, tx pgx.Tx, kind string, person value.ID, namespace string) (string, error) {
	var id value.ID
	var ciphertext []byte
	var version *int16
	err := tx.QueryRow(ctx, `SELECT id,ciphertext,key_version FROM people.identifier_candidate
 WHERE unit_id=tenancy.current_unit() AND entity_kind=$1 AND entity_id=$2 AND namespace=$3
 ORDER BY version DESC LIMIT 1`, kind, person, namespace).Scan(&id, &ciphertext, &version)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read last identifier candidate: %w", err)
	}
	if ciphertext == nil || version == nil {
		return "", nil
	}
	return s.Vault.open(*version, ciphertext, id.String())
}
