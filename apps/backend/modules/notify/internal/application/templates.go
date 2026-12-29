package application

import (
	"errors"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Content struct {
	Title, Body, Path string
	Mail              bool
}
type definition struct {
	subject, fields, path string
	email                 bool
}

var templates = map[Template]definition{
	Invitation:          {"Undangan bergabung di Cendekia – {unitName}", "unitName roleLabel expiresOn", "", true},
	SignInReset:         {"Akses masuk Cendekia Anda diatur ulang", "unitName expiresOn", "", true},
	SignInMoved:         {"Alamat masuk Cendekia Anda akan diganti", "unitName", "", true},
	VerificationPending: {"{count} serah terima menunggu verifikasi", "unitName count", "/savings/handovers", true},
	ApprovalRequested:   {"{count} permintaan menunggu persetujuan Anda", "unitName count requestKind", "/approvals", true},
	FinanceStatus:       {"Status transaksi tabungan", "unitName statusLabel link", "", false},
	WeeklyReportReady:   {"Laporan mingguan tabungan tersedia", "unitName link", "", true},
	WorkStatus:          {"Perubahan di Cendekia", "unitName statusLabel link", "", false},
	IncidentNotice:      {"Pemberitahuan insiden data – {foundationName}", "foundationName noticeText contact", "", true},
}

var pathPattern = regexp.MustCompile(`^/[A-Za-z0-9/_-]{1,199}$`)

func validateFields(m Message, d definition) bool {
	fields := strings.Fields(d.fields)
	if len(m.Params) != len(fields) {
		return false
	}
	for _, key := range fields {
		v := m.Params[key]
		if strings.TrimSpace(v) == "" || strings.IndexFunc(v, unicode.IsControl) >= 0 || utf8.RuneCountInString(v) > map[bool]int{true: 4000, false: 200}[key == "noticeText"] {
			return false
		}
	}
	if count := m.Params["count"]; count != "" {
		n, err := strconv.Atoi(count)
		if err != nil || n < 1 || n > 1000000 {
			return false
		}
	}
	if kind := m.Params["requestKind"]; kind != "" && requestPaths[kind] == "" {
		return false
	}
	if link := m.Params["link"]; link != "" && (!pathPattern.MatchString(link) || strings.HasPrefix(link, "//")) {
		return false
	}
	return validateSecrets(m)
}

// requestPaths lists every kind of request that asks for approval and the page that decides it.
var requestPaths = map[string]string{
	"Potongan": "/savings/deductions", "Penarikan": "/savings/withdrawals", "Keperluan": "/savings/purposes",
	"Koreksi setoran": "/approvals", "Pembagian tabungan": "/savings/payouts",
}

func validateSecrets(m Message) bool {
	if m.Template != Invitation && m.Template != SignInReset {
		return len(m.SecretParams) == 0
	}
	u, err := url.Parse(m.SecretParams["link"])
	_, dateErr := time.Parse(time.DateOnly, m.Params["expiresOn"])
	return dateErr == nil && len(m.SecretParams) == 1 && err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil
}

func validRecipient(t Template, r Recipient) bool {
	if r.Address == "" {
		return r.StaffID != (value.ID{}) && t != Invitation && t != SignInMoved && t != IncidentNotice
	}
	a, err := mail.ParseAddress(r.Address)
	return r.StaffID == (value.ID{}) && (t == Invitation || t == SignInReset || t == SignInMoved || t == IncidentNotice) && err == nil && a.Address == r.Address && len(r.Address) <= 254
}

// Render validates the whole command before the first insert. Secret links never enter inbox text.
func Render(m Message) (Content, error) {
	d, ok := templates[m.Template]
	if !ok {
		return Content{}, ErrUnknownTemplate
	}
	if len(m.To) == 0 || len(m.To) > 50 || strings.TrimSpace(m.SourceKey) == "" || len(m.SourceKey) > 120 || !validateFields(m, d) {
		return Content{}, ErrInvalidMessage
	}
	for _, r := range m.To {
		if !validRecipient(m.Template, r) {
			return Content{}, ErrInvalidMessage
		}
	}
	c := Compose(m.Template, m.Params)
	if utf8.RuneCountInString(c.Title) > 120 {
		return Content{}, ErrInvalidMessage
	}
	return c, nil
}

func Compose(t Template, p map[string]string) Content {
	d := templates[t]
	title := strings.NewReplacer("{unitName}", p["unitName"], "{count}", p["count"], "{foundationName}", p["foundationName"]).Replace(d.subject)
	c := Content{Title: title, Path: d.path, Mail: d.email && p["requestKind"] != "Potongan", Body: p["unitName"] + " · Buka Cendekia untuk melihat rincian."}
	if p["link"] != "" {
		c.Path = p["link"]
	}
	switch t {
	case VerificationPending, WeeklyReportReady:
		return c
	case WorkStatus, FinanceStatus:
		c.Body = p["unitName"] + " · " + p["statusLabel"]
	case Invitation:
		c.Body = p["roleLabel"] + " · Berlaku sampai " + p["expiresOn"]
	case SignInReset:
		c.Body = p["unitName"] + " · Berlaku sampai " + p["expiresOn"]
	case SignInMoved:
		c.Body = p["unitName"] + " · Petugas sekolah mengganti alamat email untuk masuk ke akun Anda. Jika bukan Anda yang memintanya, segera hubungi kepala sekolah."
	case IncidentNotice:
		c.Body = p["noticeText"] + "\n" + p["contact"]
	case ApprovalRequested:
		c.Body = p["unitName"] + " · " + p["requestKind"]
		c.Path = requestPaths[p["requestKind"]]
		if c.Path == "" {
			c.Path = d.path
		}
	}
	return c
}

var ErrTemporary = errors.New("temporary delivery failure")

func RetryDelay(attempt int) time.Duration {
	if attempt < 1 || attempt > 5 {
		return 0
	}
	return [...]time.Duration{1, 5, 30, 120, 360}[attempt-1] * time.Minute
}
