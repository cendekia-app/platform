package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// ChildDay is the accepted mark of one child on one school day.
type ChildDay struct {
	On     value.Date
	Status string
	Late   bool
}
