package org

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Console is the organisation console interface used by trusted internal callers
// (such as the demo seeder) running under console scope.
type Console interface {
	EnsureFoundation(ctx context.Context, id value.ID, name string) (Foundation, bool, error)
	EnsureInstitution(ctx context.Context, id, foundationID value.ID, name string) (Institution, bool, error)
	EnsureUnit(ctx context.Context, in CreateUnitInput) (Unit, bool, error)
}

// Foundation is a yayasan (top-level legal organisation).
type Foundation struct {
	ID   value.ID
	Name string
}

// Institution is a lembaga inside a foundation.
type Institution struct {
	ID           value.ID
	FoundationID value.ID
	Name         string
}

// CreateUnitInput describes a unit to create idempotently.
type CreateUnitInput struct {
	ID            value.ID
	InstitutionID value.ID
	Name          string
	Level         string
	NPSN          string
}

// Unit is a satuan pendidikan (tenant) inside an institution.
type Unit struct {
	ID            value.ID
	InstitutionID value.ID
	Name          string
	Level         string
	NPSN          string
}
