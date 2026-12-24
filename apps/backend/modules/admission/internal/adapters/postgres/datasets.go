package postgres

import (
	"context"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets(contacts people.Admissions) []export.Dataset {
	return []export.Dataset{
		{
			Name: "gelombang-penerimaan", Title: "Gelombang penerimaan", Tables: []string{"admission.intake"},
			SQL: `SELECT id AS "ID gelombang", name AS "Nama", school_year_name AS "Tahun ajaran", grade_level_name AS "Tingkat", opens_on AS "Dibuka", ends_on AS "Ditutup", seats AS "Daya tampung", ranking AS "Urutan seleksi", documents AS "Berkas yang diminta", status AS "Status"
FROM admission.intake WHERE unit_id = tenancy.current_unit() ORDER BY opens_on, id`,
		},
		{
			Name: "pendaftar", Title: "Pendaftar", Tables: []string{"admission.application"},
			Open: openPhone(contacts),
			SQL: `SELECT id AS "ID pendaftar", intake_id AS "ID gelombang", number AS "Nomor", status AS "Status", child_name AS "Nama anak", gender AS "Jenis kelamin", birth_place AS "Tempat lahir", birth_date AS "Tanggal lahir", nisn AS "NISN",
 previous_school AS "Sekolah asal", guardian_name AS "Nama wali", relationship AS "Hubungan", int2send(phone_key_version) || phone_ciphertext AS "No. HP wali", documents_seen AS "Berkas yang diperiksa", score AS "Nilai seleksi",
 reserve_place AS "Urutan cadangan", offer_until AS "Batas daftar ulang", student_id AS "ID siswa", made_at AS "Didaftarkan pada", erased_at AS "Data pribadi dihapus pada"
FROM admission.application WHERE unit_id = tenancy.current_unit() ORDER BY intake_id, number, id`,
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
