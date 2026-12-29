package contracts

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var (
	createsOutbox  = regexp.MustCompile(`(?i)CREATE TABLE (?:IF NOT EXISTS )?(?:\w+\.)?outbox\s*\(`)
	createsFailure = regexp.MustCompile(`(?i)CREATE TABLE (?:IF NOT EXISTS )?(?:\w+\.)?outbox_failure\s*\(`)
)

// The relay reads a module's outbox_failure table for every event it takes from that module's outbox, so an outbox without
// one delivers nothing from its first event on.
func TestEveryOutboxHasItsFailureTable(t *testing.T) {
	files, err := filepath.Glob("../../modules/*/migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	outbox, failure := map[string]bool{}, map[string]bool{}
	for _, file := range files {
		sql, err := os.ReadFile(file) //nolint:gosec // a file of this repository
		if err != nil {
			t.Fatal(err)
		}
		module := filepath.Base(filepath.Dir(filepath.Dir(file)))
		outbox[module] = outbox[module] || createsOutbox.Match(sql)
		failure[module] = failure[module] || createsFailure.Match(sql)
	}
	found := 0
	for module, has := range outbox {
		if !has {
			continue
		}
		found++
		if !failure[module] {
			t.Errorf("%s has an outbox and no outbox_failure table", module)
		}
	}
	if found < 14 {
		t.Fatalf("found %d outboxes; the pattern no longer matches how migrations write them", found)
	}
}
