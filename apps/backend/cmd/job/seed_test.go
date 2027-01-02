package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

func TestValidateAppEnv(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		env      map[string]string
		want     string
		wantErr  bool
		contains []string
	}{
		{
			name:     "unset APP_ENV refused",
			env:      map[string]string{},
			wantErr:  true,
			contains: []string{"APP_ENV", "local, development, or staging"},
		},
		{
			name:     "empty APP_ENV refused",
			env:      map[string]string{"APP_ENV": ""},
			wantErr:  true,
			contains: []string{"APP_ENV", "local, development, or staging"},
		},
		{
			name:     "production refused",
			env:      map[string]string{"APP_ENV": "production"},
			wantErr:  true,
			contains: []string{"APP_ENV", "production", "local, development, or staging"},
		},
		{
			name:     "unknown value refused",
			env:      map[string]string{"APP_ENV": "qa"},
			wantErr:  true,
			contains: []string{"APP_ENV", "qa", "local, development, or staging"},
		},
		{
			name: "local allowed",
			env:  map[string]string{"APP_ENV": "local"},
			want: "local",
		},
		{
			name: "development allowed",
			env:  map[string]string{"APP_ENV": "development"},
			want: "development",
		},
		{
			name: "staging allowed",
			env:  map[string]string{"APP_ENV": "staging"},
			want: "staging",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lookup := func(k string) (string, bool) {
				v, ok := tc.env[k]
				return v, ok
			}
			got, err := ValidateAppEnv(lookup)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (env=%q)", got)
				}
				for _, sub := range tc.contains {
					if !strings.Contains(err.Error(), sub) {
						t.Errorf("error %q missing %q", err.Error(), sub)
					}
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got (%q, %v), want (%q, nil)", got, err, tc.want)
			}
		})
	}
}

func TestVerifyDatabaseMarker(t *testing.T) {
	t.Parallel()
	composeURL := "postgres://cendekia:cendekia@localhost:5432/cendekia?sslmode=disable"
	otherLocalURL := "postgres://owner:owner@localhost:54321/t_123?sslmode=disable"
	stagingURL := "postgres://user:pass@ep-db.neon.tech/cendekia?sslmode=require"

	tests := []struct {
		name      string
		appEnv    string
		dbName    string
		dbURL     string
		marker    string
		found     bool
		wantErr   bool
		contains  []string
		forbidden []string
	}{
		{
			name:   "matching local",
			appEnv: "local", dbName: "cendekia", dbURL: composeURL, marker: "local", found: true,
		},
		{
			name:   "matching staging",
			appEnv: "staging", dbName: "cendekia", dbURL: stagingURL, marker: "staging", found: true,
		},
		{
			name:      "marked production refused without suggesting mark",
			appEnv:    "local",
			dbName:    "cendekia",
			dbURL:     composeURL,
			marker:    "production",
			found:     true,
			wantErr:   true,
			contains:  []string{"environment marker", "production", "local", "intended database"},
			forbidden: []string{"db:mark", "COMMENT ON DATABASE"},
		},
		{
			name:      "marked staging with local APP_ENV refused without suggesting mark",
			appEnv:    "local",
			dbName:    "cendekia",
			dbURL:     stagingURL,
			marker:    "staging",
			found:     true,
			wantErr:   true,
			contains:  []string{"environment marker", "staging", "local", "intended database"},
			forbidden: []string{"db:mark", "COMMENT ON DATABASE"},
		},
		{
			name:      "unmarked compose db suggests pnpm db:mark",
			appEnv:    "local",
			dbName:    "cendekia",
			dbURL:     composeURL,
			found:     false,
			wantErr:   true,
			contains:  []string{"environment marker", "confirm DATABASE_URL", "pnpm db:mark"},
			forbidden: []string{"COMMENT ON DATABASE"},
		},
		{
			name:      "unmarked other local db suggests COMMENT ON DATABASE",
			appEnv:    "local",
			dbName:    "t_123",
			dbURL:     otherLocalURL,
			found:     false,
			wantErr:   true,
			contains:  []string{"environment marker", "confirm DATABASE_URL", `COMMENT ON DATABASE "t_123" IS 'cendekia.environment=local'`},
			forbidden: []string{"db:mark"},
		},
		{
			name:      "unmarked staging db points to runbook",
			appEnv:    "staging",
			dbName:    "cendekia",
			dbURL:     stagingURL,
			found:     false,
			wantErr:   true,
			contains:  []string{"environment marker", "confirm DATABASE_URL", markingRunbookPath},
			forbidden: []string{"db:mark"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := verifyDatabaseMarker(tc.appEnv, tc.dbName, tc.dbURL, tc.marker, tc.found)
			if !tc.wantErr {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			msg := err.Error()
			for _, sub := range tc.contains {
				if !strings.Contains(msg, sub) {
					t.Errorf("error %q missing %q", msg, sub)
				}
			}
			for _, bad := range tc.forbidden {
				if strings.Contains(msg, bad) {
					t.Errorf("error %q must not contain %q", msg, bad)
				}
			}
		})
	}
}

func TestIsComposeDatabaseURL(t *testing.T) {
	t.Parallel()
	cases := []struct {
		url  string
		want bool
	}{
		{"postgres://cendekia:cendekia@localhost:5432/cendekia?sslmode=disable", true},
		{"postgres://cendekia:cendekia@127.0.0.1:5432/cendekia", true},
		{"postgres://cendekia:cendekia@db:5432/cendekia?sslmode=disable", true},
		{"postgres://cendekia:cendekia@localhost:5433/cendekia", false},
		{"postgres://owner:owner@localhost:5432/cendekia", false},
		{"postgres://cendekia:cendekia@localhost:5432/otherdb", false},
		{"postgres://cendekia:cendekia@ep-demo.neon.tech:5432/cendekia", false},
		{"://invalid", false},
	}
	for _, tc := range cases {
		if got := IsComposeDatabaseURL(tc.url); got != tc.want {
			t.Errorf("IsComposeDatabaseURL(%q) = %t, want %t", tc.url, got, tc.want)
		}
	}
}

func TestResolveDatabaseURLSingleAndMultiHost(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"single host sslmode=prefer allowed", "postgres://cendekia:cendekia@localhost:5432/cendekia?sslmode=prefer", false},
		{"single host sslmode=require allowed", "postgres://cendekia:cendekia@db.example:5432/cendekia?sslmode=require", false},
		{"comma hosts refused", "postgres://cendekia:cendekia@host1:5432,host2:5432/cendekia?sslmode=disable", true},
		{"different port fallback refused", "postgres://cendekia:cendekia@localhost:5432,localhost:5433/cendekia?sslmode=disable", true},
		{"query hosts refused", "postgres://cendekia:cendekia@localhost:5432/cendekia?host=host1,host2", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lookup := func(k string) (string, bool) {
				if k == "DATABASE_URL" {
					return tc.url, true
				}
				return "", false
			}
			got, err := ResolveDatabaseURL("local", lookup)
			if tc.wantErr {
				if err == nil || !strings.Contains(err.Error(), "multi-host") {
					t.Fatalf("expected multi-host refusal, got (%q, %v)", got, err)
				}
				return
			}
			if err != nil || got != tc.url {
				t.Fatalf("expected (%q, nil), got (%q, %v)", tc.url, got, err)
			}
		})
	}
}

func TestBuildSeedPlanDeterministic(t *testing.T) {
	t.Parallel()
	s, err := LoadScenario()
	if err != nil {
		t.Fatal(err)
	}
	p1, err := BuildSeedPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := BuildSeedPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(p1.Tenants) != 3 {
		t.Fatalf("got %d tenants, want 3", len(p1.Tenants))
	}
	for i := range p1.Tenants {
		if p1.Tenants[i].FoundationID != p2.Tenants[i].FoundationID {
			t.Fatalf("tenant %d foundation ID not deterministic", i)
		}
		if len(p1.Tenants[i].Units) != len(p2.Tenants[i].Units) {
			t.Fatalf("tenant %d unit count mismatch", i)
		}
		for j := range p1.Tenants[i].Units {
			u1, u2 := p1.Tenants[i].Units[j], p2.Tenants[i].Units[j]
			if u1.ID != u2.ID || !slices.Equal(u1.SavingsAccounts, u2.SavingsAccounts) {
				t.Fatalf("unit %s/%s not deterministic", p1.Tenants[i].ID, u1.Key)
			}
			for _, batch := range u1.OpeningDeposits {
				if len(batch.Lines) == 0 || len(batch.Lines) > maxDepositLines {
					t.Fatalf("unit %s/%s batch %s has %d lines", p1.Tenants[i].ID, u1.Key, batch.Key, len(batch.Lines))
				}
			}
		}
	}
	// Harapan Mandiri has finance=["fees"] without "savings".
	harapan := p1.Tenants[2].Units[0]
	if harapan.HasSavings || len(harapan.SavingsAccounts) != 0 || len(harapan.OpeningDeposits) != 0 {
		t.Fatalf("harapan-mandiri should have no savings accounts, got %+v", harapan)
	}
	if p1.Tenants[2].FoundationName != "SMP Harapan Mandiri" {
		t.Fatalf("standalone school org name = %q, want SMP Harapan Mandiri", p1.Tenants[2].FoundationName)
	}
}

func TestBuildSeedPlanMatchesWebDemo(t *testing.T) {
	t.Parallel()
	s, err := LoadScenario()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := BuildSeedPlan(s)
	if err != nil {
		t.Fatal(err)
	}

	type wantUnit struct {
		tenantID     string
		unitKey      string
		unitID       string
		firstStudent string
		firstName    string
		firstAcc     string
		accCount     int
		totalBal     value.Rupiah
	}
	wants := []wantUnit{
		{"bina-bangsa", "tk", "3ffc634c-3f88-42d8-8611-185d36fb6fcb", "e1aee7f6-a986-44fa-978a-e95944db56ea", "Hendra Nuraini", "7eeb2101-389c-4e8a-b428-18c25c68728e", 96, 7570000},
		{"bina-bangsa", "sd", "3b4f0b50-a912-4c7b-9a77-6eb8c164321e", "b615474c-d1f6-4c82-a010-e0af178e1213", "Raka Kusnadi", "8049279e-e003-47eb-86b5-774b67a392bd", 641, 50080000},
		{"bina-bangsa", "smp", "e4784504-30ae-4379-99b3-41c85b6c13e7", "a608fda7-6bda-4264-8aac-d774c6ebcf47", "Syifa Pratama", "6a6a66ce-8fbd-4f8b-a7d7-7a14af798f6f", 412, 33780000},
		{"bina-bangsa", "sma", "35f00904-cca5-41b6-839c-870f5998e9f2", "744424e4-fbe8-4d07-9beb-6040cbedde75", "Hafiz Hidayat", "8555f332-abec-413c-a75f-50ef5bb2423c", 358, 29985000},
		{"darul-hikam", "tk", "9ccbc0d0-10db-4d12-8a1c-a0a2e6372589", "63c612c1-f38b-4a7c-803b-938d8b6a468b", "Nabila Sobari", "94e3c6f2-a8f3-4935-b93e-4f5bc5c24f9c", 88, 7685000},
		{"darul-hikam", "mi", "0c75ceec-a252-4f4c-8ab3-34b56b910155", "ad365f7c-08ca-43c9-a1f9-fd4cb8900a40", "Rizky Ramadhan", "be14a951-f7a6-41da-8693-a009c2f80acc", 412, 31775000},
		{"darul-hikam", "mts", "b1c9b248-ff33-41a3-a95b-9ff76b85743f", "ecf31fad-5391-48e4-ad51-921624c246b2", "Annisa Ardiansyah", "e925435f-9029-48f6-9ef6-23182cc12938", 338, 28345000},
		{"harapan-mandiri", "smp", "33ebaf91-c446-44a3-846a-610bbe8382ef", "9f1cdfbc-34fc-416c-b5bc-8d70567479e7", "Alya Hidayat", "", 0, 0},
	}

	var gotIdx int
	for _, ts := range plan.Tenants {
		for _, u := range ts.Units {
			w := wants[gotIdx]
			gotIdx++
			if ts.ID != w.tenantID || u.Key != w.unitKey {
				t.Fatalf("unexpected unit order: got %s/%s, want %s/%s", ts.ID, u.Key, w.tenantID, w.unitKey)
			}
			if u.ID.String() != w.unitID {
				t.Errorf("%s/%s unit ID = %s, want %s", ts.ID, u.Key, u.ID, w.unitID)
			}
			if u.Students[0].ID.String() != w.firstStudent || u.Students[0].FullName != w.firstName {
				t.Errorf("%s/%s first student = (%s, %q), want (%s, %q)", ts.ID, u.Key, u.Students[0].ID, u.Students[0].FullName, w.firstStudent, w.firstName)
			}
			if len(u.SavingsAccounts) != w.accCount {
				t.Errorf("%s/%s account count = %d, want %d", ts.ID, u.Key, len(u.SavingsAccounts), w.accCount)
			}
			if w.accCount > 0 && u.SavingsAccounts[0].AccountID.String() != w.firstAcc {
				t.Errorf("%s/%s first account = %s, want %s", ts.ID, u.Key, u.SavingsAccounts[0].AccountID, w.firstAcc)
			}
			var sum value.Rupiah
			for _, b := range u.OpeningDeposits {
				for _, l := range b.Lines {
					sum += l.Amount
				}
			}
			if sum != w.totalBal {
				t.Errorf("%s/%s total opening balance = %d, want %d", ts.ID, u.Key, sum, w.totalBal)
			}
		}
	}
	if gotIdx != len(wants) {
		t.Fatalf("checked %d units, want %d", gotIdx, len(wants))
	}
}

type fakeOrgConsole struct {
	foundations  map[value.ID]org.Foundation
	institutions map[value.ID]org.Institution
	units        map[value.ID]org.Unit
	actors       []tenancy.Actor
}

func newFakeOrgConsole() *fakeOrgConsole {
	return &fakeOrgConsole{
		foundations:  map[value.ID]org.Foundation{},
		institutions: map[value.ID]org.Institution{},
		units:        map[value.ID]org.Unit{},
	}
}

func (f *fakeOrgConsole) recordScope(ctx context.Context) error {
	if !tenancy.IsConsole(ctx) {
		return errors.New("missing console scope")
	}
	a, ok := tenancy.ActorFrom(ctx)
	if !ok || a.Kind != tenancy.ActorSystem || a.Subject != seederSubject {
		return errors.New("missing system seeder actor")
	}
	f.actors = append(f.actors, a)
	return nil
}

func (f *fakeOrgConsole) EnsureFoundation(ctx context.Context, id value.ID, name string) (org.Foundation, bool, error) {
	if err := f.recordScope(ctx); err != nil {
		return org.Foundation{}, false, err
	}
	if got, ok := f.foundations[id]; ok {
		return got, false, nil
	}
	out := org.Foundation{ID: id, Name: name}
	f.foundations[id] = out
	return out, true, nil
}

func (f *fakeOrgConsole) EnsureInstitution(ctx context.Context, id, foundationID value.ID, name string) (org.Institution, bool, error) {
	if err := f.recordScope(ctx); err != nil {
		return org.Institution{}, false, err
	}
	if got, ok := f.institutions[id]; ok {
		return got, false, nil
	}
	out := org.Institution{ID: id, FoundationID: foundationID, Name: name}
	f.institutions[id] = out
	return out, true, nil
}

func (f *fakeOrgConsole) EnsureUnit(ctx context.Context, in org.CreateUnitInput) (org.Unit, bool, error) {
	if err := f.recordScope(ctx); err != nil {
		return org.Unit{}, false, err
	}
	if got, ok := f.units[in.ID]; ok {
		return got, false, nil
	}
	out := org.Unit{ID: in.ID, InstitutionID: in.InstitutionID, Name: in.Name, Level: in.Level, NPSN: in.NPSN}
	f.units[in.ID] = out
	return out, true, nil
}

type fakeFinanceService struct {
	accounts map[value.ID]map[value.ID]finance.Balance // unit -> accountID -> Balance
	keys     map[value.ID]map[string]value.ID          // unit -> key -> batchID
	writes   int
}

func newFakeFinanceService() *fakeFinanceService {
	return &fakeFinanceService{
		accounts: map[value.ID]map[value.ID]finance.Balance{},
		keys:     map[value.ID]map[string]value.ID{},
	}
}

func (f *fakeFinanceService) SavingsBalance(ctx context.Context, account value.ID) (finance.Balance, error) {
	s, ok := tenancy.From(ctx)
	if !ok {
		return finance.Balance{}, errors.New("missing tenant scope")
	}
	return f.accounts[s.Unit][account], nil
}

func (f *fakeFinanceService) SavingsAccountOf(context.Context, value.ID) (finance.SavingsAccountInfo, error) {
	return finance.SavingsAccountInfo{}, errors.New("not used by the seeder")
}

func (*fakeFinanceService) BusinessDay(context.Context) (finance.BusinessDay, error) {
	return finance.BusinessDay{}, errors.New("not used by the seeder")
}

func (*fakeFinanceService) RegionalClearance(context.Context, value.ID, value.Date) (value.ID, error) {
	return value.ID{}, errors.New("not used by the seeder")
}

func (*fakeFinanceService) SavingsCleared(context.Context, value.ID) (bool, error) {
	return false, errors.New("not used by the seeder")
}

func (f *fakeFinanceService) EnsureSavingsAccounts(ctx context.Context, accounts []finance.EnsureSavingsAccountInput) (int, error) {
	s, ok := tenancy.From(ctx)
	if !ok || !s.Write {
		return 0, errors.New("missing writable tenant scope")
	}
	if f.accounts[s.Unit] == nil {
		f.accounts[s.Unit] = map[value.ID]finance.Balance{}
	}
	created := 0
	for _, a := range accounts {
		if _, exists := f.accounts[s.Unit][a.AccountID]; exists {
			continue
		}
		f.accounts[s.Unit][a.AccountID] = finance.Balance{AccountID: a.AccountID, StudentID: a.StudentID}
		created++
		f.writes++
	}
	return created, nil
}

func (f *fakeFinanceService) RecordCollectiveDeposit(ctx context.Context, in finance.CollectiveDepositInput) (finance.DepositReceipt, error) {
	s, ok := tenancy.From(ctx)
	if !ok || !s.Write {
		return finance.DepositReceipt{}, errors.New("missing writable tenant scope")
	}
	if f.keys[s.Unit] == nil {
		f.keys[s.Unit] = map[string]value.ID{}
	}
	if b, seen := f.keys[s.Unit][in.Key]; seen {
		return finance.DepositReceipt{BatchID: b, Count: len(in.Lines)}, nil
	}
	var total value.Rupiah
	for _, l := range in.Lines {
		acc := f.accounts[s.Unit][l.AccountID]
		acc.Amount += l.Amount
		f.accounts[s.Unit][l.AccountID] = acc
		total += l.Amount
		f.writes++
	}
	b := value.NewID()
	f.keys[s.Unit][in.Key] = b
	return finance.DepositReceipt{BatchID: b, Total: total, Count: len(in.Lines)}, nil
}

func TestSeedDatabaseIdempotentWithFakes(t *testing.T) {
	t.Parallel()
	s, err := LoadScenario()
	if err != nil {
		t.Fatal(err)
	}
	plan, err := BuildSeedPlan(s)
	if err != nil {
		t.Fatal(err)
	}
	orgFake := newFakeOrgConsole()
	finFake := newFakeFinanceService()

	if err := SeedDatabase(context.Background(), orgFake, finFake, plan, nil); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	if len(orgFake.foundations) != 3 || len(orgFake.institutions) != 3 || len(orgFake.units) != 8 {
		t.Fatalf("unexpected org counts: foundations=%d institutions=%d units=%d",
			len(orgFake.foundations), len(orgFake.institutions), len(orgFake.units))
	}
	writesAfterFirst := finFake.writes
	if writesAfterFirst == 0 {
		t.Fatal("expected finance writes on first run")
	}

	if err := SeedDatabase(context.Background(), orgFake, finFake, plan, nil); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if finFake.writes != writesAfterFirst {
		t.Fatalf("second seed wrote %d additional changes, want 0", finFake.writes-writesAfterFirst)
	}
}

func (*fakeFinanceService) SeedRegionalCheck(context.Context, value.ID) error { return nil }
