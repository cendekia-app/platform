package postgres

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
)

// Datasets are the module's tables in the school's own copy (spec 0050).
func Datasets() []export.Dataset {
	return []export.Dataset{
		{
			Name: "pengumuman", Title: "Pengumuman", Tables: []string{"communication.announcement"},
			SQL: `SELECT id AS "ID", title AS "Judul", body AS "Isi", audience AS "Tujuan", class_name AS "Kelas", status AS "Status", created_at AS "Dibuat pada", published_at AS "Diterbitkan pada", withdrawn_at AS "Ditarik pada", withdrawn_note AS "Alasan ditarik"
FROM communication.announcement WHERE unit_id = tenancy.current_unit() ORDER BY created_at, id`,
		},
		{
			Name: "situs_halaman", Title: "Halaman situs sekolah", Tables: []string{"communication.site", "communication.site_page"},
			SQL: `SELECT s.address AS "Alamat situs", s.tagline AS "Kalimat di bawah nama", s.open AS "Situs dibuka", p.slug AS "Halaman", p.title AS "Judul draf", p.body AS "Isi draf", p.live_title AS "Judul tampil", p.live_body AS "Isi tampil", p.live_at AS "Ditampilkan pada"
FROM communication.site s LEFT JOIN communication.site_page p USING (unit_id) WHERE s.unit_id = tenancy.current_unit() ORDER BY p.place, p.slug`,
		},
		{
			Name: "situs_berita", Title: "Berita di situs sekolah", Tables: []string{"communication.site_news"},
			SQL: `SELECT announcement_id AS "ID pengumuman", added_at AS "Ditampilkan pada" FROM communication.site_news WHERE unit_id = tenancy.current_unit() ORDER BY added_at, announcement_id`,
		},
		{
			Name: "situs_foto", Title: "Foto situs sekolah", Tables: []string{"communication.site_photo"},
			SQL: `SELECT id AS "ID", caption AS "Keterangan", live AS "Tampil", added_at AS "Ditambahkan pada" FROM communication.site_photo WHERE unit_id = tenancy.current_unit() ORDER BY added_at, id`,
		},
		{
			Name: "situs_murid", Title: "Murid di situs sekolah", Tables: []string{"communication.site_child"},
			SQL: `SELECT item AS "Halaman, berita, atau foto", student_id AS "ID murid" FROM communication.site_child WHERE unit_id = tenancy.current_unit() ORDER BY item, student_id`,
		},
	}
}
