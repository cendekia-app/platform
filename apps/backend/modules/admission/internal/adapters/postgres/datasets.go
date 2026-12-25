package postgres

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets(contacts people.Admissions) []export.Dataset {
	return append(applicantDatasets(contacts), waveDatasets()...)
}

func applicantDatasets(contacts people.Admissions) []export.Dataset {
	return []export.Dataset{
		{
			Name: "isian-pendaftaran", Title: "Isian formulir pendaftaran", Tables: []string{"admission.answer"},
			Open: openAnswerRow(contacts),
			SQL: `SELECT coalesce(w.submission_id, w.application_id) AS "ID formulir atau pendaftar", w.part AS "Bagian", int2send(w.key_version) || w.ciphertext AS "Isian", jsonb_build_object('name', i.name, 'form', i.form)::text AS "Gelombang", w.agreed_at AS "Disetujui wali pada", w.saved_at AS "Disimpan pada"
FROM admission.answer w LEFT JOIN admission.submission s ON (s.unit_id, s.id) = (w.unit_id, w.submission_id)
LEFT JOIN admission.application a ON (a.unit_id, a.id) = (w.unit_id, w.application_id)
JOIN admission.intake i ON (i.unit_id, i.id) = (w.unit_id, coalesce(s.intake_id, a.intake_id))
WHERE w.unit_id = tenancy.current_unit() ORDER BY 1, w.part`,
		},
		{
			Name: "gelombang-penerimaan", Title: "Gelombang penerimaan", Tables: []string{"admission.intake"},
			Open: openFormRow,
			SQL: `SELECT id AS "ID gelombang", name AS "Nama", school_year_name AS "Tahun ajaran", grade_level_name AS "Tingkat", opens_on AS "Dibuka", ends_on AS "Ditutup", seats AS "Daya tampung", ranking AS "Urutan seleksi", array_to_string(ARRAY(SELECT CASE WHEN w > 0 THEN k || ' (bobot ' || w || ')' ELSE k END FROM unnest(steps, step_weights) AS u(k, w)), ', ') AS "Tahap seleksi", audience AS "Untuk", track AS "Jalur", documents AS "Berkas saat mendaftar", later_documents AS "Berkas saat daftar ulang", form::text AS "Susunan formulir", language AS "Bahasa formulir", information AS "Keterangan untuk keluarga", status AS "Status"
FROM admission.intake WHERE unit_id = tenancy.current_unit() ORDER BY opens_on, id`,
		},
		{
			Name: "pendaftar", Title: "Pendaftar", Tables: []string{"admission.application"},
			Open: openPhone(contacts),
			SQL: `SELECT id AS "ID pendaftar", intake_id AS "ID gelombang", number AS "Nomor", status AS "Status", child_name AS "Nama anak", gender AS "Jenis kelamin", birth_place AS "Tempat lahir", birth_date AS "Tanggal lahir", nisn AS "NISN",
 previous_school AS "Sekolah asal", guardian_name AS "Nama wali", relationship AS "Hubungan", int2send(phone_key_version) || phone_ciphertext AS "No. HP wali", documents_seen AS "Berkas yang diperiksa", score AS "Nilai seleksi", steps_settled AS "Tahap yang selesai",
 reserve_place AS "Urutan cadangan", offer_until AS "Batas ambil kursi", decided_on AS "Diputuskan pada", student_id AS "ID siswa", made_at AS "Didaftarkan pada", applied_at AS "Mendaftar online pada", erased_at AS "Data pribadi dihapus pada"
FROM admission.application WHERE unit_id = tenancy.current_unit() ORDER BY intake_id, number, id`,
		},
		{
			Name: "formulir-online", Title: "Formulir pendaftaran online", Tables: []string{"admission.submission", "admission.submission_document"},
			Open: openPhone(contacts),
			SQL: `SELECT s.id AS "ID formulir", s.intake_id AS "ID gelombang", s.state AS "Status", s.child_name AS "Nama anak", s.gender AS "Jenis kelamin", s.birth_place AS "Tempat lahir", s.birth_date AS "Tanggal lahir", s.nisn AS "NISN",
 s.previous_school AS "Sekolah asal", s.guardian_name AS "Nama wali", s.relationship AS "Hubungan", s.reason AS "Catatan sekolah", int2send(s.phone_key_version) || s.phone_ciphertext AS "No. HP wali",
 ARRAY(SELECT p.document FROM admission.submission_document p WHERE (p.unit_id, p.submission_id) = (s.unit_id, s.id) ORDER BY 1) AS "Foto dokumen", s.application_id AS "ID pendaftar", s.sent_at AS "Dikirim pada", s.from_unit_name AS "Dikirim sekolah seyayasan", s.erased_at AS "Data pribadi dihapus pada"
FROM admission.submission s WHERE s.unit_id = tenancy.current_unit() ORDER BY s.intake_id, s.sent_at, s.id`,
		},
		{
			Name: "jadwal-seleksi", Title: "Jadwal seleksi pendaftar", Tables: []string{"admission.session", "admission.session_seat"},
			SQL: `SELECT x.id AS "ID jadwal", x.intake_id AS "ID gelombang", x.step AS "Tahap", x.day AS "Tanggal", x.starts_at AS "Mulai", x.ends_at AS "Selesai", x.place AS "Tempat", x.room AS "Daya tampung", x.family_picks AS "Dipilih keluarga", x.examiner_staff AS "ID penguji",
 ARRAY(SELECT t.application_id FROM admission.session_seat t WHERE (t.unit_id, t.session_id) = (x.unit_id, x.id) ORDER BY 1) AS "ID pendaftar"
FROM admission.session x WHERE x.unit_id = tenancy.current_unit() ORDER BY x.day, x.starts_at, x.id`,
		},
		{
			Name: "hasil-tahap-seleksi", Title: "Hasil tahap seleksi", Tables: []string{"admission.step_result"},
			Open: openNoteRow(contacts),
			SQL: `SELECT id AS "ID hasil", application_id AS "ID pendaftar", step AS "Tahap", int2send(note_key_version) || note_ciphertext AS "Catatan", outcome AS "Pelaksanaan", mark AS "Nilai", verdict AS "Hasil", recorded_staff AS "ID pegawai", recorded_at AS "Dicatat pada", voided_at AS "Dibatalkan pada"
FROM admission.step_result WHERE unit_id = tenancy.current_unit() ORDER BY recorded_at, id`,
		},
		{
			Name: "persetujuan-daftar-ulang", Title: "Pernyataan yang disetujui wali", Tables: []string{"admission.agreement"},
			SQL: `SELECT g.application_id AS "ID pendaftar", g.statement AS "Nomor pernyataan", i.form->'statements'->(g.statement-1)->>'title' AS "Judul", i.form->'statements'->(g.statement-1)->>'text' AS "Isi pernyataan", g.agreed_by AS "Disetujui oleh", g.agreed_at AS "Disetujui pada", g.recorded_staff AS "ID pegawai yang mencatat"
FROM admission.agreement g JOIN admission.application a ON (a.unit_id, a.id) = (g.unit_id, g.application_id) JOIN admission.intake i ON (i.unit_id, i.id) = (a.unit_id, a.intake_id)
WHERE g.unit_id = tenancy.current_unit() ORDER BY 1, 2`,
		},
	}
}

// waveDatasets are the tables without a sealed column.
func waveDatasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "halaman-pendaftaran", Title: "Halaman pendaftaran online", Tables: []string{"admission.portal"},
			SQL: `SELECT address AS "Alamat", unit_name AS "Nama sekolah", published AS "Dibuka" FROM admission.portal WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "pendaftaran-lanjutan", Title: "Murid yang didaftarkan ke sekolah seyayasan", Tables: []string{"admission.onward"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", school_id AS "ID sekolah tujuan", intake_id AS "ID gelombang", submission_id AS "ID formulir", attempt AS "Pendaftaran ke", guardian_id AS "ID wali yang mengirim", sent_by AS "Akun yang mengirim", sent_at AS "Dikirim pada"
FROM admission.onward WHERE unit_id = tenancy.current_unit() ORDER BY sent_at, id`,
		},
		{
			Name: "halaman-pendaftaran-yayasan", Title: "Halaman pendaftaran yayasan", Tables: []string{"admission.central_page"},
			SQL: `SELECT address AS "Alamat", name AS "Nama", published AS "Dibuka" FROM admission.central_page WHERE unit_id = tenancy.current_unit()`,
		},
		{
			Name: "formulir-bersama", Title: "Formulir yang dibagikan yayasan", Tables: []string{"admission.shared_form"},
			SQL: `SELECT school_id AS "ID sekolah", intake_id AS "ID gelombang", shared_staff AS "ID pegawai", shared_at AS "Dibagikan pada" FROM admission.shared_form WHERE unit_id = tenancy.current_unit() ORDER BY shared_at, intake_id`,
		},
		{
			Name: "pindah-kursi", Title: "Kursi yang pindah jalur", Tables: []string{"admission.seat_move"},
			SQL: `SELECT id AS "ID", from_intake_id AS "Dari ID gelombang", to_intake_id AS "Ke ID gelombang", seats AS "Kursi", reason AS "Alasan", moved_staff AS "ID pegawai", moved_at AS "Dipindahkan pada"
FROM admission.seat_move WHERE unit_id = tenancy.current_unit() ORDER BY moved_at, id`,
		},
		{
			Name: "riwayat-pendaftar", Title: "Riwayat pendaftar", Tables: []string{"admission.application_event"},
			SQL: `SELECT id AS "ID", application_id AS "ID pendaftar", from_status AS "Status lama", to_status AS "Status baru", reason AS "Alasan", at AS "Dicatat pada"
FROM admission.application_event WHERE unit_id = tenancy.current_unit() ORDER BY at, id`,
		},
		{
			Name: "hasil-seleksi", Title: "Hasil seleksi", Tables: []string{"admission.selection", "admission.selection_row"},
			SQL: `SELECT s.id AS "ID keputusan", s.intake_id AS "ID gelombang", s.status AS "Status keputusan", s.decided_at AS "Diputuskan pada", s.tie_reason AS "Alasan nilai sama", r.place AS "Urutan", r.application_id AS "ID pendaftar", r.result AS "Hasil"
FROM admission.selection s JOIN admission.selection_row r ON (r.unit_id, r.selection_id) = (s.unit_id, s.id)
WHERE s.unit_id = tenancy.current_unit() ORDER BY s.proposed_at, s.id, r.place`,
		},
	}
}

const phoneCell = 12

func openPhone(contacts people.Admissions) func(context.Context, []any) error {
	return func(ctx context.Context, row []any) error {
		raw, ok := row[phoneCell].([]byte)
		if !ok || len(raw) < 2 {
			row[phoneCell] = nil
			return nil
		}
		id, ok := row[0].([16]byte)
		if !ok || contacts == nil {
			return errors.New("admission: the phone number cannot be read")
		}
		phone, err := contacts.OpenText(ctx, phonePurpose, value.ID(id), raw[2:], int16(binary.BigEndian.Uint16(raw))) //nolint:gosec // the database stores it as a smallint
		if err != nil {
			return failed("open phone", err)
		}
		if strings.HasPrefix(phone, "+62") {
			phone = "0" + phone[3:]
		}
		row[phoneCell] = phone
		return nil
	}
}

const formCell = 13

// openFormRow writes the form of a wave out as the questions that families read.
func openFormRow(_ context.Context, row []any) error {
	text, _ := row[formCell].(string)
	var f d.Form
	if err := json.Unmarshal([]byte(text), &f); err != nil {
		return fmt.Errorf("read the form of a wave: %w", err)
	}
	lines := []string{}
	for _, s := range f.Sections(d.Catalogue(people.BiodataParts())) {
		for _, q := range s.Fields {
			when := "saat mendaftar"
			if s.Later[q.Key] {
				when = "saat daftar ulang"
			}
			if s.Required[q.Key] {
				when += ", wajib"
			}
			lines = append(lines, s.Label+": "+q.Label+" ("+when+")")
		}
	}
	for _, name := range f.OwnPapers {
		lines = append(lines, "Berkas: "+name)
	}
	for _, s := range f.Statements {
		lines = append(lines, "Pernyataan: "+s.Title+". "+s.Text)
	}
	row[formCell] = strings.Join(lines, "\n")
	return nil
}

// openAnswerRow turns a sealed part into lines the school can read, and the wave into its name.
func openAnswerRow(contacts people.Admissions) func(context.Context, []any) error {
	return func(ctx context.Context, row []any) error {
		id, known := row[0].([16]byte)
		key, _ := row[1].(string)
		raw, _ := row[2].([]byte)
		text, _ := row[3].(string)
		var wave struct {
			Name string `json:"name"`
			Form d.Form `json:"form"`
		}
		if !known || contacts == nil || len(raw) < 2 || json.Unmarshal([]byte(text), &wave) != nil {
			return errors.New("admission: the answers cannot be read")
		}
		values, err := openAnswers(ctx, Store{People: contacts}, value.ID(id), key, raw[2:], int16(binary.BigEndian.Uint16(raw))) //nolint:gosec // the database stores it as a smallint
		if err != nil {
			return err
		}
		sections := wave.Form.Sections(d.Catalogue(people.BiodataParts()))
		at := slices.IndexFunc(sections, func(s d.Section) bool { return s.Key == key })
		if at < 0 {
			return errors.New("admission: answers to a part the wave does not ask")
		}
		row[1], row[2], row[3] = sections[at].Label, strings.Join(sections[at].Lines(values), "\n"), wave.Name
		return nil
	}
}

const noteCell = 3

func openNoteRow(contacts people.Admissions) func(context.Context, []any) error {
	return func(ctx context.Context, row []any) error {
		raw, _ := row[noteCell].([]byte)
		if len(raw) < 2 {
			row[noteCell] = nil
			return nil
		}
		id, ok := row[0].([16]byte)
		if !ok || contacts == nil {
			return errors.New("admission: a note cannot be read")
		}
		note, err := openNote(ctx, contacts, value.ID(id), raw[2:], int16(binary.BigEndian.Uint16(raw))) //nolint:gosec // the database stores it as a smallint
		row[noteCell] = note
		return err
	}
}
