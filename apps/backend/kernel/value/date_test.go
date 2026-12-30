package value_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func mustDate(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", s, err)
	}
	return d
}

func TestParseDate(t *testing.T) {
	t.Parallel()
	valid := []string{"0001-01-01", "2027-01-11", "2028-02-29", "9999-12-31"}
	for _, s := range valid {
		d, err := value.ParseDate(s)
		if err != nil {
			t.Fatalf("ParseDate(%q) unexpected error: %v", s, err)
		}
		if d.String() != s {
			t.Fatalf("ParseDate(%q).String() = %q", s, d.String())
		}
	}

	invalid := []string{
		"",
		"2027-1-1",
		"2027-02-29",
		"2027-13-01",
		"2027-00-10",
		"2027-01-32",
		"0000-01-01",
		"2027-01-11T00:00:00Z",
		"2027/01/11",
		"10000-01-01",
		"-001-01-01",
		"not-a-date",
	}
	for _, s := range invalid {
		if d, err := value.ParseDate(s); err == nil {
			t.Fatalf("ParseDate(%q) succeeded with %v, want error", s, d)
		}
	}
}

func TestTodayAsiaJakarta(t *testing.T) {
	t.Parallel()
	// 16:59:59 UTC is 23:59:59 WIB (same day); 17:00:00 UTC is 00:00:00 WIB (next day).
	beforeMidnight := value.FixedClock{T: time.Date(2027, 1, 11, 16, 59, 59, 0, time.UTC)}
	atMidnight := value.FixedClock{T: time.Date(2027, 1, 11, 17, 0, 0, 0, time.UTC)}

	if got := value.Today(beforeMidnight); got != mustDate(t, "2027-01-11") {
		t.Fatalf("16:59Z in Jakarta = %s, want 2027-01-11", got)
	}
	if got := value.Today(atMidnight); got != mustDate(t, "2027-01-12") {
		t.Fatalf("17:00Z in Jakarta = %s, want 2027-01-12", got)
	}
	if got := value.Today(nil); got.IsZero() {
		t.Fatal("Today(nil) returned zero date")
	}
	if got := value.Today(value.FixedClock{T: time.Date(0, 12, 31, 0, 0, 0, 0, time.UTC)}); got != mustDate(t, "0001-01-01") {
		t.Fatalf("Today(year 0) = %s, want 0001-01-01", got)
	}
	if got := value.Today(value.FixedClock{T: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}); got != mustDate(t, "9999-12-31") {
		t.Fatalf("Today(year 10000) = %s, want 9999-12-31", got)
	}
}

func TestDateOperations(t *testing.T) {
	t.Parallel()
	d := mustDate(t, "2028-02-28")
	if got := d.AddDays(1); got != mustDate(t, "2028-02-29") {
		t.Fatalf("2028-02-28 + 1 = %s", got)
	}
	if got := d.AddDays(2); got != mustDate(t, "2028-03-01") {
		t.Fatalf("2028-02-28 + 2 = %s", got)
	}
	if got := d.AddDays(-1); got != mustDate(t, "2028-02-27") {
		t.Fatalf("2028-02-28 - 1 = %s", got)
	}
	if got := (value.Date{}).AddDays(5); !got.IsZero() {
		t.Fatalf("zero.AddDays(5) = %s, want zero", got)
	}
	if got := (value.Date{}).String(); got != "" {
		t.Fatalf("zero.String() = %q, want empty", got)
	}
	if got := mustDate(t, "9999-12-31").AddDays(1); got != mustDate(t, "9999-12-31") {
		t.Fatalf("9999-12-31 + 1 = %s, want clamped 9999-12-31", got)
	}
	if got := mustDate(t, "0001-01-01").AddDays(-1); got != mustDate(t, "0001-01-01") {
		t.Fatalf("0001-01-01 - 1 = %s, want clamped 0001-01-01", got)
	}
	if got := mustDate(t, "2027-01-11").AddDays(math.MaxInt); got != mustDate(t, "9999-12-31") {
		t.Fatalf("AddDays(MaxInt) = %s, want 9999-12-31", got)
	}
	if got := mustDate(t, "2027-01-11").AddDays(math.MinInt); got != mustDate(t, "0001-01-01") {
		t.Fatalf("AddDays(MinInt) = %s, want 0001-01-01", got)
	}

	a, b := mustDate(t, "2027-01-11"), mustDate(t, "2027-01-12")
	if !a.Before(b) || b.Before(a) || a.Before(a) {
		t.Fatal("Before ordering wrong")
	}
	if !b.After(a) || a.After(b) || a.After(a) {
		t.Fatal("After ordering wrong")
	}
	if a.Weekday() != time.Monday {
		t.Fatalf("2027-01-11 weekday = %v, want Monday", a.Weekday())
	}
}

func TestDateJSONAndPgtype(t *testing.T) {
	t.Parallel()
	d := mustDate(t, "2027-01-11")
	raw, err := json.Marshal(d)
	if err != nil || string(raw) != `"2027-01-11"` {
		t.Fatalf("MarshalJSON = %s, %v", raw, err)
	}
	var got value.Date
	if err := json.Unmarshal(raw, &got); err != nil || got != d {
		t.Fatalf("UnmarshalJSON = %v, %v", got, err)
	}
	if err := json.Unmarshal([]byte("null"), &got); err != nil || !got.IsZero() {
		t.Fatalf("UnmarshalJSON(null) = %v, %v", got, err)
	}
	zeroRaw, err := json.Marshal(value.Date{})
	if err != nil || string(zeroRaw) != "null" {
		t.Fatalf("zero MarshalJSON = %s, %v", zeroRaw, err)
	}
	if err := json.Unmarshal([]byte(`"bad"`), &got); err == nil {
		t.Fatal("UnmarshalJSON accepted invalid date")
	}

	// TextMarshaler / TextUnmarshaler
	txt, err := d.MarshalText()
	if err != nil || string(txt) != "2027-01-11" {
		t.Fatalf("MarshalText = %q, %v", txt, err)
	}
	var fromText value.Date
	if err := fromText.UnmarshalText(txt); err != nil || fromText != d {
		t.Fatalf("UnmarshalText = %v, %v", fromText, err)
	}
	// Zero MarshalText -> UnmarshalText round-trips and clears non-zero receiver.
	zeroTxt, err := (value.Date{}).MarshalText()
	if err != nil || len(zeroTxt) != 0 {
		t.Fatalf("zero MarshalText = %q, %v", zeroTxt, err)
	}
	if err := fromText.UnmarshalText(zeroTxt); err != nil || !fromText.IsZero() {
		t.Fatalf("UnmarshalText(empty) = %v, %v (want zero)", fromText, err)
	}
	if err := fromText.UnmarshalText([]byte("invalid")); err == nil {
		t.Fatal("UnmarshalText accepted invalid text")
	}

	// pgtype DateValuer / DateScanner + sql.Scanner / driver.Valuer
	pv, err := d.DateValue()
	if err != nil || !pv.Valid {
		t.Fatalf("DateValue = %+v, %v", pv, err)
	}
	var scanned value.Date
	if err := scanned.ScanDate(pv); err != nil || scanned != d {
		t.Fatalf("ScanDate = %v, %v", scanned, err)
	}
	if err := scanned.ScanDate(pgtype.Date{Valid: true, InfinityModifier: pgtype.Infinity}); err == nil {
		t.Fatal("ScanDate accepted infinity")
	}
	if err := scanned.ScanDate(pgtype.Date{Valid: true, Time: time.Date(0, 12, 31, 0, 0, 0, 0, time.UTC)}); err == nil {
		t.Fatal("ScanDate accepted year 0")
	}
	if err := scanned.ScanDate(pgtype.Date{Valid: true, Time: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}); err == nil {
		t.Fatal("ScanDate accepted year 10000")
	}
	if err := scanned.ScanDate(pgtype.Date{Valid: false}); err != nil || !scanned.IsZero() {
		t.Fatalf("ScanDate(NULL) = %v, %v", scanned, err)
	}
	dv, err := d.Value()
	if err != nil || dv != "2027-01-11" {
		t.Fatalf("Value = %v, %v", dv, err)
	}
	if err := scanned.Scan(dv); err != nil || scanned != d {
		t.Fatalf("Scan = %v, %v", scanned, err)
	}
	if err := scanned.Scan(nil); err != nil || !scanned.IsZero() {
		t.Fatalf("Scan(nil) = %v, %v", scanned, err)
	}
}

func genDate() *rapid.Generator[value.Date] {
	return rapid.Custom(func(t *rapid.T) value.Date {
		days := rapid.IntRange(0, 400000).Draw(t, "days")
		base, _ := value.ParseDate("1900-01-01")
		return base.AddDays(days)
	})
}

func TestDateProperties(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		a := genDate().Draw(t, "a")
		b := genDate().Draw(t, "b")
		delta := rapid.IntRange(-5000, 5000).Draw(t, "delta")

		// String round-trips through ParseDate.
		parsed, err := value.ParseDate(a.String())
		if err != nil || parsed != a {
			t.Fatalf("ParseDate(%q) = %v, %v (want %v)", a.String(), parsed, err, a)
		}

		// JSON round-trips.
		raw, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		var unmarshaled value.Date
		if err := json.Unmarshal(raw, &unmarshaled); err != nil || unmarshaled != a {
			t.Fatalf("JSON round-trip %s: %v (%v)", raw, unmarshaled, err)
		}

		// Text round-trips (including clearing a non-zero receiver on zero Date).
		txt, err := a.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		var fromText value.Date
		if err := fromText.UnmarshalText(txt); err != nil || fromText != a {
			t.Fatalf("Text round-trip %q: %v (%v)", txt, fromText, err)
		}
		zeroTxt, err := (value.Date{}).MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		if err := fromText.UnmarshalText(zeroTxt); err != nil || !fromText.IsZero() {
			t.Fatalf("zero Text round-trip: %v (%v)", fromText, err)
		}

		// Any AddDays delta (even extreme) stays within 1..9999 and round-trips through String/ParseDate.
		extremeDelta := rapid.OneOf(
			rapid.IntRange(-4_000_000, 4_000_000),
			rapid.SampledFrom([]int{math.MinInt, math.MaxInt}),
		).Draw(t, "extremeDelta")
		clamped := a.AddDays(extremeDelta)
		if reparsed, err := value.ParseDate(clamped.String()); err != nil || reparsed != clamped {
			t.Fatalf("clamped AddDays(%d) -> %q failed ParseDate: %v", extremeDelta, clamped.String(), err)
		}

		// pgtype round-trips.
		pv, err := a.DateValue()
		if err != nil {
			t.Fatal(err)
		}
		var scanned value.Date
		if err := scanned.ScanDate(pv); err != nil || scanned != a {
			t.Fatalf("pgtype round-trip: %v (%v)", scanned, err)
		}

		// AddDays is reversible.
		if shifted := a.AddDays(delta).AddDays(-delta); shifted != a {
			t.Fatalf("%s + %d - %d = %s", a, delta, delta, shifted)
		}

		// Strict total order (trichotomy).
		lt, eq, gt := a.Before(b), a == b, a.After(b)
		if (lt && eq) || (lt && gt) || (eq && gt) || (!lt && !eq && !gt) {
			t.Fatalf("order violation for %s, %s: lt=%t eq=%t gt=%t", a, b, lt, eq, gt)
		}
	})
}

func TestDateLong(t *testing.T) {
	t.Parallel()
	d, err := value.ParseDate("2027-08-04")
	if err != nil || d.Long() != "4 Agustus 2027" || (value.Date{}).Long() != "" {
		t.Fatalf("%q %q %v", d.Long(), value.Date{}.Long(), err)
	}
}
