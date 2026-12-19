package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCheckFindsViolations(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	m := modulePath + "/modules"
	files := map[string]string{
		"modules/org/module.go":                               "package org\n",
		"modules/org/contract.go":                             "package org\n",
		"modules/org/internal/domain/unit.go":                 "package domain\nimport _ \"" + modulePath + "/kernel/value\"\n",
		"modules/finance/module.go":                           "package finance\n",
		"modules/finance/migrations/0001_init.sql":            "-- +goose Up\nCREATE TABLE x (id uuid); -- org.unit is fine in a comment\n",
		"modules/finance/migrations/0002_join.sql":            "-- +goose Up\nSELECT * FROM savings_account a JOIN org.unit u ON u.id = a.unit_id WHERE tenancy.current_unit() IS NOT NULL;\n",
		"modules/finance/internal/savings/service.go":         "package savings\nimport _ \"" + m + "/org/internal/domain\"\n",
		"modules/finance/internal/domain/deposit.go":          "package domain\nimport _ \"github.com/jackc/pgx/v5\"\n",
		"modules/finance/internal/application/deposit.go":     "package application\nimport _ \"" + m + "/finance/internal/adapters/postgres\"\n",
		"modules/finance/internal/application/balance.go":     "package application\nimport _ \"net/http\"\n",
		"modules/finance/internal/adapters/http/deposits.go":  "package http\nimport _ \"" + m + "/finance/internal/adapters/postgres\"\n",
		"modules/finance/internal/adapters/postgres/store.go": "package postgres\nimport _ \"" + m + "/finance/internal/application\"\n",
		"modules/finance/internal/adapters/grpc/server.go":    "package grpc\n",
		"modules/finance/internal/adapters/http/org.go":       "package http\nimport _ \"" + m + "/org\"\n",
		"modules/finance/internal/adapters/http/catalog.go":   "package http\nimport _ \"" + m + "\"\n",
		"modules/exam/helpers.go":                             "package exam\n",
		"modules/exam/migrations/init.sql":                    "SELECT 1;\n",
		"modules/sync/module.go":                              "package sync\n",
		"modules/org/internal/application/org_test.go":        "package application\n",
		"kernel/db/db.go":                                     "package db\n",
	}
	for path, body := range files {
		write(t, filepath.Join(root, path), body)
	}
	problems, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(problems, "\n")
	for _, want := range []string{
		"modules/exam: missing module.go",
		`modules/exam: unexpected file "helpers.go"`,
		`modules/exam: migration "init.sql" must be named`,
		`modules/sync: module name "sync" clashes`,
		"modules/finance: internal/savings: internal holds only domain, application, adapters",
		"modules/finance: internal/adapters/grpc: internal/adapters holds only http, postgres, messaging",
		"internal/savings/service.go imports " + m + "/org/internal/domain: another module is reached only through",
		"internal/domain/deposit.go imports github.com/jackc/pgx/v5: domain imports only",
		"internal/application/deposit.go imports " + m + "/finance/internal/adapters/postgres: application declares ports",
		"internal/application/balance.go imports net/http: application never imports HTTP",
		"internal/adapters/http/deposits.go imports " + m + "/finance/internal/adapters/postgres: adapters never import each other",
		"internal/adapters/http/catalog.go imports " + m + ": a module never imports the catalog",
		`migrations/0002_join.sql:2 names schema "org"`,
		"kernel/db/db.go: name the file for what it holds",
		"modules/org/internal/application/org_test.go: name the file for what it holds",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing problem %q in:\n%s", want, got)
		}
	}
	for _, allowed := range []string{
		"adapters/postgres/store.go imports",   // an adapter implements application's ports
		"adapters/http/org.go imports",         // another module's contract
		"0001_init.sql",                        // a schema in a comment
		`names schema "tenancy"`,               // the kernel's shared functions
		"modules/org: internal/domain/unit.go", // kernel/value in domain
	} {
		if strings.Contains(got, allowed) {
			t.Errorf("reported something allowed (%s):\n%s", allowed, got)
		}
	}
}

func TestCheckRealBackend(t *testing.T) {
	t.Parallel()
	problems, err := Check("../../apps/backend")
	if err != nil {
		t.Fatal(err)
	}
	if len(problems) > 0 {
		t.Fatalf("backend violates module rules:\n%s", strings.Join(problems, "\n"))
	}
}

func TestLedgerInsertBoundary(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		sql    string
		reject bool
	}{
		{"INSERT INTO ledger_posting DEFAULT VALUES", true},
		{"insert\n into -- note\n \"finance\".\"ledger_journal\" (id) VALUES ($1)", true},
		{"WITH rows AS (INSERT INTO ledger_account DEFAULT VALUES RETURNING *) SELECT * FROM rows", true},
		{"-- INSERT INTO ledger_posting\nSELECT * FROM ledger_posting", false},
		{"INSERT INTO savings_entry DEFAULT VALUES", false},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "internal/adapters/postgres/queries.sql"), tc.sql)
		problems, err := checkSQL(dir, "finance", nil)
		if err != nil || (len(problems) > 0) != tc.reject {
			t.Errorf("%q: problems %v, err %v, want rejection %t", tc.sql, problems, err, tc.reject)
		}
	}
}
