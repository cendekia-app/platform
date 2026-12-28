package org

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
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

// SchoolNumber is the NPSN, or the NSM of a school without one.
func (l Letterhead) SchoolNumber() string {
	if l.Unit.NPSN == "" {
		return l.Unit.NSM
	}
	return l.Unit.NPSN
}

// Principal names who signs, with the staff number that prints under the name. Both are empty when none is recorded.
func (l Letterhead) Principal() (name, number string) {
	for _, o := range l.Officials {
		if o.Position == "principal" {
			return o.Name, StaffNumber(o.IdentifierKind, o.IdentifierValue)
		}
	}
	return "", ""
}

// Place is the regency or city of the address, without the word that says which it is. Documents print it before the date.
func (l Letterhead) Place() string {
	if len(l.AddressLines) == 0 {
		return ""
	}
	// The last line reads "regency, province postal code".
	name, _, _ := strings.Cut(l.AddressLines[len(l.AddressLines)-1], ",")
	for _, kind := range [...]string{"Kabupaten ", "Kab. ", "Kota "} {
		if rest, ok := strings.CutPrefix(name, kind); ok {
			return rest
		}
	}
	return name
}

// StaffNumber is a staff number as it prints, "NIP. 197001011995121001". It is empty without one.
func StaffNumber(kind, number string) string {
	if kind == "" || number == "" {
		return ""
	}
	return strings.ToUpper(kind) + ". " + number
}

type FoundationContacts struct {
	ContactEmail string
}

// OfficeLevel is the level of a foundation's own office (0054).
const OfficeLevel = domain.Office

var ErrNotFound = domain.ErrNotFound // unknown, or not readable in the caller's scope

type Service interface {
	Unit(ctx context.Context, id UnitID) (UnitInfo, error)
	Units(ctx context.Context, ids []UnitID) ([]UnitInfo, error)                        // at most 200, readable ones only
	UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error)          // readable ones only
	FoundationContacts(ctx context.Context, f FoundationID) (FoundationContacts, error) // authorised console calls only
	Letterhead(ctx context.Context, unit UnitID) (Letterhead, error)                    // officials in effect today (value.Clock, Asia/Jakarta day)
	LetterheadOn(ctx context.Context, unit UnitID, on value.Date) (Letterhead, error)
}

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
	Regency       string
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

// ConsoleOwnership resolves a unit without exposing names or identifiers of people.
type ConsoleOwnership interface {
	FoundationOf(ctx context.Context, unit UnitID) (FoundationID, error)
}

// FoundationNames are the names of a foundation and of every unit in it.
type FoundationNames = domain.FoundationNames

// ConsoleNames names a foundation and its units for console work.
type ConsoleNames interface {
	Names(ctx context.Context, foundation FoundationID) (FoundationNames, error) // ErrNotFound when it does not exist
}

// Jurisdiction reads the current kabupaten or kota. An empty region means unknown.
type Jurisdiction interface {
	Regency(context.Context, UnitID) (string, error)
}

// ConsoleTargets checks a foundation and optional unit in the caller's console transaction.
type ConsoleTargets interface {
	CheckTarget(context.Context, pgx.Tx, FoundationID, *UnitID) (bool, error)
}

// RelayDirectory lists only IDs in the current unit's foundation for worker fan-out.
type RelayDirectory interface {
	FoundationPeers(context.Context) ([]value.ID, error)
}

// TransferUnit names a unit a student can move to or come from.
type TransferUnit = domain.TransferUnit

// TransferDirectory names the other units of the current unit's foundation, even
// those the caller has no membership in, and nothing else about them.
type TransferDirectory interface {
	TransferUnits(context.Context) ([]TransferUnit, error)
}

// UnitsBeside are the units of the caller's foundation: those the caller reads in full, and in unit scope the others by name only.
func UnitsBeside(ctx context.Context, units Service, others TransferDirectory) (map[value.ID]UnitInfo, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || units == nil {
		return nil, tenancy.ErrForbidden
	}
	rows, err := units.UnitsOfFoundation(ctx, scope.Foundation)
	if err != nil {
		return nil, fmt.Errorf("list units: %w", err)
	}
	out := make(map[value.ID]UnitInfo, len(rows))
	for _, r := range rows {
		out[r.ID] = r
	}
	if scope.Unit == (value.ID{}) || others == nil {
		return out, nil
	}
	peers, err := others.TransferUnits(ctx)
	if err != nil {
		return nil, fmt.Errorf("list other units: %w", err)
	}
	for _, p := range peers {
		if _, readable := out[p.ID]; !readable {
			out[p.ID] = UnitInfo{ID: p.ID, Name: p.Name}
		}
	}
	return out, nil
}

// OfficialAuditor appends public appointment changes in the caller's transaction.
type OfficialAuditor interface {
	RecordOfficial(context.Context, pgx.Tx, string, value.ID, map[string]string, map[string]string) error
}

// OfficialVerifier validates staff membership and issuer evidence within the writing unit.
type OfficialVerifier interface {
	VerifyOfficial(context.Context, pgx.Tx, *value.ID, string, string, *value.ID) (bool, error)
}

// LogoStore claims pending uploads in the profile transaction and signs reads for 15 minutes.
type LogoStore interface {
	ClaimLogo(context.Context, pgx.Tx, value.ID) (key, contentType, reason string, err error)
	DownloadURL(context.Context, string) (string, error)
}

type ProfileAuditor interface {
	RecordProfile(context.Context, pgx.Tx, value.ID, map[string]string, map[string]string) error
}

// ConsoleUnits checks a target inside the caller's scoped console transaction.
type ConsoleUnits interface {
	UnitExists(context.Context, pgx.Tx, UnitID) (bool, error)
}

// StructureAuditor joins the caller's transaction for console tree writes.
type StructureAuditor interface {
	RecordStructure(context.Context, pgx.Tx, string, value.ID, map[string]string, map[string]string) error
}

// LetterheadRenderer renders the scoped profile and its dated officials.
type LetterheadRenderer interface {
	RenderLetterhead(context.Context, Letterhead) ([]byte, error)
}

// FeeAuthority is the signed unit rule, read under a shared lock through posting.
type FeeAuthority struct {
	Ownership, EducationStream                                        string
	AllowedFeeKinds                                                   []string
	AcceptVoluntary, ReliefApproved, CustodyApproved, OpeningApproved bool
	ValidFrom, ValidThrough                                           value.Date
	AuthorityRecordID                                                 value.ID
	Revision                                                          int32
}

// ErrNoFeeAuthority means no approved rule covers the day. The unit may not collect.
var ErrNoFeeAuthority = domain.ErrNoFeeAuthority

// FeeAuthorityReader reads the rule in force inside the caller's transaction and holds it until commit.
type FeeAuthorityReader interface {
	FeeAuthority(context.Context, pgx.Tx, value.Date) (FeeAuthority, error)
}
