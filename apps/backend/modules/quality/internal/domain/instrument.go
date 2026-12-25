package domain

import "strings"

// Family groups the levels of a unit by the rules that apply to them.
type Family string

const (
	Early       Family = "early"
	School      Family = "school"
	Vocational  Family = "vocational"
	Special     Family = "special"
	Equivalency Family = "equivalency"
)

// FamilyOf reads the level of a unit. A level the decree does not name takes the items of a school.
func FamilyOf(level string) Family {
	switch level {
	case "tk", "ra":
		return Early
	case "smk":
		return Vocational
	case "pkbm":
		return Equivalency
	}
	if strings.HasPrefix(level, "slb") {
		return Special
	}
	return School
}

// Item is one item of the accreditation instrument.
type Item struct {
	Number    int32
	Component string
	Text      string
}

// InstrumentSource is where the items come from: annexes I to VII, one per kind of school.
const InstrumentSource = "Kepmendikbudristek 246/O/2024"

const (
	teaching    = "Kinerja pendidik"
	leadership  = "Kepemimpinan kepala satuan pendidikan"
	environment = "Iklim lingkungan belajar"
	outcomes    = "Kompetensi lulusan"
)

// The items of a school (annexes II to IV). The other annexes change some of them.
var schoolItems = [...]string{
	"Pendidik menyediakan dukungan sosial emosional bagi peserta didik dalam proses pembelajaran.",
	"Pendidik mengelola kelas untuk menciptakan suasana belajar yang aman, nyaman, dan mendukung tercapainya tujuan pembelajaran.",
	"Pendidik mengelola proses pembelajaran secara efektif dan bermakna.",
	"Pendidik memfasilitasi pembelajaran yang efektif dalam membangun keimanan, ketakwaan, komitmen kebangsaan, kemampuan bernalar dan memecahkan masalah, serta karakter dan kompetensi lainnya yang relevan bagi peserta didik.",
	"Kepala satuan pendidikan menerapkan budaya refleksi untuk perbaikan pembelajaran yang berpusat pada peserta didik, serta evaluasi kinerja untuk rencana pengembangan profesional bagi pendidik dan tenaga kependidikan.",
	"Kepala satuan pendidikan menghadirkan layanan belajar yang partisipatif dan kolaboratif untuk tercapainya visi dan misi.",
	"Kepala satuan pendidikan memastikan pengelolaan anggaran dilakukan sesuai perencanaan berdasarkan refleksi yang berbasis data secara transparan dan akuntabel.",
	"Kepala satuan pendidikan memimpin pengelolaan sarana dan prasarana sesuai dengan kebutuhan pembelajaran yang berpusat pada peserta didik.",
	"Kepala satuan pendidikan mengembangkan kurikulum di tingkat satuan pendidikan yang selaras dengan kurikulum nasional.",
	"Satuan pendidikan memastikan terbangunnya iklim kebinekaan bagi peserta didik, pendidik, dan tenaga kependidikan.",
	"Satuan pendidikan menyediakan lingkungan belajar yang inklusif untuk memenuhi kebutuhan belajar peserta didik yang beragam.",
	"Satuan pendidikan mewujudkan iklim lingkungan belajar yang aman secara psikis bagi peserta didik, pendidik, dan tenaga kependidikan.",
	"Satuan pendidikan memastikan keselamatan peserta didik, pendidik, dan tenaga kependidikan.",
	"Satuan pendidikan menjamin lingkungan yang sehat dan memiliki atau melaksanakan program yang membangun kesehatan fisik dan mental pada peserta didik, pendidik, dan tenaga kependidikan.",
}

const positiveAttitude = "Satuan pendidikan membangun sikap positif terhadap keberagaman bagi peserta didik, pendidik, dan tenaga kependidikan."

// Items lists what a kind of school judges itself on, in the order of the decree.
func Items(f Family) []Item {
	texts := append([]string{}, schoolItems[:]...)
	switch f {
	case Early:
		texts[3] = "Pendidik memfasilitasi pembelajaran yang membangun kemampuan fondasional yang meliputi nilai agama dan moral, nilai Pancasila, fisik motorik, kognitif, bahasa dan sosial emosional."
		texts[4] = "Kepala satuan pendidikan menerapkan budaya refleksi untuk perbaikan pembelajaran, serta melakukan evaluasi kinerja untuk menyusun rencana pengembangan profesional bagi pendidik dan tenaga kependidikan."
		texts[7] = "Kepala satuan pendidikan memimpin pengelolaan sarana dan prasarana sesuai dengan kebutuhan pembelajaran dan kebutuhan esensial anak usia dini."
		texts[9] = positiveAttitude
		texts[13] = "Satuan pendidikan mendukung pemenuhan kebutuhan esensial anak usia dini agar anak bertumbuh kembang optimal."
	case Special:
		texts[8] = "Kepala satuan pendidikan memimpin pengembangan kurikulum di tingkat satuan pendidikan yang selaras dengan kurikulum nasional sesuai karakteristik SLB."
		texts[9] = positiveAttitude
		// The annex of special schools has no item on an inclusive environment.
		texts = append(texts[:10], texts[11:]...)
	case Equivalency:
		for i := 4; i < len(texts); i++ {
			texts[i] = strings.NewReplacer("Kepala satuan pendidikan", "Penyelenggara program pendidikan kesetaraan",
				"Satuan pendidikan", "Program pendidikan kesetaraan", "di tingkat satuan pendidikan", "di tingkat program pendidikan kesetaraan").Replace(texts[i])
		}
	case School, Vocational:
	}
	environmentThrough := len(texts)
	switch f {
	case Vocational:
		texts = append(texts, "Satuan pendidikan menghadirkan pembelajaran yang relevan dengan dunia kerja.",
			"Lulusan dan/atau peserta didik memiliki kompetensi sesuai program keahliannya.")
		environmentThrough++
	case Special:
		texts = append(texts, "Lulusan dan/atau peserta didik memiliki kompetensi keterampilan hidup dan keterampilan kebekerjaan/wirausaha.")
	case Equivalency:
		texts = append(texts, "Lulusan dan/atau peserta didik memiliki keterampilan beradaptasi, berkarya, dan berperan dalam masyarakat.")
	case Early, School:
	}
	out := make([]Item, len(texts))
	for i, text := range texts {
		component := outcomes
		switch {
		case i < 4:
			component = teaching
		case i < 9:
			component = leadership
		case i < environmentThrough:
			component = environment
		}
		out[i] = Item{Number: int32(i + 1), Component: component, Text: text}
	}
	return out
}
