package application

import (
	"fmt"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// What is kept passes the same check again unchanged, so a saved part can always be saved once more.
func TestCleanBiodataStaysClean(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		part := rapid.SampledFrom(domain.BiodataParts()).Draw(t, "part")
		in := map[string]string{}
		for _, f := range part.Fields {
			answers := append(make([]*rapid.Generator[string], 0, 2+len(f.Choices)), rapid.String(), rapid.StringMatching(`\+?[0-9 .-]{1,18}`))
			for _, c := range f.Choices {
				answers = append(answers, rapid.Just(c.Key))
			}
			if clean, err := domain.CleanBiodata(part, map[string]string{f.Key: rapid.OneOf(answers...).Draw(t, f.Key)}); err == nil && len(clean) > 0 {
				in[f.Key] = clean[f.Key]
			}
		}
		again, err := domain.CleanBiodata(part, in)
		if err != nil || fmt.Sprint(again) != fmt.Sprint(in) {
			t.Fatalf("%v became %v: %v", in, again, err)
		}
	})
}
