// Package setting owns each unit's typed policy settings with effective dates and maker-checker changes, custom
// fields on student, guardian and staff records, and gapless document number series. Roadmap: EP-09.
package setting

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "setting"

//go:embed migrations/*.sql
var migrations embed.FS

var seriesCode = regexp.MustCompile(`^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$`)

type numberingIn struct {
	fx.In
	Pool   *pgxpool.Pool
	Clock  value.Clock
	Series []SeriesDef   `group:"setting.series"`
	Audit  audit.Service `optional:"true"`
}

// auditor records a series change in the audit trail, in the transaction that makes it.
func auditor(svc audit.Service) postgres.Auditor {
	return func(ctx context.Context, tx pgx.Tx, a postgres.SeriesAudit) error {
		e := audit.Entry{Action: "setting.numbering.update", TargetType: "setting.number_series", TargetID: a.SeriesID, Note: a.Code}
		for _, c := range a.Changes {
			old, err := json.Marshal(c.Old)
			if err != nil {
				return fmt.Errorf("marshal old %s: %w", c.Field, err)
			}
			next, err := json.Marshal(c.New)
			if err != nil {
				return fmt.Errorf("marshal new %s: %w", c.Field, err)
			}
			e.Changes = append(e.Changes, audit.Change{Field: c.Field, Old: old, New: next})
		}
		if err := svc.Record(ctx, tx, e); err != nil {
			return fmt.Errorf("record audit: %w", err)
		}
		return nil
	}
}

// newNumbering checks the registered series once at start-up, then serves them.
func newNumbering(in numberingIn) (*postgres.Numbering, error) {
	defs := make([]domain.SeriesDef, 0, len(in.Series))
	seen := map[string]bool{}
	for _, d := range in.Series {
		if !seriesCode.MatchString(d.Code) || len(d.Code) > 60 || seen[d.Code] {
			return nil, fmt.Errorf("setting: series code %q is invalid or registered twice", d.Code)
		}
		seen[d.Code] = true
		if err := domain.ValidateFormat(d.DefaultFormat, domain.Reset(d.DefaultReset)); err != nil {
			return nil, fmt.Errorf("setting: series %q: %w", d.Code, err)
		}
		defs = append(defs, domain.SeriesDef{Code: d.Code, Title: d.Title, DefaultFormat: d.DefaultFormat, DefaultReset: domain.Reset(d.DefaultReset)})
	}
	store := postgres.NewNumbering(in.Pool, in.Clock, defs)
	if in.Audit != nil {
		store.WithAudit(auditor(in.Audit))
	}
	return store, nil
}

// Module is the setting module: policies, number series and custom fields.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit"}},
	fx.Provide(
		fx.Private,
		fx.Annotate(newNumbering, fx.As(new(application.NumberStore)), fx.As(fx.Self())),
		func(s application.NumberStore, c value.Clock) *application.Numbering {
			return &application.Numbering{Store: s, Clock: c}
		},
		http.NewNumbering,
		fx.Annotate(newPolicyStore, fx.As(new(application.PolicyStore))),
		newPolicies,
		http.NewPolicies,
		fx.Annotate(newFieldStore, fx.As(new(application.FieldStore))),
		func(s application.FieldStore) *application.CustomFields { return &application.CustomFields{Store: s} },
		http.NewCustomFields,
	),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)))),
	app.ProvideRoutes(func(h *http.Numbering, p *http.Policies, f *http.CustomFields) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Setting API",
			Description: "Each unit's own rules as typed policies with effective dates, changed with a second person's " +
				"approval when they touch money; custom fields on student, guardian and staff records; and document " +
				"number series that never repeat or skip.",
			Tags: []*huma.Tag{{Name: "setting", Description: "Pengaturan unit"}},
			Contracts: func(c app.Contracts) {
				f.Register(c)
				h.Register(c)
				p.Register(c)
			},
		}
	}),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
	app.ProvideOutbox(Name),
)

// service implements Service.
type service struct {
	numbering *postgres.Numbering
	policies  *application.Policies
	fields    application.FieldStore
}

func newService(n *postgres.Numbering, p *application.Policies, f application.FieldStore) *service {
	return &service{numbering: n, policies: p, fields: f}
}

func (s *service) NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error) {
	return s.numbering.NextNumber(ctx, tx, series, on)
}

func (s *service) NextNumbers(ctx context.Context, tx pgx.Tx, series string, on value.Date, count int) ([]string, error) {
	return s.numbering.NextNumbers(ctx, tx, series, on, count)
}

func (s *service) CustomForm(ctx context.Context, entity string, archived bool) ([]form.Field, error) {
	f := application.FieldFilter{Entity: entity, AfterPosition: -1, Limit: maxFields}
	if !archived {
		f.Active = new(true)
	}
	rows, err := s.fields.List(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]form.Field, len(rows))
	for i, r := range rows {
		out[i] = r.Question()
	}
	return out, nil
}

// maxFields is far above what a unit collects in years of archiving.
const maxFields = 2000

type fieldsIn struct {
	fx.In
	Pool  *pgxpool.Pool
	Audit audit.Service `optional:"true"`
}

func newFieldStore(in fieldsIn) *postgres.CustomFields {
	if in.Audit == nil {
		return postgres.NewCustomFields(in.Pool, nil)
	}
	return postgres.NewCustomFields(in.Pool, func(ctx context.Context, tx pgx.Tx, permission string, before *domain.CustomField, after domain.CustomField) error {
		next, err := json.Marshal(after)
		if err != nil {
			return fmt.Errorf("encode field: %w", err)
		}
		change := audit.Change{Field: "field", New: next}
		if before != nil {
			if change.Old, err = json.Marshal(*before); err != nil {
				return fmt.Errorf("encode field: %w", err)
			}
		}
		if err := in.Audit.Record(ctx, tx, audit.Entry{Action: permission, TargetType: "setting.custom_field", TargetID: after.ID, Note: after.Entity + "." + after.Key, Changes: []audit.Change{change}}); err != nil {
			return fmt.Errorf("%w: %w", domain.ErrAuditUnavailable, err)
		}
		return nil
	})
}

type policiesIn struct {
	fx.In
	Store application.PolicyStore
	Clock value.Clock
	Keys  []KeyDef `group:"setting.policies"`
}

type policyStoreIn struct {
	fx.In
	Pool  *pgxpool.Pool
	Clock value.Clock
	Keys  []KeyDef      `group:"setting.policies"`
	Audit audit.Service `optional:"true"`
}

func newPolicyStore(in policyStoreIn) (*postgres.Policies, error) {
	defs, err := registry(in.Keys)
	if err != nil {
		return nil, err
	}
	money := map[string]bool{}
	for _, d := range defs {
		money[d.Key] = d.Money
	}
	if in.Audit == nil {
		return postgres.NewPolicies(in.Pool, nil), nil
	}
	return postgres.NewPolicies(in.Pool, policyRecorder(in.Audit, in.Clock, money)), nil
}

func newPolicies(in policiesIn) (*application.Policies, error) {
	defs, err := registry(in.Keys)
	if err != nil {
		return nil, err
	}
	return application.NewPolicies(in.Store, in.Clock, defs), nil
}

// maxListItems is the longest list the contract carries (50 denominations).
const maxListItems = 50

// registry checks the declared keys once at start-up and returns them sorted by key.
func registry(keys []KeyDef) ([]domain.PolicyDef, error) {
	defs := make([]domain.PolicyDef, 0, len(keys))
	for _, k := range keys {
		if !seriesCode.MatchString(k.Key) || len(k.Key) > 80 || !strings.HasPrefix(k.Key, k.Module+".") {
			return nil, fmt.Errorf("setting: policy key %q is invalid for module %q", k.Key, k.Module)
		}
		d := domain.PolicyDef{
			Key: k.Key, Module: k.Module, Type: string(k.Type), Options: k.Options,
			MinAmount: k.MinAmount, MaxAmount: k.MaxAmount, MinInteger: k.MinInteger, MaxInteger: k.MaxInteger,
			Earliest: clockText(k.Earliest), Latest: clockText(k.Latest), NoLimitOK: k.NoLimitOK, Money: k.Money, Unlisted: k.Unlisted,
		}
		if k.MinItems < 0 || k.MinItems > maxListItems || k.MaxItems < 0 || k.MaxItems > maxListItems {
			return nil, fmt.Errorf("setting: policy %q: item bounds outside 0 to %d", k.Key, maxListItems)
		}
		d.MinItems, d.MaxItems = int32(k.MinItems), int32(k.MaxItems)
		v, err := encodeDefault(k.Default)
		if err != nil {
			return nil, fmt.Errorf("setting: policy %q: %w", k.Key, err)
		}
		d.Default = v
		// An empty list is a fine default (no payout dates yet), so only the type and bounds are checked.
		if err := d.Check(v); err != nil {
			return nil, fmt.Errorf("setting: policy %q default: %w", k.Key, err)
		}
		defs = append(defs, d)
	}
	slices.SortFunc(defs, func(a, b domain.PolicyDef) int { return strings.Compare(a.Key, b.Key) })
	for i := 1; i < len(defs); i++ {
		if defs[i].Key == defs[i-1].Key {
			return nil, fmt.Errorf("setting: policy key %q is registered twice", defs[i].Key)
		}
	}
	return defs, nil
}

func clockText(t TimeOfDay) string { return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute) }

func encodeDefault(v any) (domain.Value, error) {
	switch v := v.(type) {
	case string:
		return domain.Value{Choice: &v}, nil
	case []string:
		return domain.Value{Choices: &v}, nil
	case AmountLimit:
		if v.NoLimit {
			return domain.Value{NoLimit: &v.NoLimit}, nil
		}
		return domain.Value{Amount: &v.Amount}, nil
	case TimeOfDay:
		s := clockText(v)
		return domain.Value{TimeOfDay: &s}, nil
	case []value.Date:
		return domain.Value{Dates: &v}, nil
	case []Denomination:
		list := make([]domain.Denomination, len(v))
		for i, d := range v {
			list[i] = domain.Denomination{Value: d.Value, Form: d.Form}
		}
		return domain.Value{Denominations: &list}, nil
	case []int32:
		return domain.Value{Weekdays: &v}, nil
	case int32:
		return domain.Value{Integer: &v}, nil
	case bool:
		return domain.Value{Boolean: &v}, nil
	default:
		return domain.Value{}, fmt.Errorf("unsupported default type %T", v)
	}
}

var errValueType = errors.New("setting: value type mismatch")

// decodeInto fills out with v. A type mismatch is an error, never a default.
func decodeInto(v domain.Value, out any) error {
	switch out := out.(type) {
	case *string:
		return assign(out, v.Choice)
	case *int32:
		return assign(out, v.Integer)
	case *bool:
		return assign(out, v.Boolean)
	case *[]string:
		return assignList(out, v.Choices)
	case *[]value.Date:
		return assignList(out, v.Dates)
	case *[]int32:
		return assignList(out, v.Weekdays)
	case *[]Denomination:
		return decodeDenominations(v, out)
	case *AmountLimit:
		return decodeAmount(v, out)
	case *TimeOfDay:
		return decodeTime(v, out)
	default:
		return fmt.Errorf("%w: %T", errValueType, out)
	}
}

func assign[T any](dst, src *T) error {
	if src == nil {
		return fmt.Errorf("%w: %T", errValueType, dst)
	}
	*dst = *src
	return nil
}

func assignList[T any](dst, src *[]T) error {
	if src == nil {
		return fmt.Errorf("%w: %T", errValueType, dst)
	}
	*dst = slices.Clone(*src)
	return nil
}

func decodeDenominations(v domain.Value, out *[]Denomination) error {
	if v.Denominations == nil {
		return fmt.Errorf("%w: %T", errValueType, out)
	}
	list := make([]Denomination, len(*v.Denominations))
	for i, d := range *v.Denominations {
		list[i] = Denomination{Value: d.Value, Form: d.Form}
	}
	*out = list
	return nil
}

func decodeAmount(v domain.Value, out *AmountLimit) error {
	switch {
	case v.NoLimit != nil:
		*out = AmountLimit{NoLimit: true}
	case v.Amount != nil:
		*out = AmountLimit{Amount: *v.Amount}
	default:
		return fmt.Errorf("%w: %T", errValueType, out)
	}
	return nil
}

func decodeTime(v domain.Value, out *TimeOfDay) error {
	if v.TimeOfDay == nil {
		return fmt.Errorf("%w: %T", errValueType, out)
	}
	t, err := time.Parse("15:04", *v.TimeOfDay)
	if err != nil {
		return fmt.Errorf("parse time of day: %w", err)
	}
	*out = TimeOfDay{Hour: t.Hour(), Minute: t.Minute()}
	return nil
}

// Policy fills out with the value in force on day on for the ctx unit (FR-002).
func (s *service) Policy(ctx context.Context, key string, on value.Date, out any) error {
	_, v, err := s.policies.Value(ctx, key, on)
	if errors.Is(err, domain.ErrUnknownPolicy) {
		return fmt.Errorf("policy %q: %w", key, ErrUnknownKey)
	}
	if err != nil {
		return err
	}
	if err := decodeInto(v, out); err != nil {
		return fmt.Errorf("policy %q: %w", key, err)
	}
	return nil
}

// Policies fills out with the values in force on day on for the ctx unit, in one query.
func (s *service) Policies(ctx context.Context, on value.Date, out map[string]any) error {
	held, err := s.policies.Values(ctx, slices.Sorted(maps.Keys(out)), on)
	if errors.Is(err, domain.ErrUnknownPolicy) {
		return fmt.Errorf("%w: %w", ErrUnknownKey, err)
	}
	if err != nil {
		return err
	}
	for key, v := range held {
		if err := decodeInto(v, out[key]); err != nil {
			return fmt.Errorf("policy %q: %w", key, err)
		}
	}
	return nil
}

// PoliciesBetween reads the values in force over a span of days for the ctx unit, in one query.
func (s *service) PoliciesBetween(ctx context.Context, keys []string, first, last value.Date) (History, error) {
	periods, err := s.policies.History(ctx, keys, first, last)
	if errors.Is(err, domain.ErrUnknownPolicy) {
		return nil, fmt.Errorf("%w: %w", ErrUnknownKey, err)
	}
	if err != nil {
		return nil, err
	}
	out := make(History, len(periods))
	for i, p := range periods {
		out[i] = Period{From: p.From, values: p.Values}
	}
	return out, nil
}

// policyRecorder audits a change (FR-010) and publishes its events (FR-011) in the transaction that stores it.
func policyRecorder(svc audit.Service, clock value.Clock, money map[string]bool) postgres.PolicyRecorder {
	return func(ctx context.Context, tx pgx.Tx, action string, c domain.Change) error {
		next, err := json.Marshal(c.Value)
		if err != nil {
			return fmt.Errorf("encode value: %w", err)
		}
		old, err := json.Marshal(c.Previous)
		if err != nil {
			return fmt.Errorf("encode previous value: %w", err)
		}
		on, err := json.Marshal(c.EffectiveFrom)
		if err != nil {
			return fmt.Errorf("encode date: %w", err)
		}
		if err := svc.Record(ctx, tx, audit.Entry{
			Action: "setting.policy." + action, TargetType: "setting.policy_change", TargetID: c.ID, Note: c.Key,
			Changes: []audit.Change{{Field: "value", Old: old, New: next}, {Field: "effectiveFrom", New: on}},
		}); err != nil {
			return fmt.Errorf("%w: %w", domain.ErrAuditUnavailable, err)
		}
		scope, _ := tenancy.From(ctx)
		var name string
		switch {
		case c.Status == domain.Proposed && money[c.Key]:
			name = PolicyChangeProposed
		case c.Status == domain.Approved:
			name = PolicyChanged
		default:
			return nil
		}
		proposer, err := value.ParseID(c.ProposedBy)
		if err != nil {
			return fmt.Errorf("proposer id: %w", err)
		}
		var payload any = PolicyChangedV1{ProposedBy: proposer, UnitID: scope.Unit, ChangeID: c.ID, Key: c.Key, EffectiveFrom: c.EffectiveFrom}
		if name == PolicyChangeProposed {
			payload = PolicyChangeProposedV1(payload.(PolicyChangedV1))
		}
		e, err := event.New(name, scope.Unit, clock.Now(), payload)
		if err != nil {
			return err
		}
		return event.Publish(ctx, tx, Name, e)
	}
}
