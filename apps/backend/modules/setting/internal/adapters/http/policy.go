package http

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// Policies serves the policy operations.
type Policies struct{ policies *application.Policies }

// NewPolicies returns the policy operations backed by the use cases.
func NewPolicies(p *application.Policies) *Policies { return &Policies{policies: p} }

func policyProblem(err error) error {
	switch {
	case errors.Is(err, domain.ErrUnknownPolicy):
		return problem(nethttp.StatusUnprocessableEntity, "unknown-policy", "Pengaturan tidak dikenal")
	case errors.Is(err, domain.ErrInvalidValue):
		p := &app.ProblemDetails{Type: problemBase + "invalid-policy-value", Title: "Nilai pengaturan tidak sesuai", Status: nethttp.StatusUnprocessableEntity}
		p.Errors = []app.ProblemDetail{{Location: "body.value", Message: p.Title}}
		return p
	case errors.Is(err, domain.ErrDatePassed):
		return problem(nethttp.StatusUnprocessableEntity, "effective-date-passed", "Tanggal berlaku tidak boleh sebelum hari ini")
	case errors.Is(err, domain.ErrChangePending):
		return problem(nethttp.StatusConflict, "change-pending", "Masih ada perubahan yang menunggu persetujuan")
	case errors.Is(err, domain.ErrSamePerson):
		return problem(nethttp.StatusForbidden, "same-person", "Perubahan harus disetujui orang lain")
	case errors.Is(err, domain.ErrNotProposer):
		return problem(nethttp.StatusForbidden, "forbidden", "Anda tidak punya akses")
	case errors.Is(err, domain.ErrDecided):
		return problem(nethttp.StatusConflict, "already-decided", "Perubahan ini sudah diputuskan")
	case errors.Is(err, domain.ErrKeyReused):
		return problem(nethttp.StatusUnprocessableEntity, "idempotency-key-reused", "Kunci sudah dipakai untuk usulan lain")
	case errors.Is(err, domain.ErrAuditUnavailable):
		return problem(nethttp.StatusServiceUnavailable, "audit-unavailable", "Perubahan belum bisa dicatat. Coba lagi sebentar lagi.")
	case errors.Is(err, domain.ErrChangeNotFound):
		return problem(nethttp.StatusNotFound, "not-found", "Usulan perubahan tidak ditemukan")
	default:
		return err
	}
}

// toValue and fromValue convert between the wire value and the domain value, which share their member names.
func toValue(v domain.Value) PolicyValue {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("setting: encode policy value: %v", err)) // only plain data
	}
	var out PolicyValue
	if err := json.Unmarshal(raw, &out); err != nil {
		panic(fmt.Sprintf("setting: decode policy value: %v", err))
	}
	return out
}

func fromValue(v PolicyValue) (domain.Value, error) {
	var out domain.Value
	raw, err := json.Marshal(v)
	if err != nil {
		return out, fmt.Errorf("encode policy value: %w", err)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, fmt.Errorf("decode policy value: %w", err)
	}
	return out, nil
}

func toChange(c domain.Change) PolicyChange {
	out := PolicyChange{
		ID: c.ID, Key: c.Key, Value: toValue(c.Value), EffectiveFrom: c.EffectiveFrom, Status: string(c.Status), Reason: c.Reason,
		ProposedBy: c.ProposedBy, DecidedBy: c.DecidedBy, DecidedAt: c.DecidedAt, DecisionNote: c.Note, CreatedAt: c.CreatedAt, Version: c.Version,
	}
	if c.Previous != nil {
		v := toValue(*c.Previous)
		out.PreviousValue = &v
	}
	return out
}

func constraints(d domain.PolicyDef) PolicyConstraints {
	var c PolicyConstraints
	switch d.Type {
	case domain.TypeChoice:
		c.Options = d.Options
	case domain.TypeChoices:
		c.Options, c.MinItems, c.MaxItems = d.Options, &d.MinItems, &d.MaxItems
	case domain.TypeAmountLimit:
		c.MinAmount, c.MaxAmount, c.NoLimitAllowed = &d.MinAmount, &d.MaxAmount, &d.NoLimitOK
	case domain.TypeTimeOfDay:
		c.Earliest, c.Latest = &d.Earliest, &d.Latest
	case domain.TypeDates:
		c.MinItems, c.MaxItems = &d.MinItems, &d.MaxItems
	case domain.TypeDenominations:
		// The contract bounds maxItems at 20; the 50-pair cap is in the value's own schema.
		c.MinItems, c.MinAmount, c.MaxAmount = &d.MinItems, &d.MinAmount, &d.MaxAmount
	case domain.TypeWeekdays:
		c.MinItems, c.MaxItems = &d.MinItems, &d.MaxItems
	case domain.TypeInteger:
		c.MinInteger, c.MaxInteger = &d.MinInteger, &d.MaxInteger
	}
	return c
}

func (h *Policies) list(ctx context.Context, in *listPoliciesInput) (*result[PolicyList], error) {
	after, err := decodeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	states, err := h.policies.List(ctx, in.Module, in.Key, after, int(in.Limit)+1)
	if err != nil {
		return nil, policyProblem(err)
	}
	out := PolicyList{Items: []Policy{}}
	if len(states) > int(in.Limit) {
		states = states[:in.Limit]
		out.NextCursor = encodeCursor(states[len(states)-1].Def.Key)
	}
	for _, s := range states {
		p := Policy{Key: s.Def.Key, Module: s.Def.Module, Type: s.Def.Type, Money: s.Def.Money, Constraints: constraints(s.Def),
			Value: toValue(s.Def.Default), IsDefault: true}
		if s.Current != nil {
			p.Value, p.IsDefault, p.EffectiveFrom = toValue(s.Current.Value), false, &s.Current.EffectiveFrom
		}
		if s.Upcoming != nil {
			u := toChange(*s.Upcoming)
			p.Upcoming = &u
		}
		if s.Pending != nil {
			p.PendingChangeID = &s.Pending.ID
		}
		out.Items = append(out.Items, p)
	}
	return &result[PolicyList]{Body: out}, nil
}

func (h *Policies) changes(ctx context.Context, in *listChangesInput) (*result[PolicyChangeList], error) {
	raw, err := decodeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	f := application.ChangeFilter{Key: in.Key, Status: in.Status, Limit: int(in.Limit) + 1}
	if raw != "" {
		at, id, _ := strings.Cut(raw, "|")
		parsed, idErr := value.ParseID(id)
		if _, err := time.Parse(time.RFC3339Nano, at); err != nil || idErr != nil {
			return nil, problem(nethttp.StatusUnprocessableEntity, "invalid-cursor", "Muat ulang daftar, lalu coba lagi")
		}
		f.After = &application.ChangeCursor{CreatedAt: at, ID: parsed}
	}
	rows, err := h.policies.Store.Changes(ctx, f)
	if err != nil {
		return nil, policyProblem(err)
	}
	out := PolicyChangeList{Items: []PolicyChange{}}
	if len(rows) > int(in.Limit) {
		rows = rows[:in.Limit]
		last := rows[len(rows)-1]
		out.NextCursor = encodeCursor(last.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + last.ID.String())
	}
	for _, c := range rows {
		out.Items = append(out.Items, toChange(c))
	}
	return &result[PolicyChangeList]{Body: out}, nil
}

func (h *Policies) get(ctx context.Context, in *ChangePath) (*result[PolicyChange], error) {
	return changeResult(h.policies.Store.Change(ctx, in.ChangeID))
}

func changeResult(c domain.Change, err error) (*result[PolicyChange], error) {
	if err != nil {
		return nil, policyProblem(err)
	}
	return &result[PolicyChange]{Body: toChange(c)}, nil
}

func (h *Policies) create(ctx context.Context, in *createChangeInput) (*result[PolicyChange], error) {
	v, err := fromValue(in.Body.Value)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(in.Body)
	if err != nil {
		return nil, fmt.Errorf("encode proposal: %w", err)
	}
	c, err := h.policies.Propose(ctx, application.Proposal{
		Key: in.Body.Key, Value: v, EffectiveFrom: in.Body.EffectiveFrom, Reason: in.Body.Reason,
		Submission: application.Submission{Key: in.Key, Digest: sha256.Sum256(raw)},
	})
	if c.Replayed {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return changeResult(c, err)
}

func (h *Policies) approve(ctx context.Context, in *decideChangeInput) (*result[PolicyChange], error) {
	return changeResult(h.policies.Decide(ctx, in.ChangeID, domain.Approve, in.Body.Note.Value))
}

func (h *Policies) reject(ctx context.Context, in *rejectChangeInput) (*result[PolicyChange], error) {
	return changeResult(h.policies.Decide(ctx, in.ChangeID, domain.Reject, &in.Body.Note))
}

func (h *Policies) withdraw(ctx context.Context, in *ChangePath) (*result[PolicyChange], error) {
	return changeResult(h.policies.Decide(ctx, in.ChangeID, domain.Withdraw, nil))
}
