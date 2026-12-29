package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type Usage struct {
	Clock value.Clock
	Roles interface {
		MembersWithRole(context.Context, string) ([]value.ID, error)
	}
	Roster   roster.Homerooms
	Settings interface {
		Policy(context.Context, string, value.Date, any) error
	}
	Store interface {
		RefreshUsage(context.Context, value.Date, time.Time, []value.ID, func(context.Context, []value.Date) ([]value.ID, error)) error
	}
}

func (u Usage) Run(ctx context.Context, units []entitlement.ActiveUnit) error {
	now := u.Clock.Now()
	today := value.DayOf(now)
	monday := today.AddDays(-(int(today.Weekday()) + 6) % 7)
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	var failures []error
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit.Unit, Foundation: unit.Foundation, Subject: event.RelaySubject, Write: true})
		treasurers, err := u.Roles.MembersWithRole(scoped, "treasurer")
		if err != nil {
			failures = append(failures, fmt.Errorf("read treasurers for unit %s: %w", unit.Unit, err))
			continue
		}
		for _, week := range []value.Date{monday.AddDays(-7), monday} {
			if err := u.Store.RefreshUsage(scoped, week, now, treasurers, u.teachers); err != nil {
				failures = append(failures, fmt.Errorf("measure unit %s week %s: %w", unit.Unit, week, err))
			}
		}
	}
	return errors.Join(failures...)
}

func (u Usage) teachers(ctx context.Context, days []value.Date) ([]value.ID, error) {
	var collective []value.Date
	for _, day := range days {
		var channels []string
		if err := u.Settings.Policy(ctx, "finance.collection_channels", day, &channels); err != nil {
			return nil, fmt.Errorf("read collection channels: %w", err)
		}
		if slices.Contains(channels, "collective") {
			collective = append(collective, day)
		}
	}
	if len(collective) == 0 {
		return nil, nil
	}
	return u.Roster.HomeroomsOn(ctx, collective)
}
