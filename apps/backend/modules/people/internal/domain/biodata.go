package domain

import (
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
)

// ErrBiodataOff means the unit has not opened the long biodata yet.
var ErrBiodataOff = errors.New("people: biodata is off for this unit")

// parent is what a school asks about a father, a mother or a guardian.
func parent() []form.Field {
	return []form.Field{
		form.LineField("name", "Nama lengkap", "Full name"),
		form.PickField("living", "Keadaan", "Status", form.Option("living", "Masih hidup", "Living"), form.Option("deceased", "Sudah meninggal", "Deceased"), form.Option("unknown", "Tidak diketahui", "Not known")),
		form.NumberField("birth_year", "Tahun lahir", "Year of birth", 1900, 2100),
		form.PickField("education", "Pendidikan terakhir", "Highest education",
			form.Option("none", "Tidak sekolah", "None"), form.Option("primary", "SD atau sederajat", "Primary school"), form.Option("lower_secondary", "SMP atau sederajat", "Lower secondary school"),
			form.Option("upper_secondary", "SMA atau sederajat", "Upper secondary school"), form.Option("diploma", "D1 sampai D3", "Diploma"), form.Option("bachelor", "D4 atau S1", "Bachelor's degree"),
			form.Option("master", "S2", "Master's degree"), form.Option("doctorate", "S3", "Doctorate")),
		form.PickField("job", "Pekerjaan", "Occupation",
			form.Option("none", "Tidak bekerja", "Not working"), form.Option("homemaker", "Mengurus rumah tangga", "Homemaker"), form.Option("farmer", "Petani atau peternak", "Farmer"),
			form.Option("fisher", "Nelayan", "Fisher"), form.Option("labourer", "Buruh", "Labourer"), form.Option("trader", "Pedagang", "Trader"), form.Option("entrepreneur", "Wiraswasta", "Self-employed"),
			form.Option("employee", "Karyawan swasta", "Private sector employee"), form.Option("civil_servant", "PNS atau PPPK", "Civil servant"), form.Option("armed_forces", "TNI atau Polri", "Armed forces or police"),
			form.Option("teacher", "Guru atau pengajar", "Teacher or lecturer"), form.Option("professional", "Tenaga ahli", "Professional"), form.Option("driver", "Sopir atau pengemudi", "Driver"),
			form.Option("migrant_worker", "Pekerja migran", "Migrant worker"), form.Option("retired", "Pensiunan", "Retired"), form.Option("other", "Lainnya", "Other")),
		{Key: "phone", Kind: form.Phone, Label: "Nomor HP", LabelEN: "Mobile number"},
		form.LineField("address", "Alamat bila berbeda dari anak", "Address if different from the child"),
	}
}

func income(key, id, en string) form.Field {
	return form.PickField(key, id, en, form.Option("none", "Tidak berpenghasilan", "No income"), form.Option("under_1m", "Kurang dari Rp 1.000.000", "Below Rp 1,000,000"),
		form.Option("1m_2m", "Rp 1.000.000 sampai Rp 1.999.999", "Rp 1,000,000 to Rp 1,999,999"), form.Option("2m_5m", "Rp 2.000.000 sampai Rp 4.999.999", "Rp 2,000,000 to Rp 4,999,999"),
		form.Option("5m_20m", "Rp 5.000.000 sampai Rp 20.000.000", "Rp 5,000,000 to Rp 20,000,000"), form.Option("over_20m", "Lebih dari Rp 20.000.000", "Above Rp 20,000,000"))
}

// biodata is the one catalogue of personal fields (0059/FR-001). Numbers that identify a person sit in a sensitive part, apart from
// what a homeroom teacher needs. Names, birth, NISN and the child's own NIK stay in the student record (0007).
var biodata = []form.Part{
	{Key: "child", Label: "Anak", LabelEN: "Child", Fields: []form.Field{
		form.LineField("nickname", "Nama panggilan", "Preferred name"),
		form.PickField("religion", "Agama", "Religion", form.Option("islam", "Islam", "Islam"), form.Option("protestant", "Kristen", "Protestant"), form.Option("catholic", "Katolik", "Catholic"),
			form.Option("hindu", "Hindu", "Hindu"), form.Option("buddhist", "Buddha", "Buddhist"), form.Option("confucian", "Khonghucu", "Confucian"), form.Option("belief", "Kepercayaan kepada Tuhan YME", "Indigenous belief"), form.Option("other", "Lainnya", "Other")),
		form.PickField("citizenship", "Kewarganegaraan", "Citizenship", form.Option("indonesian", "Indonesia", "Indonesian"), form.Option("foreign", "Asing", "Foreign"), form.Option("dual", "Ganda terbatas", "Limited dual")),
		form.NumberField("birth_order", "Anak ke-", "Birth order", 1, 30),
		form.NumberField("siblings", "Jumlah saudara kandung", "Number of siblings", 0, 30),
		form.PickField("family_status", "Status dalam keluarga", "Place in the family", form.Option("biological", "Anak kandung", "Biological child"), form.Option("step", "Anak tiri", "Stepchild"),
			form.Option("adopted", "Anak angkat", "Adopted child"), form.Option("foster", "Anak asuh", "Foster child")),
		form.PickField("orphan", "Yatim atau piatu", "Orphan", form.Option("no", "Tidak", "No"), form.Option("father", "Yatim", "Father deceased"), form.Option("mother", "Piatu", "Mother deceased"), form.Option("both", "Yatim piatu", "Both deceased")),
		form.LineField("home_language", "Bahasa sehari-hari di rumah", "Language spoken at home"),
		form.LineField("hobby", "Hobi", "Hobby"),
		form.LineField("ambition", "Cita-cita", "Ambition"),
	}},
	{Key: "address", Label: "Alamat", LabelEN: "Address", Fields: []form.Field{
		{Key: "street", Kind: form.Text, Label: "Jalan dan nomor rumah", LabelEN: "Street and number", Max: 300},
		form.DigitsField("rt", "RT", "RT", 1, 3), form.DigitsField("rw", "RW", "RW", 1, 3),
		form.LineField("village", "Desa atau kelurahan", "Village"),
		form.LineField("district", "Kecamatan", "District"),
		form.LineField("city", "Kabupaten atau kota", "Regency or city"),
		form.LineField("province", "Provinsi", "Province"),
		form.DigitsField("postal_code", "Kode pos", "Postal code", 5, 5),
		form.PickField("lives_with", "Tinggal bersama", "Lives with", form.Option("parents", "Orang tua", "Parents"), form.Option("guardian", "Wali", "Guardian"), form.Option("boarding_house", "Kos", "Boarding house"),
			form.Option("dormitory", "Asrama", "Dormitory"), form.Option("orphanage", "Panti asuhan", "Orphanage"), form.Option("other", "Lainnya", "Other")),
		form.PickField("transport", "Berangkat dengan", "Travels by", form.Option("walking", "Jalan kaki", "Walking"), form.Option("bicycle", "Sepeda", "Bicycle"), form.Option("motorcycle", "Sepeda motor", "Motorcycle"),
			form.Option("car", "Mobil", "Car"), form.Option("public_transport", "Angkutan umum", "Public transport"), form.Option("school_transport", "Antar-jemput sekolah", "School transport"),
			form.Option("boat", "Perahu", "Boat"), form.Option("other", "Lainnya", "Other")),
		form.NumberField("distance_km", "Jarak ke sekolah (km)", "Distance to school (km)", 0, 500),
		form.NumberField("travel_minutes", "Waktu tempuh (menit)", "Travel time (minutes)", 0, 600),
	}},
	{Key: "father", Label: "Ayah", LabelEN: "Father", Fields: parent()},
	{Key: "mother", Label: "Ibu", LabelEN: "Mother", Fields: parent()},
	{Key: "guardian", Label: "Wali", LabelEN: "Guardian", Fields: append(parent(), form.LineField("relation", "Hubungan dengan anak", "Relationship to the child"))},
	{Key: "previous_school", Label: "Sekolah sebelumnya", LabelEN: "Previous school", Fields: []form.Field{
		form.LineField("name", "Nama sekolah", "School"), {Key: "npsn", Kind: form.Line, Label: "NPSN", LabelEN: "NPSN", Max: 8}, form.LineField("city", "Kabupaten atau kota", "Regency or city"),
		form.LineField("grade", "Kelas terakhir", "Last grade"), form.YesNoField("learning_support", "Mendapat dukungan belajar khusus di sana", "Received learning support there"),
		form.NumberField("graduated_year", "Tahun lulus", "Year of graduation", 1950, 2100), form.LineField("diploma_number", "Nomor ijazah", "Diploma number"),
		form.TextField("achievements", "Prestasi", "Achievements"),
	}},
	{Key: "identity", Label: "Nomor dokumen", LabelEN: "Document numbers", Sensitive: true, Fields: []form.Field{
		form.DigitsField("family_card", "Nomor KK", "Family card number", 16, 16), form.LineField("birth_certificate", "Nomor akta kelahiran", "Birth certificate number"),
		form.DigitsField("father_nik", "NIK ayah", "Father's NIK", 16, 16), form.DigitsField("mother_nik", "NIK ibu", "Mother's NIK", 16, 16), form.DigitsField("guardian_nik", "NIK wali", "Guardian's NIK", 16, 16),
	}},
	{Key: "health", Label: "Kesehatan", LabelEN: "Health", Sensitive: true, Fields: []form.Field{
		form.NumberField("height_cm", "Tinggi badan (cm)", "Height (cm)", 30, 250), form.NumberField("weight_kg", "Berat badan (kg)", "Weight (kg)", 2, 300),
		form.PickField("blood_type", "Golongan darah", "Blood type", form.Option("a", "A", "A"), form.Option("b", "B", "B"), form.Option("ab", "AB", "AB"), form.Option("o", "O", "O"), form.Option("unknown", "Belum tahu", "Not known")),
		form.TextField("illness", "Riwayat penyakit", "Medical history"), form.TextField("allergy", "Alergi", "Allergies"), form.TextField("medicine", "Obat rutin", "Regular medicine"), form.TextField("immunisation", "Imunisasi", "Immunisation"),
		form.TextField("needs", "Kebutuhan khusus", "Special needs"), form.TextField("therapy", "Terapi atau asesmen", "Therapy or assessment"),
		form.YesNoField("colour_vision", "Penglihatan warna normal", "Normal colour vision"),
		form.LineField("emergency_name", "Kontak darurat", "Emergency contact"), {Key: "emergency_phone", Kind: form.Phone, Label: "Nomor kontak darurat", LabelEN: "Emergency number"},
	}},
	{Key: "support", Label: "Penghasilan dan bantuan", LabelEN: "Income and support", Sensitive: true, Fields: []form.Field{
		income("father_income", "Penghasilan ayah per bulan", "Father's monthly income"), income("mother_income", "Penghasilan ibu per bulan", "Mother's monthly income"), income("guardian_income", "Penghasilan wali per bulan", "Guardian's monthly income"),
		form.LineField("kip_number", "Nomor KIP", "KIP number"), form.LineField("kks_number", "Nomor KKS", "KKS number"), form.YesNoField("pkh", "Penerima PKH", "Receives PKH"),
	}},
	{Key: "arrival", Label: "Murid dari luar negeri", LabelEN: "Arriving from abroad", Sensitive: true, Fields: []form.Field{
		form.LineField("nationality", "Kebangsaan", "Nationality"), form.LineField("passport", "Nomor paspor", "Passport number"), form.DateField("passport_until", "Paspor berlaku sampai", "Passport valid until"),
		form.PickField("permit", "Izin tinggal", "Stay permit", form.Option("kitas", "KITAS", "KITAS"), form.Option("kitap", "KITAP", "KITAP"), form.Option("other", "Lainnya", "Other"), form.Option("pending", "Sedang diurus", "In process")),
		form.LineField("permit_number", "Nomor izin tinggal", "Permit number"), form.DateField("permit_until", "Izin berlaku sampai", "Permit valid until"),
		form.PickField("english", "Kemampuan bahasa Inggris", "Level of English", form.Option("none", "Belum bisa", "None"), form.Option("basic", "Dasar", "Basic"), form.Option("good", "Lancar", "Fluent"), form.Option("native", "Bahasa ibu", "First language")),
	}},
}

// BiodataParts lists the catalogue in the order of a form. The caller only reads it.
func BiodataParts() []form.Part { return biodata }

// FindBiodataPart returns a part by its key.
func FindBiodataPart(key string) (form.Part, bool) {
	i := slices.IndexFunc(biodata, func(p form.Part) bool { return p.Key == key })
	if i < 0 {
		return form.Part{}, false
	}
	return biodata[i], true
}

// CleanBiodata checks answers against the part and returns them as they are kept. An error names the field and never the answer.
func CleanBiodata(p form.Part, answers map[string]string) (map[string]string, error) {
	return clean(p, answers, "body.answers")
}

// CleanCustom does the same for the fields a unit added to its records (0010/FR-013).
func CleanCustom(p form.Part, answers map[string]string) (map[string]string, error) {
	return clean(p, answers, "body.customFields")
}

func clean(p form.Part, answers map[string]string, at string) (map[string]string, error) {
	out, wrong := p.Clean(answers)
	var problems fields
	for _, w := range wrong {
		location := at
		if w.Field != "" {
			location += "." + w.Field
		}
		problems.add(&FieldError{Location: location, Message: w.Message})
	}
	return out, problems.err()
}
