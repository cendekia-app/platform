package http

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// Names maps staff to their full names, leaving out those the scoped unit may not see.
type Names func(context.Context, []value.ID) (map[value.ID]string, error)

type handler struct {
	store application.Administration
	names Names
}

// name fills in who each member is; an account without a staff record has no name.
func (h handler) name(ctx context.Context, members []Membership) error {
	var staff []value.ID
	for _, m := range members {
		if m.StaffID != nil {
			staff = append(staff, *m.StaffID)
		}
	}
	if len(staff) == 0 || h.names == nil {
		return nil
	}
	names, err := h.names(ctx, staff)
	if err != nil {
		return err
	}
	for i, m := range members {
		if m.StaffID == nil {
			continue
		}
		if name, ok := names[*m.StaffID]; ok {
			members[i].DisplayName = &name
		}
	}
	return nil
}

func problem(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, application.ErrNoSession) {
		return app.Problem(401, "Silakan masuk kembali", nil)
	}
	var f application.Failure
	if !errors.As(err, &f) {
		return app.Failure(503, "Layanan sedang sibuk, coba lagi sebentar", err)
	}
	return failureProblem(f)
}

func failureProblem(f application.Failure) error {
	status := 409
	title := "Data sudah berubah"
	switch f {
	case application.Denied:
		status, title = 403, "Anda tidak punya akses"
	case application.Missing:
		status, title = 404, "Data tidak ditemukan"
	case application.InvalidRole:
		status, title = 422, "Anda tidak bisa memberikan peran ini"
	case application.SamePerson:
		status, title = 422, "Persetujuan harus oleh orang lain"
	case application.LastOperator:
		status, title = 422, "Unit harus memiliki setidaknya satu operator"
	case application.InvalidReason:
		status, title = 422, "Tuliskan alasan sedikitnya lima karakter"
	case application.Stale:
		status = 412
	case application.Staffed:
		title = "Unit sudah punya operator atau kepala sekolah"
	case application.WrongFoundation:
		title = "Akun ini terdaftar di yayasan lain"
	case application.Overlap:
		title = "Akses dukungan masih aktif"
	case application.Ended:
		title = "Akses dukungan sudah berakhir"
	case application.Exists:
		title = "Akun ini sudah punya akses di unit ini"
	case application.Revoked:
		title = "Akses ini sudah dicabut"
	case application.RetryConflict:
		title = "Kunci permintaan sudah digunakan"
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + string(f), Status: status, Title: title}
}

func page[T any](items []T, p PageParams, id func(T) value.ID) ([]T, *string, error) {
	if p.Cursor != "" {
		i := slices.IndexFunc(items, func(x T) bool { return id(x).String() == p.Cursor })
		if i < 0 {
			return nil, nil, app.Problem(422, "Penanda halaman tidak valid", nil)
		}
		items = items[i+1:]
	}
	if len(items) > int(p.Limit) {
		items = items[:p.Limit]
		cursor := id(items[len(items)-1]).String()
		return items, &cursor, nil
	}
	return items, nil, nil
}

func (h handler) getMyAccess(ctx context.Context, _ *struct{}) (*result[MyAccess], error) {
	s, _ := tenancy.From(ctx)
	out := MyAccess{UnitID: s.Unit, ReadOnly: !s.Write, Roles: []string{}, Permissions: []HeldPermission{}}
	held := map[string]string{}
	if s.Support != "" {
		out.SupportGrant = &s.Support
		out.Roles = []string{string(domain.ConsoleStaff)}
		for _, g := range domain.Permissions(domain.ConsoleStaff) {
			if domain.Supports(s.Support, g.Permission) {
				held[g.Permission] = "all"
			}
		}
	} else {
		a, err := h.store.Membership(ctx, s.Subject, s.Unit)
		if err != nil {
			return nil, problem(err)
		}
		if !a.Member {
			return nil, problem(application.Denied)
		}
		for _, r := range a.Roles {
			out.Roles = append(out.Roles, string(r))
			for _, p := range roleOf(r).Permissions {
				if held[p.Key] != "all" && (!out.ReadOnly || domain.IsRead(p.Key)) {
					held[p.Key] = p.Relation
				}
			}
		}
	}
	for key, relation := range held {
		out.Permissions = append(out.Permissions, HeldPermission{Key: key, Relation: relation})
	}
	slices.SortFunc(out.Permissions, func(a, b HeldPermission) int { return strings.Compare(a.Key, b.Key) })
	return &result[MyAccess]{Body: out}, nil
}

func (h handler) listMemberships(ctx context.Context, i *listMembershipsInput) (*result[MembershipPage], error) {
	rows, err := h.store.List(ctx, i.Status, i.Role, value.ID{})
	if err != nil {
		return nil, problem(err)
	}
	items, next, err := page(rows, i.PageParams, func(m Membership) value.ID { return m.AccountID })
	if err != nil {
		return nil, err
	}
	if err := h.name(ctx, items); err != nil {
		return nil, problem(err)
	}
	return &result[MembershipPage]{Body: MembershipPage{Items: items, NextCursor: next}}, nil
}

func (h handler) getMembership(ctx context.Context, i *AccountPath) (*result[Membership], error) {
	if i.AccountID == (value.ID{}) {
		return nil, problem(application.Missing)
	}
	rows, err := h.store.List(ctx, "", "", i.AccountID)
	if err != nil {
		return nil, problem(err)
	}
	if len(rows) == 0 {
		return nil, problem(application.Missing)
	}
	if err := h.name(ctx, rows[:1]); err != nil {
		return nil, problem(err)
	}
	return &result[Membership]{Body: rows[0]}, nil
}

func creation[T any](body T, replay bool, err error) (*created[T], error) {
	if err != nil {
		return nil, problem(err)
	}
	out := &created[T]{Body: body}
	if replay {
		out.IdempotentReplayed = "true"
	}
	return out, nil
}

func (h handler) createMembership(ctx context.Context, i *createMembershipInput) (*created[Membership], error) {
	return creation(h.store.Change(ctx, application.Change{Account: i.Body.AccountID, Roles: i.Body.Roles, Key: i.IdempotencyKey}))
}

func (v VersionHeaders) version() int32 {
	n, _ := strconv.ParseInt(strings.Trim(v.IfMatch, "\""), 10, 32)
	return int32(n)
}

func (h handler) updateMembership(ctx context.Context, i *updateMembershipInput) (*result[Membership], error) {
	row, _, err := h.store.Change(ctx, application.Change{Account: i.AccountID, Version: i.version(), Roles: i.Body.Roles})
	return &result[Membership]{Body: row}, problem(err)
}

func (h handler) revokeMembership(ctx context.Context, i *revokeMembershipInput) (*result[Membership], error) {
	row, _, err := h.store.Change(ctx, application.Change{Account: i.AccountID, Version: i.version(), Revoke: true})
	return &result[Membership]{Body: row}, problem(err)
}

func (h handler) listSupportGrants(ctx context.Context, i *PageParams) (*result[SupportGrantPage], error) {
	rows, err := h.store.Grants(ctx)
	if err != nil {
		return nil, problem(err)
	}
	items, next, err := page(rows, *i, func(g SupportGrant) value.ID { return g.ID })
	return &result[SupportGrantPage]{Body: SupportGrantPage{Items: items, NextCursor: next}}, err
}

func (h handler) createSupportGrant(ctx context.Context, i *createSupportGrantInput) (*created[SupportGrant], error) {
	return creation(h.store.CreateGrant(ctx, value.ID{}, application.Grant{Kind: "support", Access: i.Body.Access, Reason: i.Body.Reason, Key: i.IdempotencyKey, Duration: time.Duration(i.Body.Hours) * time.Hour}))
}

func (h handler) createOnboardingGrant(ctx context.Context, i *createOnboardingGrantInput) (*created[SupportGrant], error) {
	return creation(h.store.CreateGrant(ctx, i.UnitID, application.Grant{Kind: "onboarding", Access: "write", Reason: i.Body.Reason, Key: i.IdempotencyKey, Duration: time.Duration(i.Body.Days) * 24 * time.Hour}))
}

func (h handler) getOnboarding(ctx context.Context, i *onboardingInput) (*result[Onboarding], error) {
	now, err := h.store.Onboarding(ctx, i.UnitID)
	return &result[Onboarding]{Body: now}, problem(err)
}

func (h handler) revokeSupportGrant(ctx context.Context, i *revokeSupportGrantInput) (*result[SupportGrant], error) {
	row, err := h.store.RevokeGrant(ctx, i.GrantID)
	return &result[SupportGrant]{Body: row}, problem(err)
}

func (h handler) listBoardMembers(ctx context.Context, i *listBoardMembersInput) (*result[BoardMemberPage], error) {
	rows, err := h.store.Board(ctx, i.FoundationID)
	if err != nil {
		return nil, problem(err)
	}
	items, next, err := page(rows, i.PageParams, func(m BoardMember) value.ID { return m.AccountID })
	return &result[BoardMemberPage]{Body: BoardMemberPage{Items: items, NextCursor: next}}, err
}

func (h handler) revokeBoardMember(ctx context.Context, i *revokeBoardMemberInput) (*result[BoardMember], error) {
	row, err := h.store.RevokeBoard(ctx, i.FoundationID, i.AccountID)
	return &result[BoardMember]{Body: row}, problem(err)
}
