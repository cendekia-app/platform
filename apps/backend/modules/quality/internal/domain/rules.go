package domain

import (
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// GrantSource is the regulation that the components, limits and dates below come from. Its annex I describes the components.
const GrantSource = "Permendikdasmen 8 Tahun 2026"

// Programme is why the government gives the money.
type Programme string

const (
	Regular     Programme = "regular"
	Performance Programme = "performance"
	Affirmation Programme = "affirmation"
	Regional    Programme = "regional"
	OtherGrant  Programme = "other"
)

// Programmes are the grants a school can plan, in the order of the list.
var Programmes = []Programme{Regular, Performance, Affirmation, Regional, OtherGrant}

// Component is what grant money may be spent on.
type Component struct{ Code, Name, Example string }

const (
	Library = "library"
	Upkeep  = "upkeep"
	Honor   = "honor"
)

var components = []Component{
	{"admission", "Penerimaan murid baru", "Formulir, pengumuman, dan masa pengenalan sekolah"},
	{Library, "Perpustakaan dan buku", "Buku teks, buku nonteks, dan pojok baca"},
	{"learning", "Pembelajaran dan ekstrakurikuler", "Bahan ajar, alat peraga, lomba, dan pramuka"},
	{"assessment", "Asesmen dan evaluasi", "Ulangan, ujian, dan tes kemampuan akademik"},
	{"administration", "Administrasi sekolah", "Alat tulis kantor, fotokopi, dan pencetakan ijazah"},
	{"profession", "Pengembangan guru dan tendik", "Pelatihan dan kegiatan kelompok kerja guru"},
	{"utilities", "Langganan daya dan jasa", "Listrik, air, telepon, dan internet"},
	{Upkeep, "Pemeliharaan sarana dan prasarana", "Pengecatan, perbaikan meja, toilet, dan komputer"},
	{"multimedia", "Alat multimedia pembelajaran", "Komputer, laptop, printer, dan proyektor"},
	{"health", "Kesehatan, gizi, dan kebersihan", "Alat ukur tumbuh kembang, obat, dan makanan tambahan"},
	{"vocational", "Kompetensi keahlian", "Uji kompetensi, sertifikasi, dan praktik kerja lapangan"},
	{"placement", "Keterserapan lulusan", "Bursa kerja khusus dan penelusuran lulusan"},
	{Honor, "Pembayaran honor", "Honor bulanan guru dan tendik yang memenuhi syarat"},
	{"literacy", "Penguatan literasi dan numerasi", "Pelatihan, bahan ajar, dan lomba literasi"},
	{"digital", "Digitalisasi pembelajaran", "Pelatihan, konten, dan langganan konten"},
	{"governance", "Penguatan tata kelola", "Perencanaan berbasis data dan penjaminan mutu"},
	{"talent_map", "Asesmen dan pemetaan talenta", "Untuk sekolah yang memiliki prestasi"},
	{"talent_growth", "Pengembangan talenta", "Untuk sekolah yang memiliki prestasi"},
	{"ecosystem", "Manajemen dan ekosistem prestasi", "Untuk sekolah yang memiliki prestasi"},
	{"mentoring", "Pembinaan sekolah lain", "Untuk sekolah pengimbas"},
	{"access", "Penguatan akses", "Untuk penerima dana afirmasi"},
	{"quality", "Penguatan mutu", "Untuk penerima dana afirmasi"},
}

var parts = map[Family][]string{
	Early:       {"admission", Library, "learning", "assessment", "administration", "profession", "utilities", Upkeep, "health", Honor},
	School:      {"admission", Library, "learning", "assessment", "administration", "profession", "utilities", Upkeep, "multimedia", Honor},
	Equivalency: {"admission", Library, "learning", "assessment", "administration", "profession", "utilities", Upkeep, "multimedia", Honor},
	Vocational:  {"admission", Library, "learning", "assessment", "administration", "profession", "utilities", Upkeep, "multimedia", "vocational", "placement", Honor},
	Special:     {"admission", Library, "learning", "assessment", "administration", "profession", "utilities", Upkeep, "multimedia", "vocational", "placement", Honor},
}

// Kind is the kind of school a grant belongs to.
type Kind struct {
	Family Family
	// Religious schools get their grant from the religion ministry, whose rules are not here yet.
	Religious bool
}

func KindOf(level string) Kind {
	return Kind{FamilyOf(level), slices.Contains([]string{"ra", "mi", "mts", "ma", "pesantren", "mdt_ula", "mdt_wustha", "mdt_ulya"}, level)}
}

// Components lists what a programme may pay for, in the order of the regulation.
func (k Kind) Components(p Programme) []Component {
	codes := parts[k.Family]
	switch p {
	case Performance:
		codes = []string{"literacy", "digital", "governance", "talent_map", "talent_growth", "ecosystem", "mentoring"}
	case Affirmation:
		codes = []string{"access", "quality"}
	case Regular, Regional, OtherGrant:
	}
	return slices.DeleteFunc(slices.Clone(components), func(c Component) bool { return !slices.Contains(codes, c.Code) })
}

// Title is what a school calls the grant.
func (k Kind) Title(p Programme) string {
	name := "BOS"
	switch {
	case k.Family == Early && k.Religious:
		name = "BOP RA"
	case k.Family == Early:
		name = "BOP PAUD"
	case k.Family == Equivalency:
		name = "BOP Kesetaraan"
	case k.Religious:
		name = "BOS Madrasah"
	}
	switch p {
	case Regular:
		return name + " Reguler"
	case Performance:
		return name + " Kinerja"
	case Affirmation:
		return name + " Afirmasi"
	case Regional:
		return "Bantuan operasional daerah" //nolint:misspell // Indonesian.
	case OtherGrant:
	}
	return "Bantuan lain"
}

// Limit bounds one use of the money by a share of what was granted for the year.
type Limit struct {
	Use     string // books, upkeep or honor
	AtLeast bool
	Percent int64
}

// Bound is the amount of the limit: the least that reaches it, or the most that stays inside it.
func (l Limit) Bound(granted value.Rupiah) value.Rupiah {
	share := granted * value.Rupiah(l.Percent)
	if l.AtLeast {
		return (share + 99) / 100
	}
	return share / 100
}

// Broken tells whether an amount is outside the limit.
func (l Limit) Broken(granted, amount value.Rupiah) bool {
	if l.AtLeast {
		return amount < l.Bound(granted)
	}
	return amount > l.Bound(granted)
}

// Limits are articles 38, 42 and 48. Only the regular grant of the education ministry has them.
func (k Kind) Limits(p Programme, state bool) []Limit {
	if p != Regular || k.Religious {
		return nil
	}
	books, honor := int64(10), int64(40)
	if k.Family == Early {
		books = 5
	}
	if state && k.Family != Early && k.Family != Equivalency {
		honor = 20
	}
	return []Limit{{"books", true, books}, {Upkeep, false, 20}, {Honor, false, honor}}
}

// Stage names one of the two reports a school sends about a year.
type Stage string

const (
	HalfYear Stage = "half"
	FullYear Stage = "year"
)

// Report is one report about a year and what a late one costs (articles 56 to 60).
type Report struct {
	Stage  Stage
	DueOn  value.Date
	SentOn *value.Date
	// Cut is the percentage the next payment of the regular grant loses when the report goes on the day of sending, or today.
	Cut int64
	// Lost means that the next payment is not made at all.
	Lost bool
	// ToSpend is what still has to be spent of the first payment before the second one comes (article 58). Only for HalfYear.
	ToSpend value.Rupiah
}

func yearOf(d value.Date) int32 {
	return int32(d.MidnightUTC().Year()) //nolint:gosec // A date has a year of four digits.
}

func day(year int32, month time.Month, d int) value.Date {
	return value.DateFromUTC(time.Date(int(year), month, d, 0, 0, 0, 0, time.UTC))
}

type step struct {
	through value.Date
	cut     int64
}

func steps(stage Stage, year int32) []step {
	if stage == HalfYear {
		return []step{{day(year, time.July, 31), 0}, {day(year, time.August, 31), 2}, {day(year, time.September, 30), 3}, {day(year, time.October, 25), 4}}
	}
	next := year + 1
	return []step{{day(next, time.January, 31), 0}, {day(next, time.March, 1).AddDays(-1), 2}, {day(next, time.March, 31), 3}, {day(next, time.June, 25), 4}}
}

func report(stage Stage, year int32, sent *value.Date, today value.Date) Report {
	limits := steps(stage, year)
	r := Report{Stage: stage, DueOn: limits[0].through, SentOn: sent}
	at := today
	if sent != nil {
		at = *sent
	}
	found := slices.IndexFunc(limits, func(s step) bool { return !at.After(s.through) })
	if r.Lost = found < 0; !r.Lost {
		r.Cut = limits[found].cut
	}
	return r
}

// HasReports tells whether the dates of the regulation apply to a grant.
func (k Kind) HasReports(p Programme) bool { return !k.Religious && p != Regional && p != OtherGrant }
