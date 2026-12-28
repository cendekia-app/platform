package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// The ceilings of BR-003.
const (
	MostPerPupil value.Rupiah = 10_000_000
	MostPerUnit  value.Rupiah = 1_000_000_000 - 1
)

// Purse is what a pupil has and may use on a day. A limit that is nil is not set.
type Purse struct {
	Balance, Spent value.Rupiah
	School, Own    *value.Rupiah
	OwnBy          string // guardian or school, who set Own
}

// Limit is the lower of the two limits.
func (p Purse) Limit() *value.Rupiah {
	if p.School == nil || p.Own != nil && *p.Own < *p.School {
		return p.Own
	}
	return p.School
}

// Allows reports whether the limit leaves room for an amount. What does not count always fits.
func (p Purse) Allows(counted value.Rupiah) bool {
	limit := p.Limit()
	return counted == 0 || limit == nil || p.Spent+counted <= *limit
}

// Spendable is what the pupil can use now for things that count.
func (p Purse) Spendable() value.Rupiah {
	left := p.Balance
	if limit := p.Limit(); limit != nil {
		left = min(left, *limit-p.Spent)
	}
	return max(left, 0)
}
