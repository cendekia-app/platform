package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrMissingNode means a foundation, institution or unit does not exist.
	ErrMissingNode = errors.New("org: structure record not found")
	// ErrNumberTaken means another unit holds the NPSN or NSM (BR-003).
	ErrNumberTaken = errors.New("org: school number taken")
	// ErrAcrossFoundation means a move would change a unit's foundation (BR-002).
	ErrAcrossFoundation = errors.New("org: unit move across foundation")
	// ErrCursor means a page marker names no record.
	ErrCursor = errors.New("org: unknown page cursor")

	nsmRe = regexp.MustCompile(`^[0-9]{12}$`)
)

// FieldError is refused input, with the field the person must correct.
type FieldError struct{ Field, Message string }

func (e FieldError) Error() string { return "org: invalid " + e.Field }

// StaleError carries the version a stale edit should have named.
type StaleError struct{ Current int32 }

func (e StaleError) Error() string {
	return fmt.Sprintf("org: record changed, now at version %d", e.Current)
}

// FoundationRecord is a stored foundation.
type FoundationRecord struct {
	ID        value.ID
	Name      string
	CreatedAt time.Time
	Version   int32
}

// InstitutionRecord is a stored institution.
type InstitutionRecord struct {
	ID, FoundationID value.ID
	Name             string
	CreatedAt        time.Time
	Version          int32
}

// RegisterCheck records what the official register said about a school number (FR-027).
type RegisterCheck struct {
	Namespace string
	Evidence  value.ID
	CheckedOn value.Date
	UnitType  string
}

// NewUnit is a unit console staff add.
type NewUnit struct {
	InstitutionID                    value.ID
	Name, Level, NPSN, NSM, TimeZone string
	Checks                           []RegisterCheck
}

// IdentityChange edits a unit's name and numbers. A nil field stays; an empty number is cleared.
type IdentityChange struct {
	Name, NPSN, NSM *string
	Checks          []RegisterCheck
}

// NumberChange is one official number before and after, with the check behind it.
type NumberChange struct {
	RegisterCheck
	Before, After string
}

// CleanName trims a structure name and refuses an empty or overlong one.
func CleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if validateName(name) != nil {
		return "", FieldError{"name", "Isi nama, paling panjang 200 karakter"}
	}
	return name, nil
}

// checkNumbers refuses a school without a national number, or with one of the wrong shape.
func (s Summary) checkNumbers() error {
	switch {
	case s.NPSN == "" && s.NSM == "":
		return FieldError{"npsn", "Isi NPSN atau NSM"}
	case s.NPSN != "" && !npsnRe.MatchString(s.NPSN):
		return FieldError{"npsn", "NPSN terdiri dari 8 angka atau huruf kapital"}
	case s.NSM != "" && !nsmRe.MatchString(s.NSM):
		return FieldError{"nsm", "NSM terdiri dari 12 angka"}
	}
	return nil
}

// Identify checks next against the rules for units and pairs every changed number with its register check.
func Identify(before, next Summary, checks []RegisterCheck, today value.Date) ([]NumberChange, error) {
	if next.Level == Office {
		if next.NPSN != "" || next.NSM != "" || len(checks) > 0 {
			return nil, FieldError{"npsn", "Kantor yayasan tidak punya NPSN atau NSM"}
		}
		return nil, nil
	}
	if err := next.checkNumbers(); err != nil {
		return nil, err
	}
	given := map[string]RegisterCheck{}
	for _, c := range checks {
		if _, twice := given[c.Namespace]; twice {
			return nil, FieldError{"identifierChecks", "Satu nomor cukup diperiksa satu kali"}
		}
		given[c.Namespace] = c
	}
	var out []NumberChange
	for _, n := range []NumberChange{
		{RegisterCheck: RegisterCheck{Namespace: "npsn"}, Before: before.NPSN, After: next.NPSN},
		{RegisterCheck: RegisterCheck{Namespace: "nsm"}, Before: before.NSM, After: next.NSM},
	} {
		if n.Before == n.After {
			continue
		}
		c, ok := given[n.Namespace]
		if !ok {
			return nil, FieldError{"identifierChecks", "Periksa " + strings.ToUpper(n.Namespace) + " di data resmi lebih dulu"}
		}
		delete(given, n.Namespace)
		if err := c.supports(next.Level, today); err != nil {
			return nil, err
		}
		n.RegisterCheck = c
		out = append(out, n)
	}
	if len(given) > 0 {
		return nil, FieldError{"identifierChecks", "Pemeriksaan hanya untuk nomor yang berubah"}
	}
	return out, nil
}

// Apply returns the unit after the edit and its changed numbers. A demo unit without numbers may still be renamed
// (0031 BR-001).
func (c IdentityChange) Apply(before Summary, today value.Date) (Summary, []NumberChange, error) {
	next := before
	if c.Name != nil {
		name, err := CleanName(*c.Name)
		if err != nil {
			return before, nil, err
		}
		next.Name = name
	}
	if c.NPSN == nil && c.NSM == nil && len(c.Checks) == 0 {
		return next, nil, nil
	}
	if c.NPSN != nil {
		next.NPSN = *c.NPSN
	}
	if c.NSM != nil {
		next.NSM = *c.NSM
	}
	numbers, err := Identify(before, next, c.Checks, today)
	return next, numbers, err
}

// supports refuses a check that is unproven, dated ahead or about another type of school.
func (c RegisterCheck) supports(level string, today value.Date) error {
	switch {
	case c.Evidence == (value.ID{}):
		return FieldError{"evidenceRef", "Simpan bukti pemeriksaan lebih dulu"}
	case c.CheckedOn.IsZero() || c.CheckedOn.After(today):
		return FieldError{"checkedOn", "Tanggal pemeriksaan tidak boleh setelah hari ini"}
	case registeredLevel(c.UnitType) != level:
		return FieldError{"registryUnitType", "Jenis satuan di data resmi berbeda dengan jenjang sekolah ini"}
	}
	return nil
}

var registeredNames = map[string]string{
	"tamankanakkanak": "tk", "raudhatulathfal": "ra", "raudlatulathfal": "ra",
	"sekolahdasar": "sd", "madrasahibtidaiyah": "mi",
	"sekolahmenengahpertama": "smp", "madrasahtsanawiyah": "mts",
	"sekolahmenengahatas": "sma", "madrasahaliyah": "ma",
	"sekolahmenengahkejuruan": "smk", "pondokpesantren": "pesantren",
	"madrasahdiniyahtakmiliyahula": "mdt_ula", "mdtula": "mdt_ula",
	"madrasahdiniyahtakmiliyahwustha": "mdt_wustha", "mdtwustha": "mdt_wustha",
	"madrasahdiniyahtakmiliyahulya": "mdt_ulya", "mdtulya": "mdt_ulya",
	"pusatkegiatanbelajarmasyarakat": "pkbm", "lembagakursusdanpelatihan": "lkp", "kursus": "lkp",
}

// registeredLevel reads the unit type as the registers write it: a short label or the full name. Empty means unknown.
func registeredLevel(unitType string) string {
	name := strings.Map(func(r rune) rune {
		if !unicode.IsLetter(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, unitType)
	for _, level := range Levels {
		if name == level {
			return level
		}
	}
	return registeredNames[name]
}
