package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// SharedForm is the form of an opened wave that the schools of a foundation may start from (0059/FR-008). An opened wave keeps its
// form, so the office only points at the wave.
type SharedForm struct {
	NextWave
	Shared bool
}

// takesPart reports whether a school takes part in central admissions.
func (c *Central) takesPart(ctx context.Context, unit value.ID) (bool, error) {
	err := c.Office.School.Central(ctx, unit)
	if errors.Is(err, d.ErrCentralOff) {
		return false, nil
	}
	return err == nil, err
}

// taking lists the other schools of the foundation that take part.
func (c *Central) taking(ctx context.Context) ([]Peer, error) {
	peers, err := c.Foundation.Beside(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Peer, 0, len(peers))
	for _, p := range peers {
		on, err := c.takesPart(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		if on {
			out = append(out, p)
		}
	}
	return out, nil
}

// sharedIn lists the waves whose form these units share. Only an office shares any.
func (c *Central) sharedIn(ctx context.Context, units []Peer) ([]value.ID, error) {
	var out []value.ID
	for _, u := range units {
		if err := c.Store.Onward(inSchool(ctx, u.ID), false, func(q OnwardSession) error {
			ids, err := q.SharedForms(ctx)
			out = append(out, ids...)
			return err
		}); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// offers returns the schools whose waves count, the waves whose form is shared, and whether this unit is the office that shares them.
func (c *Central) offers(ctx context.Context) ([]Peer, []value.ID, bool, error) {
	unit, err := unitOf(ctx)
	if err != nil {
		return nil, nil, false, err
	}
	if on, err := c.takesPart(ctx, unit); err != nil || !on {
		return nil, nil, false, err
	}
	office, err := c.Foundation.IsOffice(ctx)
	if err != nil {
		return nil, nil, false, err
	}
	peers, err := c.taking(ctx)
	if err != nil {
		return nil, nil, false, err
	}
	keepers := peers
	if office {
		keepers = []Peer{{ID: unit}}
	}
	shared, err := c.sharedIn(ctx, keepers)
	return peers, shared, office, err
}

// Forms lists for a school what the office shares. For the office it lists every form it can share, and says which ones it does.
func (c *Central) Forms(ctx context.Context) ([]SharedForm, error) {
	out := []SharedForm{}
	peers, shared, office, err := c.offers(ctx)
	if err != nil || len(shared) == 0 && !office {
		return out, err
	}
	since := c.Office.today().AddDays(-overviewDays)
	for _, p := range peers {
		waves, err := c.intakes(ctx, p.ID, value.ID{})
		if err != nil {
			return nil, err
		}
		for _, i := range waves {
			is := slices.Contains(shared, i.ID)
			if is || office && i.Status != d.IntakeDraft && !i.EndsOn.Before(since) {
				out = append(out, SharedForm{NextWave{p, i}, is})
			}
		}
	}
	return out, nil
}

// Share offers the form of an opened wave to the schools of the foundation, or takes the offer back. A form a school already started
// from stays as it is.
func (c *Central) Share(ctx context.Context, school, intake value.ID, shared bool) ([]SharedForm, error) {
	if err := c.office(ctx); err != nil {
		return nil, err
	}
	by, err := c.Office.School.Staff(ctx)
	if err != nil {
		return nil, err
	}
	forms, err := c.Forms(ctx)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(forms, func(f SharedForm) bool { return f.School.ID == school && f.Intake.ID == intake })
	if at < 0 {
		return nil, d.ErrNotFound
	}
	if forms[at].Shared == shared {
		return forms, nil
	}
	forms[at].Shared = shared
	return forms, c.Store.Onward(ctx, true, func(q OnwardSession) error {
		if err := q.ShareForm(ctx, school, intake, by, shared); err != nil {
			return err
		}
		return q.Record(ctx, Change{Action: "admission.central_page.update", Target: "admission.shared_form", ID: intake, Fields: map[string]any{"schoolId": school, "shared": shared}})
	})
}
