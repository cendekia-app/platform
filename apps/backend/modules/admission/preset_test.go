package admission

import (
	"slices"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// AC-003, FR-006, NFR-001: every preset fits the biodata, stays short at registration and asks nothing sensitive before the seat, except
// what an inclusive school needs to answer at all.
func TestPresetsFitTheBiodata(t *testing.T) {
	t.Parallel()
	catalogue := domain.Catalogue(people.BiodataParts())
	for _, p := range domain.Presets(catalogue) {
		sections := p.Form.Sections(catalogue)
		if asked := len(p.Form.Asks); asked < 8 {
			t.Errorf("%s asks %d questions; its names do not fit the catalogue", p.Key, asked)
		}
		now := domain.AtRegistration(sections)
		if len(now) > 4 { // the child and the guardian are the first of five steps
			t.Errorf("%s has %d parts at registration", p.Key, len(now))
		}
		for _, s := range now {
			if s.Sensitive && p.Key != "inclusive" && (p.Key != "international" || s.Key != "arrival") {
				t.Errorf("%s asks %s before the seat", p.Key, s.Key)
			}
		}
		for _, paper := range slices.Concat(p.Papers, p.Later) {
			if !slices.Contains(domain.Papers, paper) {
				t.Errorf("%s asks for the unknown paper %s", p.Key, paper)
			}
		}
	}
	// FR-015: what a preset proposes, a kindergarten and an SD may use.
	for _, p := range domain.Presets(catalogue) {
		if (p.Key == "preschool" || p.Key == "primary") && slices.Contains(p.Steps, domain.WrittenTest) {
			t.Errorf("%s proposes a test", p.Key)
		}
	}
	for level, want := range map[string]string{"tk": "preschool", "mi": "primary", "smk": "vocational", "lain": ""} {
		if got := domain.PresetFor(level); got != want {
			t.Errorf("%s gets %q", level, got)
		}
	}
}
