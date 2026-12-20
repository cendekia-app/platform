package importer

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// Completeness exposes counts only, including to authorised console calls.
type Completeness struct {
	StudentsSubmitted, StudentsRecorded       int32
	ClassGroupsSubmitted, ClassGroupsRecorded int32
}

type Service interface {
	Completeness(ctx context.Context, unit org.UnitID) (Completeness, error)
}
