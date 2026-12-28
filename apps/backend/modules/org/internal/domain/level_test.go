package domain

import "testing"

func TestLevelInfosFollowLevels(t *testing.T) {
	if len(LevelInfos) != len(Levels) {
		t.Fatalf("%d level infos for %d levels", len(LevelInfos), len(Levels))
	}
	for i, l := range LevelInfos {
		if l.Code != Levels[i] || l.Label == "" || (l.Ministry != "kemendikdasmen" && l.Ministry != "kemenag" && l.Code != Office) {
			t.Errorf("level %d = %+v, want code %q with a label and ministry", i, l, Levels[i])
		}
	}
}
