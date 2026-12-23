//go:build integration

package postgres_test

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestIssueReplaceBlock(t *testing.T) {
	t.Parallel()
	ctx, r, _, owner, ids := setup(t, 2)
	s := postgres.CardStore{Repo: r, Audit: cashAudit{}}
	first, err := s.Issue(ctx, ids[0], "one")
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.Issue(ctx, ids[0], "one")
	if err != nil || again.ID != first.ID || !again.Replayed {
		t.Fatal("retry", err)
	}
	if _, err := s.Issue(ctx, ids[1], "one"); !errors.Is(err, domain.ErrIdempotencyKeyReused) {
		t.Fatal(err)
	}
	bad := s
	bad.Audit = cashAudit{err: errors.New("audit unavailable")}
	if _, err := bad.Issue(ctx, ids[0], "two"); err == nil {
		t.Fatal("missing audit")
	}
	second, err := s.Issue(ctx, ids[0], "two")
	if err != nil || second.Code == first.Code {
		t.Fatal("replacement", err)
	}
	var active, replaced int
	if err := owner.QueryRow(ctx, "SELECT count(*) FILTER (WHERE status='active'),count(*) FILTER (WHERE blocked_reason='replaced') FROM finance.savings_card").Scan(&active, &replaced); err != nil || active != 1 || replaced != 1 {
		t.Fatal(active, replaced, err)
	}
	other := tenancy.With(ctx, tenancy.Scope{Unit: value.NewID(), Write: true})
	if _, err := s.Block(other, second.ID, 1, "lost"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Fatal(err)
	}
	if _, err := s.Block(ctx, second.ID, 2, "lost"); !errors.Is(err, domain.ErrStaleVersion) {
		t.Fatal(err)
	}
	blocked, err := s.Block(ctx, second.ID, 1, "lost")
	if err != nil || blocked.BlockedAt == nil || blocked.Version != 2 {
		t.Fatal(err)
	}
	f := &desk{directory: &directory{staff: value.NewID(), class: value.NewID()}, enabled: true}
	store := postgres.PendingStore{ReceiptNames: receiptNames, Repo: r, Directory: f, Numbers: f, Cards: r, Flags: f}
	d := domain.Submission{CollectiveDeposit: deposit("blocked", ids[:1]), Teller: true, Card: &second.ID}
	d.Lines[0].Amount = 10000
	if _, err := store.Submit(ctx, d); !errors.Is(err, domain.ErrCardBlocked) {
		t.Fatal(err)
	}
	d.Card = nil
	if _, err := store.Submit(ctx, d); err != nil {
		t.Fatal(err)
	}
}

func TestCardFoundationScope(t *testing.T) {
	t.Parallel()
	ctx, r, _, owner, ids := setup(t, 1)
	unit, _ := tenancy.From(ctx)
	s := postgres.CardStore{Repo: r, Audit: cashAudit{}}
	foundation := tenancy.With(ctx, tenancy.Scope{Foundation: value.NewID(), Units: []value.ID{value.NewID(), unit.Unit}})
	if _, err := s.Issue(foundation, ids[0], "foreign"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("foundation issue: %v", err)
	}
	var n int
	if err := owner.QueryRow(ctx, "SELECT count(*) FROM finance.savings_card").Scan(&n); err != nil || n != 0 {
		t.Fatalf("foundation wrote cards: %d, %v", n, err)
	}
	card, err := s.Issue(ctx, ids[0], "own")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Block(foundation, card.ID, 1, "lost"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("foundation block: %v", err)
	}
	if err := owner.QueryRow(ctx, "SELECT count(*) FROM finance.savings_card WHERE status='active'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("foundation changed card: %d, %v", n, err)
	}
}
