package domain

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png" // the other format a photo may have
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// PublicMedia is the purpose a guardian agrees to before a child's name or face is published (0072 FR-007).
const PublicMedia = "public_media"

var (
	ErrSiteOff      = errors.New("communication: the site is not switched on for this unit")
	ErrNoSite       = errors.New("communication: no such site")
	ErrAddressTaken = errors.New("communication: another school has this address")
	ErrPhoto        = errors.New("communication: not a photo")
	ErrNoStorage    = errors.New("communication: photos have no storage")
)

// ChildError refuses to publish something about children whose guardian did not agree.
type ChildError struct{ Names []string }

func (e *ChildError) Error() string { return "communication: published without consent" }

// Where something of a site stands.
const (
	SiteDraft   = "draft"
	SiteLive    = "live"
	SiteRemoved = "removed"
)

type (
	Site struct {
		Unit, Foundation       value.ID
		Name, Address, Tagline string
		Open                   bool
		Version                int32
	}
	// SitePage is what the office writes. Live is what visitors read, nil before it is published.
	SitePage struct {
		Slug, Title, Body string
		Place             int32
		Live              *LivePage
	}
	LivePage struct {
		Title, Body string
		At          time.Time
	}
	SitePhoto struct {
		ID            value.ID
		Caption       string
		Width, Height int32
		Live          bool
		Children      []value.ID // who can be recognised
		At            time.Time
	}
	// SiteNews is an announcement as visitors read it.
	SiteNews struct {
		ID          value.ID
		Title, Body string
		At          time.Time
	}
)

var (
	siteAddress = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)
	pageSlug    = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

func (s Site) Clean() (Site, error) {
	s.Address, s.Tagline = strings.ToLower(strings.TrimSpace(s.Address)), oneLine(s.Tagline)
	if !siteAddress.MatchString(s.Address) {
		return s, &FieldError{"body.address", "Alamat berisi 3 sampai 40 huruf kecil, angka, atau tanda hubung"}
	}
	if utf8.RuneCountInString(s.Tagline) > 200 {
		return s, &FieldError{"body.tagline", "Kalimat ini paling panjang 200 karakter"}
	}
	return s, nil
}

func (p SitePage) Clean() (SitePage, error) {
	p.Title, p.Body = oneLine(p.Title), cleanText(p.Body)
	switch {
	case !pageSlug.MatchString(p.Slug) || len(p.Slug) > 40 || p.Slug == "berita" || p.Slug == "galeri":
		return p, &FieldError{"path.slug", "Alamat halaman ini tidak bisa dipakai"}
	case p.Title == "" || utf8.RuneCountInString(p.Title) > 80:
		return p, &FieldError{"body.title", "Judul berisi 1 sampai 80 karakter"}
	case utf8.RuneCountInString(p.Body) > 10_000:
		return p, &FieldError{"body.body", "Isi paling panjang 10.000 karakter"}
	}
	return p, nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// PageItem, NewsItem and PhotoItem name something published, to remember which children it is about.
func PageItem(slug string) string { return "page:" + slug }

func NewsItem(id value.ID) string { return "news:" + id.String() }

func PhotoItem(id value.ID) string { return "photo:" + id.String() }

// NamedIn finds the pupils whose full name stands in a text, whatever the case and the marks between the words. A name of one
// word is left out, because it is often an ordinary word too (BR-003).
func NamedIn(text string, pupils map[value.ID]string) []value.ID {
	words := " " + bare(text) + " "
	var out []value.ID
	for id, name := range pupils {
		if n := bare(name); strings.Contains(n, " ") && strings.Contains(words, " "+n+" ") {
			out = append(out, id)
		}
	}
	slices.SortFunc(out, func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
	return out
}

// bare keeps letters and digits in lower case with one space between the words. An apostrophe inside a word falls out, so that
// "Nu'man" and "Numan" are alike.
func bare(s string) string {
	var out strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			out.WriteRune(r)
		case r != '\'' && r != '’' && r != '‘' && r != '`':
			out.WriteByte(' ')
		}
	}
	return oneLine(out.String())
}

const (
	maxPhoto = 2 << 20
	maxSide  = 2400
)

// Redraw reads a photo and draws it again. Nothing of what the camera wrote beside the picture stays, such as the place.
func Redraw(data []byte) (drawn []byte, width, height int32, err error) {
	if len(data) == 0 || len(data) > maxPhoto {
		return nil, 0, 0, ErrPhoto
	}
	header, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "jpeg" && format != "png" || header.Width < 1 || header.Height < 1 || header.Width > maxSide || header.Height > maxSide {
		return nil, 0, 0, ErrPhoto
	}
	picture, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, ErrPhoto
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, picture, &jpeg.Options{Quality: 82}); err != nil {
		return nil, 0, 0, ErrPhoto
	}
	return out.Bytes(), int32(header.Width), int32(header.Height), nil //nolint:gosec // at most maxSide
}
