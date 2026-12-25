package domain

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestMissing(t *testing.T) {
	for level := range presets {
		first, err := Missing(level, nil)
		if err != nil || len(first) == 0 {
			t.Fatalf("%s: %d subjects, %v", level, len(first), err)
		}
		seen := map[string]bool{}
		for i, s := range first {
			if clean, err := s.Clean(); err != nil || !reflect.DeepEqual(clean, s) || seen[s.Code] || s.Position != int32(i+1) {
				t.Errorf("%s: subject %+v, %v", level, s, err)
			}
			seen[s.Code] = true
		}
		if again, err := Missing(level, first); err != nil || len(again) != 0 {
			t.Errorf("%s: a second time adds %d, %v", level, len(again), err)
		}
	}
	kept := []Subject{{Code: "MTK", Position: 7}}
	added, err := Missing("sd", kept)
	if err != nil || added[0].Position != 8 {
		t.Errorf("after place 7 the next is %+v, %v", added[0], err)
	}
	if _, err := Missing("pesantren", nil); !errors.Is(err, ErrNoPreset) {
		t.Errorf("pesantren: %v", err)
	}
	if early, _ := Missing("tk", nil); early[0].Reporting != Narrative {
		t.Error("early childhood is reported with a score")
	}
}

func TestDiniyahSubjectsHaveArabicNames(t *testing.T) {
	for _, level := range []string{"mdt_ula", "mdt_wustha", "mdt_ulya"} {
		list, err := Missing(level, nil)
		if err != nil || len(list) != 9 {
			t.Fatalf("%s: %d subjects, %v", level, len(list), err)
		}
		for _, s := range list {
			if _, err := s.Clean(); err != nil {
				t.Errorf("%s: %v", s.Code, err)
			}
			if s.Category == "religion" && s.NameArabic == "" {
				t.Errorf("%s has no Arabic name", s.Code)
			}
		}
	}
	if _, err := (Subject{Code: "FIK", Name: "Fikih", NameArabic: "Fiqh", Position: 1}).Clean(); err == nil {
		t.Error("Latin letters were taken for Arabic")
	}
}

func TestCheckPosts(t *testing.T) {
	a, b, staff := value.NewID(), value.NewID(), value.NewID()
	if err := CheckPosts([]Post{{a, staff}, {b, staff}}); err != nil {
		t.Error(err)
	}
	for _, bad := range [][]Post{{{a, staff}, {a, staff}}, {{a, value.ID{}}}, {{value.ID{}, staff}}} {
		if CheckPosts(bad) == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}
