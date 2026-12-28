package domain

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
)

// A key names one answer for good, and a school must see what every choice means in both languages.
func TestBiodataCatalogueIsWhole(t *testing.T) {
	parts := map[string]bool{}
	for _, p := range BiodataParts() {
		if parts[p.Key] || p.Label == "" || p.LabelEN == "" {
			t.Errorf("part %q is double or has no label", p.Key)
		}
		parts[p.Key] = true
		fields := map[string]bool{}
		for _, f := range p.Fields {
			if fields[f.Key] || f.Label == "" || f.LabelEN == "" {
				t.Errorf("field %s.%s is double or has no label", p.Key, f.Key)
			}
			fields[f.Key] = true
			if (f.Kind == form.Pick) != (len(f.Choices) > 0) {
				t.Errorf("field %s.%s has %d choices", p.Key, f.Key, len(f.Choices))
			}
			choices := map[string]bool{}
			for _, c := range f.Choices {
				if choices[c.Key] || c.Label == "" || c.LabelEN == "" {
					t.Errorf("choice %s.%s.%s is double or has no label", p.Key, f.Key, c.Key)
				}
				choices[c.Key] = true
			}
		}
	}
}

func TestBiodataAnswers(t *testing.T) {
	for _, c := range []struct{ part, field, in, want string }{
		{"child", "nickname", "  Ana ", "Ana"}, {"child", "nickname", " ", ""}, {"child", "siblings", "02", "2"}, {"child", "siblings", "31", "!"},
		{"child", "siblings", "two", "!"}, {"child", "religion", "islam", "islam"}, {"child", "religion", "Islam", "!"}, {"child", "nickname", "a\nb", "!"},
		{"child", "nickname", strings.Repeat("a", 121), "!"}, {"address", "street", "Jl. Contoh\nNo. 1", "Jl. Contoh\nNo. 1"}, {"address", "postal_code", "4012", "!"},
		{"identity", "father_nik", "3201-0101-0101-0001", "3201010101010001"}, {"father", "phone", "+62 812-3456-7890", "+6281234567890"}, {"father", "phone", "0812", "!"},
		{"arrival", "passport_until", "2029-02-30", "!"}, {"arrival", "passport_until", "2029-02-28", "2029-02-28"},
	} {
		part, _ := FindBiodataPart(c.part)
		got, err := CleanBiodata(part, map[string]string{c.field: c.in})
		var invalid *ValidationError
		if c.want == "!" {
			if !errors.As(err, &invalid) || invalid.Fields[0].Location != "body.answers."+c.field || strings.Contains(fmt.Sprint(invalid.Fields[0].Message), c.in) {
				t.Errorf("%s.%s: %v, %v", c.part, c.field, got, err)
			}
			continue
		}
		if err != nil || got[c.field] != c.want {
			t.Errorf("%s.%s = %q, %v; want %q", c.part, c.field, got[c.field], err, c.want)
		}
	}
	child, _ := FindBiodataPart("child")
	if _, err := CleanBiodata(child, map[string]string{"father_nik": "1"}); err == nil {
		t.Error("a field of another part was kept")
	}
}
