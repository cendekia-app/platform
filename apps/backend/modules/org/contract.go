package org

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type (
	UnitID        = value.ID
	FoundationID  = value.ID
	InstitutionID = value.ID
)

type UnitInfo struct {
	ID            UnitID
	InstitutionID InstitutionID
	FoundationID  FoundationID
	Name          string
	Level         string // jenjang code, e.g. "mts"
	NPSN, NSM     string // empty when absent
	TimeZone      string // IANA name
}

type Official struct {
	Position        string // "principal", "treasurer"
	Name            string
	IdentifierKind  string // "nip", "nuptk", "niy" or empty
	IdentifierValue string
}

type Letterhead struct {
	FoundationName                 string
	Unit                           UnitInfo
	AddressLines                   []string // street; village, district; regency, province postal code
	Phone, Email, Website, Tagline string
	LogoKey                        string     // object storage key, empty when no logo
	LogoType                       string     // "image/png" or "image/jpeg"
	Officials                      []Official // in effect on the requested date, ordered by position
}

type FoundationContacts struct {
	ContactEmail string
}

var ErrNotFound = errors.New("org: not found") // unknown, or not readable in the caller's scope

type Service interface {
	Unit(ctx context.Context, id UnitID) (UnitInfo, error)
	Units(ctx context.Context, ids []UnitID) ([]UnitInfo, error)                        // at most 200, readable ones only
	UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error)          // readable ones only
	FoundationContacts(ctx context.Context, f FoundationID) (FoundationContacts, error) // authorised console calls only
	Letterhead(ctx context.Context, unit UnitID) (Letterhead, error)                    // officials in effect today (value.Clock, Asia/Jakarta day)
	LetterheadOn(ctx context.Context, unit UnitID, on value.Date) (Letterhead, error)
}
