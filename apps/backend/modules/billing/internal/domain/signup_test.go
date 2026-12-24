package domain

import (
	"errors"
	"testing"
)

func signupContent() SignupContent {
	return SignupContent{
		FoundationName: " Yayasan Uji ", PlanCode: "satu_tahun", Modules: []string{"finance", "attendance", "finance"},
		Contact: SignupContact{Name: "Orang Uji", Role: "Kepala sekolah", Phone: "+6281234567890"},
		Units:   []SignupUnit{{Name: "SD Uji", Level: "sd", NPSN: "20100001", Students: 60}},
	}
}

func TestSignupContentClean(t *testing.T) {
	got, err := signupContent().Clean()
	if err != nil || got.FoundationName != "Yayasan Uji" || len(got.Modules) != 2 {
		t.Fatalf("clean content: %+v, %v", got, err)
	}
	for _, tt := range []struct {
		field  string
		change func(*SignupContent)
	}{
		{"foundationName", func(c *SignupContent) { c.FoundationName = "  " }},
		{"contact.name", func(c *SignupContent) { c.Contact.Name = "" }},
		{"contact.role", func(c *SignupContent) { c.Contact.Role = "" }},
		{"contact.phone", func(c *SignupContent) { c.Contact.Phone = "0812" }},
		{"modules", func(c *SignupContent) { c.Modules = nil }},
		{"units", func(c *SignupContent) { c.Units = nil }},
		{"units", func(c *SignupContent) { c.Units = make([]SignupUnit, 11) }},
		{"units[0].name", func(c *SignupContent) { c.Units[0].Name = "" }},
		{"units[0].npsn", func(c *SignupContent) { c.Units[0].NPSN = "" }},
		{"units[0].npsn", func(c *SignupContent) { c.Units[0].NPSN = "12" }},
		{"units[0].nsm", func(c *SignupContent) { c.Units[0].NSM = "12" }},
		{"units[0].students", func(c *SignupContent) { c.Units[0].Students = 0 }},
		{"units[1].npsn", func(c *SignupContent) { c.Units = append(c.Units, c.Units[0]) }},
	} {
		c := signupContent()
		tt.change(&c)
		_, err := c.Clean()
		var field FieldError
		if !errors.As(err, &field) || field.Field != tt.field {
			t.Errorf("want %s, got %v", tt.field, err)
		}
	}
}
