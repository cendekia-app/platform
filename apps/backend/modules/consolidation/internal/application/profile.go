package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// ProfileView is the profile and the day it is read, which tells whose term ends.
type ProfileView struct {
	d.Profile
	Today value.Date
}

// Profile reads what the office wrote about its foundation.
func (g *Governance) Profile(ctx context.Context) (ProfileView, error) {
	me, err := g.office(ctx)
	out := ProfileView{Today: me.Today}
	if err != nil {
		return out, err
	}
	err = g.Records.Profiles(ctx, false, func(tx Profiles) (err error) {
		out.Profile, err = tx.Profile(ctx)
		return err
	})
	return out, err
}

// SaveProfile replaces the profile.
func (g *Governance) SaveProfile(ctx context.Context, read int32, p d.Profile) (ProfileView, error) {
	me, err := g.office(ctx)
	out := ProfileView{Today: me.Today}
	if err != nil {
		return out, err
	}
	if out.Profile, err = p.Clean(); err != nil {
		return out, err
	}
	err = g.Records.Profiles(ctx, true, func(tx Profiles) error {
		now, err := tx.Profile(ctx)
		if err != nil {
			return err
		}
		// A profile nobody wrote is read as version 1, because a version starts at 1 for the client.
		if err := atVersion(max(1, now.Version), read); err != nil {
			return err
		}
		out.Version = max(1, now.Version) + 1
		if err := tx.SaveProfile(ctx, out.Profile); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "consolidation.profile.save", Target: "consolidation.profile", ID: me.Unit, Fields: map[string]any{"members": len(out.Members)}})
	})
	return out, err
}
