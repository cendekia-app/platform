//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

const limitKey = "finance.withdrawal_max_amount"

func policies(t *testing.T, fail error) (env, *application.Policies) {
	t.Helper()
	e := setup(t)
	store := postgres.NewPolicies(e.pool, func(context.Context, pgx.Tx, string, domain.Change) error { return fail })
	no := true
	return e, application.NewPolicies(store, value.SystemClock{}, []domain.PolicyDef{{
		Key: limitKey, Module: "finance", Type: domain.TypeAmountLimit, Default: domain.Value{NoLimit: &no},
		MinAmount: 1, MaxAmount: 100_000_000, NoLimitOK: true, Money: true,
	}})
}

func proposal(key string, amount value.Rupiah, on value.Date) application.Proposal {
	return application.Proposal{Key: limitKey, Value: domain.Value{Amount: &amount}, EffectiveFrom: on, Reason: "Keputusan rapat",
		Submission: application.Submission{Key: key, Digest: [32]byte{byte(amount)}}}
}

// Spec 0010 AC-007 and AC-011: one of two simultaneous proposals wins, and another unit sees nothing.
func TestPolicyProposalsRaceAndStayInTheirUnit(t *testing.T) {
	t.Parallel()
	_, p := policies(t, nil)
	ctx, other := unitCtx(t.Context()), unitCtx(t.Context())
	today := value.Today(value.SystemClock{})

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Go(func() { _, errs[i] = p.Propose(ctx, proposal(string(rune('a'+i)), value.Rupiah(100+i), today)) })
	}
	wg.Wait()
	if (errs[0] == nil) == (errs[1] == nil) || !errors.Is(errors.Join(errs...), domain.ErrChangePending) {
		t.Fatalf("two proposals: %v", errs)
	}

	rows, err := p.Store.Changes(other, application.ChangeFilter{Limit: 10})
	if err != nil || len(rows) != 0 {
		t.Fatalf("another unit reads %v %v", rows, err)
	}
	mine, err := p.Store.Changes(ctx, application.ChangeFilter{Limit: 10})
	if err != nil || len(mine) != 1 {
		t.Fatalf("own changes %v %v", mine, err)
	}
	if _, err := p.Decide(other, mine[0].ID, domain.Approve, nil); !errors.Is(err, domain.ErrChangeNotFound) {
		t.Fatalf("decide across units: %v", err)
	}
}

// Spec 0010 AC-009: a failed audit leaves no change behind.
func TestPolicyChangeRollsBackWithItsAudit(t *testing.T) {
	t.Parallel()
	_, p := policies(t, errors.New("audit down"))
	ctx := unitCtx(t.Context())
	if _, err := p.Propose(ctx, proposal("a", 100, value.Today(value.SystemClock{}))); err == nil {
		t.Fatal("proposal stored without audit")
	}
	rows, err := p.Store.Changes(ctx, application.ChangeFilter{Limit: 10})
	if err != nil || len(rows) != 0 {
		t.Fatalf("left behind %v %v", rows, err)
	}
}

// Spec 0010 AC-002 and AC-021: values follow their dates, and a read with 1,000 changes of history stays under 5 ms.
func TestPolicyValuesByDateStayFast(t *testing.T) {
	e, p := policies(t, nil)
	ctx := unitCtx(t.Context())
	scope, _ := tenancy.From(ctx)
	if _, err := e.owner.Exec(ctx, `INSERT INTO setting.policy_change
		(id, unit_id, key, value, effective_from, status, reason, proposed_by)
		SELECT gen_random_uuid(), $1, $2, jsonb_build_object('amount', i), date '2020-01-01' + i, 'approved', 'riwayat', 'x'
		FROM generate_series(1, 1000) i`, scope.Unit, limitKey); err != nil {
		t.Fatal(err)
	}
	for day, want := range map[string]value.Rupiah{"2020-01-02": 1, "2020-01-11": 10, "2030-01-01": 1000} {
		_, v, err := p.Value(ctx, limitKey, date(t, day))
		if err != nil || v.Amount == nil || *v.Amount != want {
			t.Fatalf("%s: %+v %v", day, v, err)
		}
	}
	if _, v, err := p.Value(ctx, limitKey, date(t, "2019-12-31")); err != nil || v.NoLimit == nil {
		t.Fatalf("before the first change: %+v %v", v, err)
	}
	took := make([]time.Duration, 1000)
	for i := range took {
		start := time.Now()
		if _, _, err := p.Value(ctx, limitKey, date(t, "2021-06-01")); err != nil {
			t.Fatal(err)
		}
		took[i] = time.Since(start)
	}
	slices.Sort(took)
	p95 := took[949]
	t.Logf("p95 %s", p95)
	if p95 > 5*time.Millisecond {
		t.Errorf("p95 %s, want at most 5ms", p95)
	}
}

func TestPolicyReadOnlyAndReplay(t *testing.T) {
	_, p := policies(t, nil)
	ctx := unitCtx(t.Context())
	scope, _ := tenancy.From(ctx)
	scope.Subject = "principal"
	checker := tenancy.With(ctx, scope)
	scope.Write = false
	reader := tenancy.With(ctx, scope)
	day := value.Today(p.Clock)
	first, err := p.Propose(ctx, proposal("first", 10000, day))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Decide(checker, first.ID, domain.Approve, nil); err != nil {
		t.Fatal(err)
	}
	second := proposal("second", 20000, day)
	if _, err = p.Propose(ctx, second); err != nil {
		t.Fatal(err)
	}
	replay, err := p.Propose(ctx, second)
	if err != nil {
		t.Fatal(err)
	}
	if replay.Previous.NoLimit != nil || replay.Previous.Amount == nil || *replay.Previous.Amount != 10000 {
		t.Errorf("replayed previous value %+v", replay.Previous)
	}
	if _, v, err := p.Value(reader, limitKey, day); err != nil || v.Amount == nil || *v.Amount != 10000 {
		t.Errorf("reader value %+v %v", v, err)
	}
	if rows, err := p.List(reader, "", "", "", 10); err != nil || len(rows) != 1 || rows[0].Current == nil || rows[0].Pending == nil {
		t.Errorf("overview %+v %v", rows, err)
	}
	if rows, err := p.Store.Changes(reader, application.ChangeFilter{Limit: 10}); err != nil || len(rows) != 2 {
		t.Errorf("history %+v %v", rows, err)
	}
	if _, err := p.Store.Change(reader, first.ID); err != nil {
		t.Error(err)
	}
	foundation := tenancy.With(ctx, tenancy.Scope{Subject: "board", Units: []value.ID{scope.Unit, value.NewID()}})
	if _, err := p.List(foundation, "", "", "", 10); err == nil {
		t.Error("overview without a selected unit succeeded")
	}
	if _, err := p.Decide(reader, replay.ID, domain.Approve, nil); err == nil {
		t.Error("read-only approval succeeded")
	}
	if _, err := p.Propose(checker, second); !errors.Is(err, domain.ErrKeyReused) {
		t.Errorf("another subject replayed: %v", err)
	}
}

func TestPolicyDefaultIsPrivate(t *testing.T) {
	_, p := policies(t, nil)
	ctx := unitCtx(t.Context())
	day := value.Today(p.Clock)
	_, v, err := p.Value(ctx, limitKey, day)
	if err != nil {
		t.Fatal(err)
	}
	*v.NoLimit = false
	d, _ := p.Def(limitKey)
	if !*d.Default.NoLimit {
		t.Error("value aliases the registry")
	}
	rows, err := p.List(ctx, "", "", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	*rows[0].Def.Default.NoLimit = false
	d, _ = p.Def(limitKey)
	if !*d.Default.NoLimit {
		t.Error("list aliases the registry")
	}
}

func TestPolicyExpiredSubmission(t *testing.T) {
	e, p := policies(t, nil)
	ctx := unitCtx(t.Context())
	day := value.Today(p.Clock)
	first, err := p.Propose(ctx, proposal("reuse", 1000, day))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Decide(ctx, first.ID, domain.Withdraw, nil); err != nil {
		t.Fatal(err)
	}
	if _, err = e.owner.Exec(ctx, "UPDATE setting.idempotency SET created_at=now()-interval '8 days'"); err != nil {
		t.Fatal(err)
	}
	next, err := p.Propose(ctx, proposal("reuse", 2000, day))
	if err != nil || next.ID == first.ID {
		t.Fatalf("expired submission: %v %v", next.ID, err)
	}
}

func TestPolicyReplayKeepsOtherUnitDefaults(t *testing.T) {
	_, p := policies(t, nil)
	ctx, other := unitCtx(t.Context()), unitCtx(t.Context())
	scope, _ := tenancy.From(ctx)
	scope.Subject = "checker"
	checker := tenancy.With(ctx, scope)
	day := value.Today(p.Clock)
	const key = "finance.collection_channels"
	defaults := []string{"collective"}
	defs := []domain.PolicyDef{{Key: key, Module: "finance", Type: domain.TypeChoices, Options: []string{"collective", "teller"}, Default: domain.Value{Choices: &defaults}, MinItems: 1, MaxItems: 2, Money: true}}
	p = application.NewPolicies(p.Store, p.Clock, defs)
	defaults[0] = "changed"
	defs[0].Options[0] = "changed"
	first := proposal("first", 1, day)
	first.Key = key
	first.Value = domain.Value{Choices: &[]string{"teller"}}
	c, err := p.Propose(ctx, first)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Decide(checker, c.ID, domain.Approve, nil); err != nil {
		t.Fatal(err)
	}
	second := first
	second.Submission.Key = "second"
	second.Value = domain.Value{Choices: &[]string{"collective", "teller"}}
	for range 2 {
		if _, err = p.Propose(ctx, second); err != nil {
			t.Fatal(err)
		}
		_, v, err := p.Value(other, key, day)
		if err != nil || v.Choices == nil || !slices.Equal(*v.Choices, []string{"collective"}) {
			t.Fatalf("other unit choices %+v %v", v, err)
		}
	}
	d, _ := p.Def(key)
	d.Options[0] = "changed"
	(*d.Default.Choices)[0] = "changed"
	d, _ = p.Def(key)
	if d.Options[0] != "collective" || (*d.Default.Choices)[0] != "collective" {
		t.Error("definition aliases registered slices")
	}
}
