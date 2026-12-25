package domain

import (
	"errors"
	"regexp"
	"slices"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrBiodataOff means the unit has not opened the long biodata yet.
var ErrBiodataOff = errors.New("people: biodata is off for this unit")

// BiodataKind is how an answer is written and checked.
type BiodataKind string

const (
	BiodataLine   BiodataKind = "line"   // one line of text
	BiodataText   BiodataKind = "text"   // text of several lines
	BiodataNumber BiodataKind = "number" // a whole number from Min to Max
	BiodataDate   BiodataKind = "date"
	BiodataPick   BiodataKind = "choice" // the key of one of Choices
	BiodataDigits BiodataKind = "digits" // Min to Max digits, such as a NIK
	BiodataPhone  BiodataKind = "phone"
)

// BiodataChoice is one answer to pick. The key never changes meaning (0059/BR-001).
type BiodataChoice struct{ Key, Label, LabelEN string }

// BiodataField is one question about a pupil. Min and Max bound a number, or the length of a text or of digits.
type BiodataField struct {
	Key            string
	Kind           BiodataKind
	Label, LabelEN string
	Choices        []BiodataChoice
	Min, Max       int
}

// BiodataPart is a group of fields saved and sealed together. A sensitive part has permissions of its own.
type BiodataPart struct {
	Key, Label, LabelEN string
	Sensitive           bool
	Fields              []BiodataField
}

func line(key, id, en string) BiodataField {
	return BiodataField{Key: key, Kind: BiodataLine, Label: id, LabelEN: en, Max: 120}
}

func note(key, id, en string) BiodataField {
	return BiodataField{Key: key, Kind: BiodataText, Label: id, LabelEN: en, Max: 1000}
}

func number(key, id, en string, low, high int) BiodataField {
	return BiodataField{Key: key, Kind: BiodataNumber, Label: id, LabelEN: en, Min: low, Max: high}
}

func digits(key, id, en string, low, high int) BiodataField {
	return BiodataField{Key: key, Kind: BiodataDigits, Label: id, LabelEN: en, Min: low, Max: high}
}

func pick(key, id, en string, choices ...BiodataChoice) BiodataField {
	return BiodataField{Key: key, Kind: BiodataPick, Label: id, LabelEN: en, Choices: choices}
}

func dated(key, id, en string) BiodataField {
	return BiodataField{Key: key, Kind: BiodataDate, Label: id, LabelEN: en}
}

func yesNo(key, id, en string) BiodataField {
	return pick(key, id, en, BiodataChoice{"yes", "Ya", "Yes"}, BiodataChoice{"no", "Tidak", "No"})
}

// parent is what a school asks about a father, a mother or a guardian.
func parent() []BiodataField {
	return []BiodataField{
		line("name", "Nama lengkap", "Full name"),
		pick("living", "Keadaan", "Status", BiodataChoice{"living", "Masih hidup", "Living"}, BiodataChoice{"deceased", "Sudah meninggal", "Deceased"}, BiodataChoice{"unknown", "Tidak diketahui", "Not known"}),
		number("birth_year", "Tahun lahir", "Year of birth", 1900, 2100),
		pick("education", "Pendidikan terakhir", "Highest education",
			BiodataChoice{"none", "Tidak sekolah", "None"}, BiodataChoice{"primary", "SD atau sederajat", "Primary school"}, BiodataChoice{"lower_secondary", "SMP atau sederajat", "Lower secondary school"},
			BiodataChoice{"upper_secondary", "SMA atau sederajat", "Upper secondary school"}, BiodataChoice{"diploma", "D1 sampai D3", "Diploma"}, BiodataChoice{"bachelor", "D4 atau S1", "Bachelor's degree"},
			BiodataChoice{"master", "S2", "Master's degree"}, BiodataChoice{"doctorate", "S3", "Doctorate"}),
		pick("job", "Pekerjaan", "Occupation",
			BiodataChoice{"none", "Tidak bekerja", "Not working"}, BiodataChoice{"homemaker", "Mengurus rumah tangga", "Homemaker"}, BiodataChoice{"farmer", "Petani atau peternak", "Farmer"},
			BiodataChoice{"fisher", "Nelayan", "Fisher"}, BiodataChoice{"labourer", "Buruh", "Labourer"}, BiodataChoice{"trader", "Pedagang", "Trader"}, BiodataChoice{"entrepreneur", "Wiraswasta", "Self-employed"},
			BiodataChoice{"employee", "Karyawan swasta", "Private sector employee"}, BiodataChoice{"civil_servant", "PNS atau PPPK", "Civil servant"}, BiodataChoice{"armed_forces", "TNI atau Polri", "Armed forces or police"},
			BiodataChoice{"teacher", "Guru atau pengajar", "Teacher or lecturer"}, BiodataChoice{"professional", "Tenaga ahli", "Professional"}, BiodataChoice{"driver", "Sopir atau pengemudi", "Driver"},
			BiodataChoice{"migrant_worker", "Pekerja migran", "Migrant worker"}, BiodataChoice{"retired", "Pensiunan", "Retired"}, BiodataChoice{"other", "Lainnya", "Other"}),
		{Key: "phone", Kind: BiodataPhone, Label: "Nomor HP", LabelEN: "Mobile number"},
		line("address", "Alamat bila berbeda dari anak", "Address if different from the child"),
	}
}

func income(key, id, en string) BiodataField {
	return pick(key, id, en, BiodataChoice{"none", "Tidak berpenghasilan", "No income"}, BiodataChoice{"under_1m", "Kurang dari Rp 1.000.000", "Below Rp 1,000,000"},
		BiodataChoice{"1m_2m", "Rp 1.000.000 sampai Rp 1.999.999", "Rp 1,000,000 to Rp 1,999,999"}, BiodataChoice{"2m_5m", "Rp 2.000.000 sampai Rp 4.999.999", "Rp 2,000,000 to Rp 4,999,999"},
		BiodataChoice{"5m_20m", "Rp 5.000.000 sampai Rp 20.000.000", "Rp 5,000,000 to Rp 20,000,000"}, BiodataChoice{"over_20m", "Lebih dari Rp 20.000.000", "Above Rp 20,000,000"})
}

// biodata is the one catalogue of personal fields (0059/FR-001). Numbers that identify a person sit in a sensitive part, apart from
// what a homeroom teacher needs. Names, birth, NISN and the child's own NIK stay in the student record (0007).
var biodata = []BiodataPart{
	{Key: "child", Label: "Anak", LabelEN: "Child", Fields: []BiodataField{
		line("nickname", "Nama panggilan", "Preferred name"),
		pick("religion", "Agama", "Religion", BiodataChoice{"islam", "Islam", "Islam"}, BiodataChoice{"protestant", "Kristen", "Protestant"}, BiodataChoice{"catholic", "Katolik", "Catholic"},
			BiodataChoice{"hindu", "Hindu", "Hindu"}, BiodataChoice{"buddhist", "Buddha", "Buddhist"}, BiodataChoice{"confucian", "Khonghucu", "Confucian"}, BiodataChoice{"belief", "Kepercayaan kepada Tuhan YME", "Indigenous belief"}, BiodataChoice{"other", "Lainnya", "Other"}),
		pick("citizenship", "Kewarganegaraan", "Citizenship", BiodataChoice{"indonesian", "Indonesia", "Indonesian"}, BiodataChoice{"foreign", "Asing", "Foreign"}, BiodataChoice{"dual", "Ganda terbatas", "Limited dual"}),
		number("birth_order", "Anak ke-", "Birth order", 1, 30),
		number("siblings", "Jumlah saudara kandung", "Number of siblings", 0, 30),
		pick("family_status", "Status dalam keluarga", "Place in the family", BiodataChoice{"biological", "Anak kandung", "Biological child"}, BiodataChoice{"step", "Anak tiri", "Stepchild"},
			BiodataChoice{"adopted", "Anak angkat", "Adopted child"}, BiodataChoice{"foster", "Anak asuh", "Foster child"}),
		pick("orphan", "Yatim atau piatu", "Orphan", BiodataChoice{"no", "Tidak", "No"}, BiodataChoice{"father", "Yatim", "Father deceased"}, BiodataChoice{"mother", "Piatu", "Mother deceased"}, BiodataChoice{"both", "Yatim piatu", "Both deceased"}),
		line("home_language", "Bahasa sehari-hari di rumah", "Language spoken at home"),
		line("hobby", "Hobi", "Hobby"),
		line("ambition", "Cita-cita", "Ambition"),
	}},
	{Key: "address", Label: "Alamat", LabelEN: "Address", Fields: []BiodataField{
		{Key: "street", Kind: BiodataText, Label: "Jalan dan nomor rumah", LabelEN: "Street and number", Max: 300},
		digits("rt", "RT", "RT", 1, 3), digits("rw", "RW", "RW", 1, 3),
		line("village", "Desa atau kelurahan", "Village"),
		line("district", "Kecamatan", "District"),
		line("city", "Kabupaten atau kota", "Regency or city"),
		line("province", "Provinsi", "Province"),
		digits("postal_code", "Kode pos", "Postal code", 5, 5),
		pick("lives_with", "Tinggal bersama", "Lives with", BiodataChoice{"parents", "Orang tua", "Parents"}, BiodataChoice{"guardian", "Wali", "Guardian"}, BiodataChoice{"boarding_house", "Kos", "Boarding house"},
			BiodataChoice{"dormitory", "Asrama", "Dormitory"}, BiodataChoice{"orphanage", "Panti asuhan", "Orphanage"}, BiodataChoice{"other", "Lainnya", "Other"}),
		pick("transport", "Berangkat dengan", "Travels by", BiodataChoice{"walking", "Jalan kaki", "Walking"}, BiodataChoice{"bicycle", "Sepeda", "Bicycle"}, BiodataChoice{"motorcycle", "Sepeda motor", "Motorcycle"},
			BiodataChoice{"car", "Mobil", "Car"}, BiodataChoice{"public_transport", "Angkutan umum", "Public transport"}, BiodataChoice{"school_transport", "Antar-jemput sekolah", "School transport"},
			BiodataChoice{"boat", "Perahu", "Boat"}, BiodataChoice{"other", "Lainnya", "Other"}),
		number("distance_km", "Jarak ke sekolah (km)", "Distance to school (km)", 0, 500),
		number("travel_minutes", "Waktu tempuh (menit)", "Travel time (minutes)", 0, 600),
	}},
	{Key: "father", Label: "Ayah", LabelEN: "Father", Fields: parent()},
	{Key: "mother", Label: "Ibu", LabelEN: "Mother", Fields: parent()},
	{Key: "guardian", Label: "Wali", LabelEN: "Guardian", Fields: append(parent(), line("relation", "Hubungan dengan anak", "Relationship to the child"))},
	{Key: "previous_school", Label: "Sekolah sebelumnya", LabelEN: "Previous school", Fields: []BiodataField{
		line("name", "Nama sekolah", "School"), {Key: "npsn", Kind: BiodataLine, Label: "NPSN", LabelEN: "NPSN", Max: 8}, line("city", "Kabupaten atau kota", "Regency or city"),
		line("grade", "Kelas terakhir", "Last grade"),
		number("graduated_year", "Tahun lulus", "Year of graduation", 1950, 2100), line("diploma_number", "Nomor ijazah", "Diploma number"),
		note("achievements", "Prestasi", "Achievements"),
	}},
	{Key: "identity", Label: "Nomor dokumen", LabelEN: "Document numbers", Sensitive: true, Fields: []BiodataField{
		digits("family_card", "Nomor KK", "Family card number", 16, 16), line("birth_certificate", "Nomor akta kelahiran", "Birth certificate number"),
		digits("father_nik", "NIK ayah", "Father's NIK", 16, 16), digits("mother_nik", "NIK ibu", "Mother's NIK", 16, 16), digits("guardian_nik", "NIK wali", "Guardian's NIK", 16, 16),
	}},
	{Key: "health", Label: "Kesehatan", LabelEN: "Health", Sensitive: true, Fields: []BiodataField{
		number("height_cm", "Tinggi badan (cm)", "Height (cm)", 30, 250), number("weight_kg", "Berat badan (kg)", "Weight (kg)", 2, 300),
		pick("blood_type", "Golongan darah", "Blood type", BiodataChoice{"a", "A", "A"}, BiodataChoice{"b", "B", "B"}, BiodataChoice{"ab", "AB", "AB"}, BiodataChoice{"o", "O", "O"}, BiodataChoice{"unknown", "Belum tahu", "Not known"}),
		note("illness", "Riwayat penyakit", "Medical history"), note("allergy", "Alergi", "Allergies"), note("medicine", "Obat rutin", "Regular medicine"), note("immunisation", "Imunisasi", "Immunisation"),
		note("needs", "Kebutuhan khusus", "Special needs"), note("therapy", "Terapi atau asesmen", "Therapy or assessment"),
		yesNo("colour_vision", "Penglihatan warna normal", "Normal colour vision"),
		line("emergency_name", "Kontak darurat", "Emergency contact"), {Key: "emergency_phone", Kind: BiodataPhone, Label: "Nomor kontak darurat", LabelEN: "Emergency number"},
	}},
	{Key: "support", Label: "Penghasilan dan bantuan", LabelEN: "Income and support", Sensitive: true, Fields: []BiodataField{
		income("father_income", "Penghasilan ayah per bulan", "Father's monthly income"), income("mother_income", "Penghasilan ibu per bulan", "Mother's monthly income"), income("guardian_income", "Penghasilan wali per bulan", "Guardian's monthly income"),
		line("kip_number", "Nomor KIP", "KIP number"), line("kks_number", "Nomor KKS", "KKS number"), yesNo("pkh", "Penerima PKH", "Receives PKH"),
	}},
	{Key: "arrival", Label: "Murid dari luar negeri", LabelEN: "Arriving from abroad", Sensitive: true, Fields: []BiodataField{
		line("nationality", "Kebangsaan", "Nationality"), line("passport", "Nomor paspor", "Passport number"), dated("passport_until", "Paspor berlaku sampai", "Passport valid until"),
		pick("permit", "Izin tinggal", "Stay permit", BiodataChoice{"kitas", "KITAS", "KITAS"}, BiodataChoice{"kitap", "KITAP", "KITAP"}, BiodataChoice{"other", "Lainnya", "Other"}, BiodataChoice{"pending", "Sedang diurus", "In process"}),
		line("permit_number", "Nomor izin tinggal", "Permit number"), dated("permit_until", "Izin berlaku sampai", "Permit valid until"),
		pick("english", "Kemampuan bahasa Inggris", "Level of English", BiodataChoice{"none", "Belum bisa", "None"}, BiodataChoice{"basic", "Dasar", "Basic"}, BiodataChoice{"good", "Lancar", "Fluent"}, BiodataChoice{"native", "Bahasa ibu", "First language"}),
	}},
}

// BiodataParts lists the catalogue in the order of a form. The caller only reads it.
func BiodataParts() []BiodataPart { return biodata }

// FindBiodataPart returns a part by its key.
func FindBiodataPart(key string) (BiodataPart, bool) {
	i := slices.IndexFunc(biodata, func(p BiodataPart) bool { return p.Key == key })
	if i < 0 {
		return BiodataPart{}, false
	}
	return biodata[i], true
}

// Clean checks answers against the part and returns them as they are kept, without the empty ones. An error names the field and
// never the answer.
func (p BiodataPart) Clean(answers map[string]string) (map[string]string, error) {
	out := map[string]string{}
	var problems fields
	known := 0
	for _, f := range p.Fields {
		raw, asked := answers[f.Key]
		if !asked {
			continue
		}
		known++
		clean, message := f.clean(raw)
		if message != "" {
			problems.add(&FieldError{Location: "body.answers." + f.Key, Message: message})
		} else if clean != "" {
			out[f.Key] = clean
		}
	}
	if known != len(answers) {
		problems.add(&FieldError{Location: "body.answers", Message: "Ada isian yang tidak dikenal"})
	}
	if err := problems.err(); err != nil {
		return nil, err
	}
	return out, nil
}

var (
	onlyDigits  = regexp.MustCompile(`^[0-9]+$`)
	phoneNumber = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
)

// clean returns the answer as it is kept, or what is wrong with it.
func (f BiodataField) clean(raw string) (answer, message string) {
	s, ok := CleanText(raw, f.Kind == BiodataText)
	if !ok {
		return "", "Hapus karakter yang tidak bisa dibaca"
	}
	if s == "" {
		return "", ""
	}
	switch f.Kind {
	case BiodataNumber:
		n, err := strconv.Atoi(s)
		if err != nil || n < f.Min || n > f.Max {
			return "", "Isi angka " + strconv.Itoa(f.Min) + " sampai " + strconv.Itoa(f.Max)
		}
		return strconv.Itoa(n), ""
	case BiodataDate:
		d, err := value.ParseDate(s)
		if err != nil {
			return "", "Isi tanggal yang benar"
		}
		return d.String(), ""
	case BiodataPick:
		if !slices.ContainsFunc(f.Choices, func(c BiodataChoice) bool { return c.Key == s }) {
			return "", "Pilih salah satu jawaban"
		}
	case BiodataDigits:
		s = stripSeparators(s)
		if !onlyDigits.MatchString(s) || len(s) < f.Min || len(s) > f.Max {
			if f.Min == f.Max {
				return "", "Isi " + strconv.Itoa(f.Min) + " angka"
			}
			return "", "Isi " + strconv.Itoa(f.Min) + " sampai " + strconv.Itoa(f.Max) + " angka"
		}
	case BiodataPhone:
		if s = stripSeparators(s); !phoneNumber.MatchString(s) {
			return "", "Isi nomor HP yang benar, misalnya +6281234567890"
		}
	case BiodataLine, BiodataText:
		if len([]rune(s)) > f.Max {
			return "", "Paling banyak " + strconv.Itoa(f.Max) + " huruf"
		}
	}
	return s, ""
}
