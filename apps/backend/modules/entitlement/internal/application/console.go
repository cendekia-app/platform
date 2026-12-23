package application

import (
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/domain"
)

// Guard is the application-level mirror of entitlement.ActivationGuard to avoid
// importing the root package.
type Guard interface {
	Module() string
	Allow(ctx context.Context, unit value.ID, startsOn value.Date) error
}

// PlanLookup verifies agreement plan codes against billing (bound in modules/relations.go).
type PlanLookup interface {
	PlanExists(ctx context.Context, code string) (bool, error)
}

// ModuleInfo describes one entry in the module catalogue.
type ModuleInfo struct {
	Key  string
	Kind string // core, daily, pack
}

// AgreementFilter filters console agreement listings.
type AgreementFilter struct {
	FoundationID *value.ID
	ActiveOn     *value.Date
	Cursor       string
	Limit        int
}

// ActivationFilter filters console activation listings.
type ActivationFilter struct {
	AgreementID value.ID
	UnitID      *value.ID
	Module      string
	Cursor      string
	Limit       int
}

// QuotaCheckRow is one recorded quota decision.
type QuotaCheckRow struct {
	ID          value.ID
	UnitID      value.ID
	AgreementID value.ID
	ActiveCount int32
	Adding      int32
	Allowed     bool
	CheckedAt   time.Time
}

// QuotaCheckFilter filters quota check listings.
type QuotaCheckFilter struct {
	AgreementID value.ID
	Allowed     *bool
	Cursor      string
	Limit       int
}

// CurrentAgreementView is the unit-facing view of today's agreement and latest quota check.
type CurrentAgreementView struct {
	AgreementID  value.ID
	Reference    string
	PlanCode     string
	StartsOn     value.Date
	EndsOn       value.Date
	StudentQuota int32
	ActiveCount  int32
	HasCheck     bool
	CountedAt    time.Time
}

// CreateAgreementInput holds validated inputs to create a foundation agreement.
type CreateAgreementInput struct {
	Subject      value.ID
	ActorSubject string
	Key          string
	FoundationID value.ID
	Reference    string
	PlanCode     string
	StudentQuota int32
	StartsOn     value.Date
	EndsOn       value.Date
	Note         *string
}

// UpdateAgreementInput holds partial changes for an agreement update.
type UpdateAgreementInput struct {
	ID              value.ID
	ExpectedVersion int32
	Reference       *string
	PlanCode        *string
	StudentQuota    *int32
	StartsOn        *value.Date
	EndsOn          *value.Date
	Note            *string
}

// CreateActivationInput holds validated inputs to create a unit module activation.
type CreateActivationInput struct {
	Subject      value.ID
	ActorSubject string
	Key          string
	AgreementID  value.ID
	UnitID       value.ID
	Module       string
	StartsOn     value.Date
	EndsOn       value.Date
}

// UpdateActivationInput holds partial date changes for an activation update.
type UpdateActivationInput struct {
	ID              value.ID
	ExpectedVersion int32
	StartsOn        *value.Date
	EndsOn          *value.Date
}

// CreateFlagValueInput holds inputs to create a global or unit flag value.
type CreateFlagValueInput struct {
	Subject      value.ID
	ActorSubject string
	Key          string
	FlagKey      string
	UnitID       *value.ID
	Enabled      bool
	Reason       string
}

// UpdateFlagValueInput holds inputs to update a flag value.
type UpdateFlagValueInput struct {
	ID              value.ID
	ExpectedVersion int32
	ActorSubject    string
	Enabled         bool
	Reason          string
}

// RemoveFlagValueInput holds inputs to remove a flag value.
type RemoveFlagValueInput struct {
	ID           value.ID
	ActorSubject string
	Reason       string
}

// UnitFlagView is one client-exposed flag value for a unit.
type UnitFlagView struct {
	Key     string
	Enabled bool
}

// FeatureFlagView is one declared flag with its optional global row value.
type FeatureFlagView struct {
	Def           flag.Definition
	GlobalEnabled *bool
}

// ConsoleRepo persists console agreements, activations, quota checks and flag changes.
type ConsoleRepo interface {
	ListAgreements(ctx context.Context, f AgreementFilter) ([]domain.Agreement, string, error)
	GetAgreement(ctx context.Context, id value.ID) (domain.Agreement, error)
	CreateAgreement(ctx context.Context, in CreateAgreementInput, now time.Time) (domain.Agreement, bool, error)
	UpdateAgreement(ctx context.Context, in UpdateAgreementInput, today value.Date, now time.Time) (domain.Agreement, error)

	ListActivations(ctx context.Context, f ActivationFilter) ([]domain.Activation, string, error)
	CreateActivation(ctx context.Context, in CreateActivationInput, now time.Time, runGuards func(context.Context, any, string, value.ID, value.Date) error) (domain.Activation, bool, error)
	UpdateActivation(ctx context.Context, in UpdateActivationInput, today value.Date, now time.Time, runGuards func(context.Context, any, string, value.ID, value.Date) error) (domain.Activation, error)

	ListQuotaChecks(ctx context.Context, f QuotaCheckFilter) ([]QuotaCheckRow, string, error)

	GlobalFlagValues(ctx context.Context) (map[string]bool, error)
	ListFlagValues(ctx context.Context, f flag.ValueFilter, cursor string, limit int) ([]flag.ValueRow, string, error)
	CreateFlagValue(ctx context.Context, in CreateFlagValueInput, now time.Time) (flag.ValueRow, bool, error)
	UpdateFlagValue(ctx context.Context, in UpdateFlagValueInput) (flag.ValueRow, error)
	RemoveFlagValue(ctx context.Context, in RemoveFlagValueInput) (flag.ChangeRow, error)
	ListFlagChanges(ctx context.Context, f flag.ChangeFilter, cursor string, limit int) ([]flag.ChangeRow, string, error)
}

// TenantReadRepo serves unit-scoped agreement, quota, and client flag reads.
type TenantReadRepo interface {
	CurrentAgreement(ctx context.Context, on value.Date) (CurrentAgreementView, error)
	EffectiveFlags(ctx context.Context, unit value.ID, defs []flag.Definition) (map[string]bool, error)
}

// Console coordinates entitlement console operations, unit quota/agreement reads,
// and audited feature flag management.
type Console struct {
	Repo       ConsoleRepo
	Tenant     TenantReadRepo
	Clock      value.Clock
	Modules    []ModuleInfo
	ModuleSet  map[string]bool
	Flags      *flag.Catalogue
	Guards     []Guard
	WrapTx     func(context.Context, any) context.Context
	mu         sync.RWMutex
	planLookup PlanLookup
}

// NewConsole builds a Console coordinator with sorted module catalogue.
func NewConsole(repo ConsoleRepo, tenant TenantReadRepo, clock value.Clock, mods []ModuleInfo, cat *flag.Catalogue, guards []Guard, wrapTx func(context.Context, any) context.Context) *Console {
	sorted := slices.Clone(mods)
	slices.SortFunc(sorted, func(a, b ModuleInfo) int { return strings.Compare(a.Key, b.Key) })
	seen := make(map[string]bool, len(sorted))
	dedup := make([]ModuleInfo, 0, len(sorted))
	for _, m := range sorted {
		if seen[m.Key] {
			continue
		}
		seen[m.Key] = true
		dedup = append(dedup, m)
	}
	return &Console{
		Repo:      repo,
		Tenant:    tenant,
		Clock:     clock,
		Modules:   dedup,
		ModuleSet: seen,
		Flags:     cat,
		Guards:    guards,
		WrapTx:    wrapTx,
	}
}

// BindPlans attaches billing's PlanLookup after module construction.
func (c *Console) BindPlans(p PlanLookup) {
	c.mu.Lock()
	c.planLookup = p
	c.mu.Unlock()
}

func (c *Console) checkPlan(ctx context.Context, code string) error {
	c.mu.RLock()
	lookup := c.planLookup
	c.mu.RUnlock()
	if lookup == nil {
		return domain.ErrUnavailable
	}
	exists, err := lookup.PlanExists(ctx, code)
	if err != nil {
		return err
	}
	if !exists {
		return domain.ErrUnknownPlan
	}
	return nil
}

// Today returns today's school date in Asia/Jakarta.
func (c *Console) Today() value.Date { return value.Today(c.Clock) }

// CurrentAgreement returns today's agreement and latest quota check for the caller's unit.
func (c *Console) CurrentAgreement(ctx context.Context) (CurrentAgreementView, error) {
	if c.Tenant == nil {
		return CurrentAgreementView{}, domain.ErrUnavailable
	}
	return c.Tenant.CurrentAgreement(ctx, c.Today())
}

// ListUnitFlags returns client-exposed feature flags evaluated for the caller's unit.
func (c *Console) ListUnitFlags(ctx context.Context, cursor string, limit int) ([]UnitFlagView, string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return nil, "", tenancy.ErrForbidden
	}
	if c.Tenant == nil || c.Flags == nil {
		return nil, "", domain.ErrUnavailable
	}
	if limit <= 0 {
		limit = 100
	}
	after, err := decodeKeyCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	clientDefs := c.Flags.Client()
	filtered := make([]flag.Definition, 0, limit+1)
	for _, d := range clientDefs {
		if d.Key <= after {
			continue
		}
		filtered = append(filtered, d)
		if len(filtered) == limit+1 {
			break
		}
	}
	var next string
	if len(filtered) > limit {
		filtered = filtered[:limit]
		next = encodeKeyCursor(filtered[limit-1].Key)
	}
	vals, err := c.Tenant.EffectiveFlags(ctx, scope.Unit, filtered)
	if err != nil {
		return nil, "", err
	}
	items := make([]UnitFlagView, len(filtered))
	for i, d := range filtered {
		items[i] = UnitFlagView{Key: d.Key, Enabled: vals[d.Key]}
	}
	return items, next, nil
}

// ListModules returns a keyset page of the module catalogue sorted by key.
func (c *Console) ListModules(cursor string, limit int) ([]ModuleInfo, string) {
	if limit <= 0 {
		limit = 100
	}
	out := make([]ModuleInfo, 0, limit)
	var next string
	for _, m := range c.Modules {
		if m.Key <= cursor {
			continue
		}
		if len(out) == limit {
			next = out[limit-1].Key
			break
		}
		out = append(out, m)
	}
	return out, next
}

// ListAgreements lists agreements with optional foundation and activeOn filters.
func (c *Console) ListAgreements(ctx context.Context, f AgreementFilter) ([]domain.Agreement, string, error) {
	if c.Repo == nil {
		return nil, "", domain.ErrUnavailable
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	return c.Repo.ListAgreements(ctx, f)
}

// GetAgreement fetches one agreement by ID.
func (c *Console) GetAgreement(ctx context.Context, id value.ID) (domain.Agreement, error) {
	if c.Repo == nil {
		return domain.Agreement{}, domain.ErrUnavailable
	}
	return c.Repo.GetAgreement(ctx, id)
}

// CreateAgreement validates plan and dates and stores a new agreement idempotently.
func (c *Console) CreateAgreement(ctx context.Context, in CreateAgreementInput) (domain.Agreement, bool, error) {
	if c.Repo == nil {
		return domain.Agreement{}, false, domain.ErrUnavailable
	}
	if err := domain.CheckDateRange(in.StartsOn, in.EndsOn); err != nil {
		return domain.Agreement{}, false, err
	}
	if err := c.checkPlan(ctx, in.PlanCode); err != nil {
		return domain.Agreement{}, false, err
	}
	return c.Repo.CreateAgreement(ctx, in, c.Clock.Now())
}

// UpdateAgreement validates plan code when changed and updates the agreement with optimistic locking.
func (c *Console) UpdateAgreement(ctx context.Context, in UpdateAgreementInput) (domain.Agreement, error) {
	if c.Repo == nil {
		return domain.Agreement{}, domain.ErrUnavailable
	}
	if in.PlanCode != nil {
		if err := c.checkPlan(ctx, *in.PlanCode); err != nil {
			return domain.Agreement{}, err
		}
	}
	return c.Repo.UpdateAgreement(ctx, in, c.Today(), c.Clock.Now())
}

// ListActivations lists activations under an agreement.
func (c *Console) ListActivations(ctx context.Context, f ActivationFilter) ([]domain.Activation, string, error) {
	if c.Repo == nil {
		return nil, "", domain.ErrUnavailable
	}
	if f.Limit <= 0 {
		f.Limit = 100
	}
	return c.Repo.ListActivations(ctx, f)
}

// CreateActivation validates module key and dates, runs guards in the DB tx, and stores idempotently.
func (c *Console) CreateActivation(ctx context.Context, in CreateActivationInput) (domain.Activation, bool, error) {
	if c.Repo == nil {
		return domain.Activation{}, false, domain.ErrUnavailable
	}
	if !c.ModuleSet[in.Module] {
		return domain.Activation{}, false, domain.ErrUnknownModule
	}
	if err := domain.CheckDateRange(in.StartsOn, in.EndsOn); err != nil {
		return domain.Activation{}, false, err
	}
	return c.Repo.CreateActivation(ctx, in, c.Clock.Now(), c.runGuards)
}

// runGuards asks every guard of module, inside the adapter's transaction.
func (c *Console) runGuards(ctx context.Context, tx any, module string, unit value.ID, startsOn value.Date) error {
	if c.WrapTx != nil && tx != nil {
		ctx = c.WrapTx(ctx, tx)
	}
	for _, g := range c.Guards {
		if g.Module() != module {
			continue
		}
		if err := g.Allow(ctx, unit, startsOn); err != nil {
			return err
		}
	}
	return nil
}

// UpdateActivation updates an activation's dates under FR-004 and FR-006.
func (c *Console) UpdateActivation(ctx context.Context, in UpdateActivationInput) (domain.Activation, error) {
	if c.Repo == nil {
		return domain.Activation{}, domain.ErrUnavailable
	}
	return c.Repo.UpdateActivation(ctx, in, c.Today(), c.Clock.Now(), c.runGuards)
}

// ListQuotaChecks lists recorded student quota decisions for an agreement.
func (c *Console) ListQuotaChecks(ctx context.Context, f QuotaCheckFilter) ([]QuotaCheckRow, string, error) {
	if c.Repo == nil {
		return nil, "", domain.ErrUnavailable
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	return c.Repo.ListQuotaChecks(ctx, f)
}

// ListFeatureFlags returns declared flags enriched with global values if any.
func (c *Console) ListFeatureFlags(ctx context.Context, cursor string, limit int) ([]FeatureFlagView, string, error) {
	if c.Repo == nil || c.Flags == nil {
		return nil, "", domain.ErrUnavailable
	}
	if limit <= 0 {
		limit = 100
	}
	after, err := decodeKeyCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	globals, err := c.Repo.GlobalFlagValues(ctx)
	if err != nil {
		return nil, "", err
	}
	all := c.Flags.All()
	out := make([]FeatureFlagView, 0, limit)
	var next string
	for _, d := range all {
		if d.Key <= after {
			continue
		}
		if len(out) == limit {
			next = encodeKeyCursor(out[limit-1].Def.Key)
			break
		}
		v := FeatureFlagView{Def: d}
		if g, ok := globals[d.Key]; ok {
			v.GlobalEnabled = &g
		}
		out = append(out, v)
	}
	return out, next, nil
}

// ListFlagValues lists stored global and unit flag values.
func (c *Console) ListFlagValues(ctx context.Context, f flag.ValueFilter, cursor string, limit int) ([]flag.ValueRow, string, error) {
	if c.Repo == nil {
		return nil, "", domain.ErrUnavailable
	}
	if limit <= 0 {
		limit = 100
	}
	return c.Repo.ListFlagValues(ctx, f, cursor, limit)
}

// CreateFlagValue validates the flag key and reason, then inserts the value.
func (c *Console) CreateFlagValue(ctx context.Context, in CreateFlagValueInput) (flag.ValueRow, bool, error) {
	if c.Repo == nil || c.Flags == nil {
		return flag.ValueRow{}, false, domain.ErrUnavailable
	}
	if _, ok := c.Flags.Lookup(in.FlagKey); !ok {
		return flag.ValueRow{}, false, domain.ErrUnknownFlag
	}
	if err := domain.ValidateReason(in.Reason); err != nil {
		return flag.ValueRow{}, false, err
	}
	return c.Repo.CreateFlagValue(ctx, in, c.Clock.Now())
}

// UpdateFlagValue validates reason and updates a flag value with optimistic locking.
func (c *Console) UpdateFlagValue(ctx context.Context, in UpdateFlagValueInput) (flag.ValueRow, error) {
	if c.Repo == nil {
		return flag.ValueRow{}, domain.ErrUnavailable
	}
	if err := domain.ValidateReason(in.Reason); err != nil {
		return flag.ValueRow{}, err
	}
	return c.Repo.UpdateFlagValue(ctx, in)
}

// RemoveFlagValue validates reason and removes a flag value.
func (c *Console) RemoveFlagValue(ctx context.Context, in RemoveFlagValueInput) (flag.ChangeRow, error) {
	if c.Repo == nil {
		return flag.ChangeRow{}, domain.ErrUnavailable
	}
	if err := domain.ValidateReason(in.Reason); err != nil {
		return flag.ChangeRow{}, err
	}
	return c.Repo.RemoveFlagValue(ctx, in)
}

// ListFlagChanges returns audited flag history rows newest first.
func (c *Console) ListFlagChanges(ctx context.Context, f flag.ChangeFilter, cursor string, limit int) ([]flag.ChangeRow, string, error) {
	if c.Repo == nil {
		return nil, "", domain.ErrUnavailable
	}
	if limit <= 0 {
		limit = 50
	}
	return c.Repo.ListFlagChanges(ctx, f, cursor, limit)
}

// Flag keys hold a ".", which a page cursor may not.
func encodeKeyCursor(key string) string { return base64.RawURLEncoding.EncodeToString([]byte(key)) }

func decodeKeyCursor(cursor string) (string, error) {
	key, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", domain.ErrInvalidCursor
	}
	return string(key), nil
}

// IsErrNotFound is a small helper for tests.
func IsErrNotFound(err error) bool { return errors.Is(err, domain.ErrNotFound) }
