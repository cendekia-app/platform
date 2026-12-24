package application

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// DayRange is a run of days, both ends included.
type DayRange struct{ From, To value.Date }
