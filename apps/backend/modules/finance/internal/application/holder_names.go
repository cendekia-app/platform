package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// holderNames looks up the staff behind one authorized page of cash rows, once per person. A name that cannot be
// read stays empty: the amount matters more than the label, so the list still loads.
type holderNames struct {
	people people.Service
	known  map[value.ID]string
}

func (n *holderNames) of(ctx context.Context, staff *value.ID) string {
	if n.people == nil || staff == nil {
		return ""
	}
	name, ok := n.known[*staff]
	if ok {
		return name
	}
	// The date only selects positions, which no caller reads.
	if info, err := n.people.Staff(ctx, *staff, value.Date{}); err == nil {
		name = info.FullName
	}
	if n.known == nil {
		n.known = make(map[value.ID]string)
	}
	n.known[*staff] = name
	return name
}
