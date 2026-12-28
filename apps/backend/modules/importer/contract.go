package importer

import (
	"context"
	"io"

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

// Objects reads and removes only verified importer.import objects returned by document.
type Objects interface {
	OpenImport(context.Context, string) (io.ReadCloser, error)
	DeleteImport(context.Context, string) error
}
