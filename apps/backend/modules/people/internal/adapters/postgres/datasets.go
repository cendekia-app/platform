package postgres

import (
	"context"
	"encoding/binary"
	"errors"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
// A NIK leaves with its last four digits only. Phone numbers and emails leave readable, because they are the
// school's own records and the next system needs them.
func Datasets(v *Vault) []export.Dataset {
	return []export.Dataset{
		{Name: "cip-kartu", Title: "Cip kartu", Tables: []string{"people.card_chip"}, SQL: `SELECT card_id AS "ID kartu",linked_at AS "Didaftarkan pada" FROM people.card_chip WHERE unit_id=tenancy.current_unit() ORDER BY linked_at,id`},
		{
			Name: "siswa", Title: "Siswa", Tables: []string{"people.student"},
			SQL: `SELECT id AS "ID siswa", full_name AS "Nama lengkap", gender AS "Jenis kelamin", birth_place AS "Tempat lahir", birth_date AS "Tanggal lahir", nis AS "NIS", nisn AS "NISN",
 '************' || nik_last_four AS "NIK (4 angka terakhir)", address AS "Alamat", admission_kind AS "Cara masuk", origin_school_name AS "Sekolah asal", origin_npsn AS "NPSN sekolah asal", status AS "Status", status_since AS "Status sejak"
FROM people.student WHERE unit_id = tenancy.current_unit() ORDER BY name_key, id`,
		},
		{
			Name: "biodata-siswa", Title: "Biodata siswa", Tables: []string{"people.student_biodata"},
			Open: v.openBiodataRow,
			SQL: `SELECT student_id AS "ID siswa", part AS "Bagian", int2send(key_version) || ciphertext AS "Isi", saved_at AS "Disimpan pada", unit_id AS "ID sekolah"
FROM people.student_biodata WHERE unit_id = tenancy.current_unit() ORDER BY student_id, part`,
		},
		{
			Name: "isi-kolom-tambahan", Title: "Isi kolom tambahan", Tables: []string{"people.custom_answers"},
			Open: v.openCustomRow,
			SQL: `SELECT entity AS "Untuk", record_id AS "ID siswa, wali, atau pegawai", int2send(key_version) || ciphertext AS "Isi", saved_at AS "Disimpan pada", unit_id AS "ID sekolah"
FROM people.custom_answers WHERE unit_id = tenancy.current_unit() ORDER BY entity, record_id`,
		},
		{
			Name: "riwayat-status-siswa", Title: "Riwayat status siswa", Tables: []string{"people.student_status_entry"},
			SQL: `SELECT id AS "ID", student_id AS "ID siswa", event AS "Kejadian", from_status AS "Status lama", to_status AS "Status baru", effective_on AS "Berlaku pada", withdrawal_reason AS "Alasan keluar",
 destination_school_name AS "Sekolah tujuan", destination_npsn AS "NPSN sekolah tujuan", note AS "Catatan", reverses_entry_id AS "Membatalkan ID", created_at AS "Dicatat pada"
FROM people.student_status_entry WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "wali", Title: "Wali", Tables: []string{"people.guardian"},
			Open: v.openGuardian,
			SQL: `SELECT g.id AS "ID wali", g.full_name AS "Nama lengkap", '************' || g.nik_last_four AS "NIK (4 angka terakhir)",
 '\x0001'::bytea || g.phone_ciphertext AS "No. HP", '\x0001'::bytea || g.email_ciphertext AS "Email"
FROM people.guardian g WHERE EXISTS (SELECT 1 FROM people.guardian_link l WHERE l.guardian_id = g.id AND l.unit_id = tenancy.current_unit()) ORDER BY g.name_key, g.id`,
		},
		{
			Name: "hubungan-wali", Title: "Hubungan wali dan siswa", Tables: []string{"people.guardian_link"},
			SQL: `SELECT id AS "ID hubungan", student_id AS "ID siswa", guardian_id AS "ID wali", relationship AS "Hubungan", is_primary AS "Wali utama", started_at AS "Mulai", ended_at AS "Berakhir", end_reason AS "Alasan berakhir"
FROM people.guardian_link WHERE unit_id = tenancy.current_unit() ORDER BY student_id, started_at, id`,
		},
		{
			Name: "dasar-kewenangan-wali", Title: "Dasar kewenangan wali", Tables: []string{"people.guardian_authority", "people.guardian_evidence"},
			SQL: `SELECT a.id AS "ID", a.link_id AS "ID hubungan", a.revision AS "Revisi", a.basis AS "Dasar", e.document AS "Dokumen yang diperiksa", e.seen_on AS "Diperiksa pada", a.valid_from AS "Berlaku mulai", a.valid_until AS "Berlaku sampai", a.revokes_id AS "Mencabut ID", a.checked_at AS "Dicatat pada"
FROM people.guardian_authority a LEFT JOIN people.guardian_evidence e ON (e.unit_id, e.id) = (a.unit_id, a.evidence_ref)
WHERE a.unit_id = tenancy.current_unit() ORDER BY a.link_id, a.revision`,
		},
		{
			Name: "pegawai", Title: "Pegawai", Tables: []string{"people.staff"},
			Open: v.openStaff,
			SQL: `SELECT s.id AS "ID pegawai", s.full_name AS "Nama lengkap", s.gender AS "Jenis kelamin", s.nip AS "NIP", s.nuptk AS "NUPTK", '************' || s.nik_last_four AS "NIK (4 angka terakhir)", s.email AS "Email",
 int2send(s.phone_key_version) || s.phone_ciphertext AS "No. HP", s.unit_id AS "ID sekolah pencatat"
FROM people.staff s WHERE EXISTS (SELECT 1 FROM people.staff_assignment a WHERE a.staff_id = s.id AND a.unit_id = tenancy.current_unit()) ORDER BY s.name_key, s.id`,
		},
		{
			Name: "penugasan-pegawai", Title: "Penugasan pegawai", Tables: []string{"people.staff_assignment"},
			SQL: `SELECT id AS "ID", staff_id AS "ID pegawai", position AS "Jabatan", starts_on AS "Mulai", ends_on AS "Selesai"
FROM people.staff_assignment WHERE unit_id = tenancy.current_unit() ORDER BY staff_id, starts_on, id`,
		},
		{
			Name: "kartu-identitas", Title: "Kartu identitas", Tables: []string{"people.card"},
			SQL: `SELECT id AS "ID kartu", holder_kind AS "Jenis pemegang", holder_id AS "ID pemegang", status AS "Status", issued_at AS "Diterbitkan pada", blocked_at AS "Diblokir pada", blocked_reason AS "Alasan diblokir", replaces_id AS "Mengganti ID kartu"
FROM people.card WHERE unit_id = tenancy.current_unit() ORDER BY issued_at, id`,
		},
		{
			Name: "pindahan", Title: "Perpindahan antarsekolah", Tables: []string{"people.transfer_offer"},
			SQL: `SELECT id AS "ID", source_student_id AS "ID siswa", destination_unit_id AS "ID sekolah tujuan", status AS "Status", effective_on AS "Berlaku pada", decline_reason AS "Alasan ditolak", created_at AS "Dibuat pada", decided_at AS "Diputuskan pada"
FROM people.transfer_offer WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
	}
}

func (v *Vault) openGuardian(_ context.Context, row []any) error {
	id, err := rowID(row[0])
	if err != nil {
		return err
	}
	if row[3], err = v.openCell(row[3], "guardian.phone:"+id.String()); err != nil {
		return err
	}
	if row[4], err = v.openCell(row[4], "guardian.email:"+id.String()); err != nil {
		return err
	}
	row[3] = localPhone(row[3])
	return nil
}

func (v *Vault) openStaff(_ context.Context, row []any) error {
	id, err := rowID(row[0])
	if err != nil {
		return err
	}
	registrar, err := rowID(row[8])
	if err != nil {
		return err
	}
	if row[7], err = v.openCell(row[7], staffPhonePurpose(registrar, id)); err != nil {
		return err
	}
	row[7] = localPhone(row[7])
	return nil
}

func rowID(v any) (value.ID, error) {
	raw, ok := v.([16]byte)
	if !ok {
		return value.ID{}, errors.New("people: the row has no ID")
	}
	return value.ID(raw), nil
}

// openCell opens a sealed cell whose first two bytes are its key version. An empty cell stays empty.
func (v *Vault) openCell(cell any, purpose string) (any, error) {
	raw, ok := cell.([]byte)
	if !ok || len(raw) < 2 {
		return nil, nil
	}
	return v.open(int16(binary.BigEndian.Uint16(raw)), raw[2:], purpose) //nolint:gosec // the database stores it as a smallint
}

func localPhone(v any) any {
	if s, ok := v.(string); ok && strings.HasPrefix(s, "+62") {
		return "0" + s[3:]
	}
	return v
}
