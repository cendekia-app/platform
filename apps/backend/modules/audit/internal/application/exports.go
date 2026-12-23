package application

import (
	"context"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Export struct {
	ID                   value.ID
	From, To             value.Date
	Action, Subject, URL string
	Created              time.Time
	Done                 bool
}

var ErrUnknownExport = errors.New("unknown export")
var ErrExportKey = errors.New("export key already used")

type Exports interface {
	Queue(context.Context, string, Export) (Export, error)
	Lookup(context.Context, value.ID) (Export, error)
}
