package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type CardRepository interface {
	Issue(context.Context, value.ID, string) (domain.IssuedCard, error)
	Block(context.Context, value.ID, int32, string) (domain.IssuedCard, error)
	ActiveCodes(context.Context, []value.ID) (map[value.ID]string, error)
}

type Documents struct {
	Statements StatementStore
	Cards      CardRepository
	Reads      *AccountReads
	Org        org.Service
	Classes    roster.ClassNames
}

func (d *Documents) allow(ctx context.Context, permission string, target access.Target) error {
	err := d.Reads.Access.Can(ctx, permission, target)
	switch {
	case errors.Is(err, access.ErrForbidden):
		return domain.ErrAccountForbidden
	case errors.Is(err, access.ErrNotFound):
		return domain.ErrAccountNotFound
	}
	return err
}

func (d *Documents) Issue(ctx context.Context, id value.ID, key string) (domain.IssuedCard, error) {
	if err := d.allow(ctx, "finance.savings_card.create", access.Target{}); err != nil {
		return domain.IssuedCard{}, err
	}
	return d.Cards.Issue(ctx, id, key)
}

func (d *Documents) Block(ctx context.Context, id value.ID, version int32, reason string) (domain.IssuedCard, error) {
	if err := d.allow(ctx, "finance.savings_card.block", access.Target{}); err != nil {
		return domain.IssuedCard{}, err
	}
	return d.Cards.Block(ctx, id, version, reason)
}

func (d *Documents) Sheet(ctx context.Context, class value.ID) ([]byte, error) {
	const permission = "finance.card.read"
	if err := d.allow(ctx, permission, access.Target{ClassGroupID: &class}); err != nil {
		return nil, err
	}
	scope, _ := tenancy.From(ctx)
	unit, err := d.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return nil, err
	}
	name, err := d.Classes.ClassName(ctx, class)
	if errors.Is(err, roster.ErrNotFound) {
		return nil, domain.ErrAccountNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := d.Reads.Visible(ctx, AccountFilter{Class: class}, permission)
	if err != nil {
		return nil, err
	}
	ids := make([]value.ID, 0, len(rows))
	for _, a := range rows {
		if a.CardStatus == "active" {
			ids = append(ids, a.CardID)
		}
	}
	codes, err := d.Cards.ActiveCodes(ctx, ids)
	if err != nil {
		return nil, err
	}
	items := make([]PrintedCard, 0, len(codes))
	read := audit.Read{Operation: "getSavingsCardSheet", Purpose: "print", TargetType: "finance.savings_card"}
	for _, a := range rows {
		if code, ok := codes[a.CardID]; ok {
			items = append(items, PrintedCard{Name: a.Name, Code: code})
			read.TargetIDs = append(read.TargetIDs, a.CardID)
			read.TargetCount++
		}
	}
	if err := d.Reads.Audit.RecordRead(ctx, read); err != nil {
		return nil, err
	}
	return cardSheet(unit.Name, name, items), nil
}
