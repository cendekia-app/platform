package app

import (
	"strings"
	"testing"
)

func TestDevVersion(t *testing.T) {
	t.Parallel()
	for commit, want := range map[string]string{
		strings.Repeat("ab12", 10): "dev-ab12ab12ab12",
		"unknown":                  "dev-000000000000",
		"":                         "dev-000000000000",
	} {
		if got := devVersion(commit); got != want {
			t.Errorf("devVersion(%q) = %q, want %q", commit, got, want)
		}
	}
}
