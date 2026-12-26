package http

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func (h *Students) guardianAccess(ctx context.Context, permission string, child *value.ID, write bool) error {
	if h.Guardians == nil || h.Core == nil || h.Access == nil || h.Clock == nil {
		return studentError(application.ErrUnavailable)
	}
	if err := h.Core.Check(ctx, "core", write); err != nil {
		return studentError(err)
	}
	if h.Audit == nil {
		return studentError(application.ErrAudit)
	}
	if permission != "" {
		if err := h.Access.Can(ctx, "people.guardian"+permission, access.Target{StudentID: child, On: h.today()}); err != nil {
			return studentError(err)
		}
	}
	return nil
}

func (h *Students) canAttest(ctx context.Context) bool {
	scope, ok := tenancy.From(ctx)
	return ok && scope.Support == "" && scope.SupportGrantID == (value.ID{}) && h.Access.Can(ctx, "people.guardian_link.update", access.Target{}) == nil
}

func (h *Students) sensitive(ctx context.Context, operation, target string, ids []value.ID) error {
	var count int32
	for range ids {
		count++
	}
	if len(ids) > 0 && (h.Audit == nil || h.Audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: "people." + target, TargetIDs: ids, TargetCount: count}) != nil) {
		return studentError(application.ErrAudit)
	}
	return nil
}

func guardianSummary(g application.Guardian) GuardianSummary {
	return GuardianSummary{ID: g.ID, FullName: g.Name, Version: g.Version, PINStatus: PINStatus(g.PINStatus), LinkedStudentCount: g.Count}
}

func linkBody(l application.Link, authority bool) GuardianLink {
	out := GuardianLink{ID: l.ID, GuardianID: l.Guardian, StudentID: l.Student, GuardianName: optional(l.GuardianName), StudentName: optional(l.ChildName), IsPrimary: l.Primary, Relationship: Relationship(l.Relationship), Version: l.Version, StartedAt: l.Started, EndedAt: l.Ended}
	if authority {
		out.AuthorityStatus = optional(l.Status)
		out.AuthorityID = l.AuthorityID
		out.AuthorityDocument, out.AuthorityCheckedAt, out.AuthorityUntil = l.Document, l.Checked, l.Until
	}
	return out
}

func guardianWriteError(err error) error {
	if errors.Is(err, domain.ErrIdempotencyKeyReused) {
		return &app.ProblemDetails{Type: "https://cendekia.app/problems/idempotency-key-reused", Title: "Kunci idempotensi sudah dipakai", Status: 422}
	}
	return studentError(err)
}

func (h *Students) guardianDetail(ctx context.Context, g application.Guardian, operation string) (*result[Guardian], error) {
	out := Guardian{GuardianSummary: guardianSummary(g), NIKMasked: optional(g.MaskedNIK), Phone: optional(g.Phone), Email: optional(g.Email), PINLockedUntil: g.LockedUntil, Links: []GuardianLink{}}
	show := h.canAttest(ctx)
	for _, link := range g.Links {
		err := h.Access.Can(ctx, "people.guardian.read", access.Target{StudentID: &link.Student, On: h.today()})
		if errors.Is(err, access.ErrNotFound) || errors.Is(err, access.ErrForbidden) {
			continue
		}
		if err != nil {
			return nil, studentError(err)
		}
		if len(out.Links) < 20 {
			out.Links = append(out.Links, linkBody(link, show))
		}
	}
	out.LinkedStudentCount = 0
	for range out.Links {
		out.LinkedStudentCount++
	}
	if out.LinkedStudentCount == 0 {
		return nil, studentError(domain.ErrNotFound)
	}
	if err := h.sensitive(ctx, operation, "guardian", []value.ID{g.ID}); err != nil {
		return nil, err
	}
	return &result[Guardian]{out}, nil
}

func (h *Students) listGuardians(ctx context.Context, in *listGuardiansInput) (*result[GuardianSummaryPage], error) {
	if err := h.guardianAccess(ctx, ".list", nil, false); err != nil {
		return nil, err
	}
	if in.Authority != "" && !h.canAttest(ctx) {
		return nil, studentError(access.ErrForbidden)
	}
	rows, next, err := h.Guardians.ListGuardians(ctx, application.GuardianFilter{Name: in.Q, Cursor: in.Cursor, Limit: in.Limit, Unverified: in.Authority != ""}, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	page := GuardianSummaryPage{Items: make([]GuardianSummary, len(rows)), NextCursor: optional(next)}
	for i, g := range rows {
		page.Items[i] = guardianSummary(g)
	}
	return &result[GuardianSummaryPage]{page}, nil
}

func (h *Students) getGuardian(ctx context.Context, in *GuardianPath) (*result[Guardian], error) {
	if err := h.guardianAccess(ctx, "", nil, false); err != nil {
		return nil, err
	}
	g, err := h.Guardians.FindGuardian(ctx, in.GuardianID, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	return h.guardianDetail(ctx, g, "getGuardian")
}

func (h *Students) createGuardian(ctx context.Context, in *createGuardianInput) (*result[Guardian], error) {
	b := in.Body
	if err := h.guardianAccess(ctx, ".create", &b.Link.StudentID, true); err != nil {
		return nil, err
	}
	g, err := h.Guardians.EditGuardian(ctx, application.GuardianEdit{Key: in.Key, Name: &b.FullName, NIK: b.NIK.Value, Email: b.Email.Value, Phone: b.Phone.Value, Acknowledge: get(b.AcknowledgePossibleDuplicate), First: application.LinkEdit{Student: b.Link.StudentID, Primary: &b.Link.IsPrimary, Relationship: string(b.Link.Relationship)}}, h.Clock.Now())
	if err != nil {
		return nil, guardianWriteError(err)
	}
	out, err := h.guardianDetail(ctx, g, "createGuardian")
	if err != nil {
		return nil, err
	}
	in.replayed(g.Replayed)
	return out, nil
}

func (h *Students) updateGuardian(ctx context.Context, in *updateGuardianInput) (*result[Guardian], error) {
	if err := h.guardianAccess(ctx, ".update", nil, true); err != nil {
		return nil, err
	}
	b := in.Body
	g, err := h.Guardians.EditGuardian(ctx, application.GuardianEdit{ID: in.GuardianID, Version: version(in.IfMatch), Name: b.FullName.Value, NIK: patch(b.NIK), Email: patch(b.Email), Phone: patch(b.Phone)}, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	return h.guardianDetail(ctx, g, "updateGuardian")
}

func (h *Students) matchGuardians(ctx context.Context, in *matchGuardiansInput) (*result[GuardianMatchList], error) {
	if err := h.guardianAccess(ctx, ".match", nil, false); err != nil {
		return nil, err
	}
	rows, err := h.Guardians.MatchGuardians(ctx, get(in.Body.NIK), get(in.Body.Phone), h.Clock.Now())
	if err != nil {
		var limit *application.MatchLimit
		if errors.As(err, &limit) && in.response != nil {
			in.response.SetHeader("Retry-After", strconv.Itoa(limit.Seconds))
		}
		return nil, studentError(err)
	}
	ids := make([]value.ID, len(rows))
	out := GuardianMatchList{Items: make([]GuardianMatch, len(rows))}
	for i, m := range rows {
		ids[i] = m.Target
		out.Items[i] = GuardianMatch{MatchToken: m.Token, MaskedName: m.Name, LinkedInThisUnit: m.ID != nil, GuardianID: m.ID}
	}
	if err := h.sensitive(ctx, "matchGuardians", "guardian", ids); err != nil {
		return nil, err
	}
	return &result[GuardianMatchList]{out}, nil
}

func (h *Students) listStudentGuardians(ctx context.Context, in *listStudentGuardiansInput) (*result[GuardianLinkPage], error) {
	if err := h.guardianAccess(ctx, ".read", &in.StudentID, false); err != nil {
		return nil, err
	}
	rows, err := h.Guardians.StudentLinks(ctx, in.StudentID, in.IncludeEnded, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	if in.Cursor != "" {
		i := slices.IndexFunc(rows, func(l application.Link) bool { return l.ID.String() == in.Cursor })
		if i < 0 {
			return nil, studentError(&domain.FieldError{Location: "query.cursor", Message: "Muat ulang daftar"})
		}
		rows = rows[i+1:]
	}
	out := GuardianLinkPage{Items: []GuardianLink{}}
	show := h.canAttest(ctx)
	for i, l := range rows {
		if i == int(in.Limit) {
			out.NextCursor = optional(rows[i-1].ID.String())
			break
		}
		out.Items = append(out.Items, linkBody(l, show))
	}
	return &result[GuardianLinkPage]{out}, nil
}

func (h *Students) writeLink(ctx context.Context, e application.LinkEdit, headers *guardianResponseHeaders) (*result[GuardianLink], error) {
	l, err := h.Guardians.EditLink(ctx, e, h.Clock.Now())
	if err != nil {
		return nil, guardianWriteError(err)
	}
	if headers != nil {
		headers.replayed(l.Replayed)
	}
	return &result[GuardianLink]{linkBody(l, h.canAttest(ctx))}, nil
}

func (h *Students) linkGuardian(ctx context.Context, in *linkGuardianInput) (*result[GuardianLink], error) {
	if err := h.guardianAccess(ctx, "_link.create", &in.StudentID, true); err != nil {
		return nil, err
	}
	b := in.Body
	return h.writeLink(ctx, application.LinkEdit{Key: in.Key, Student: in.StudentID, Guardian: get(b.GuardianID), Token: get(b.MatchToken), Primary: &b.IsPrimary, Relationship: string(b.Relationship)}, &in.guardianResponseHeaders)
}

func (h *Students) updateGuardianLink(ctx context.Context, in *updateGuardianLinkInput) (*result[GuardianLink], error) {
	if err := h.guardianAccess(ctx, "_link.update", nil, true); err != nil {
		return nil, err
	}
	b := in.Body
	e := application.LinkEdit{ID: in.LinkID, Version: version(in.IfMatch), Relationship: string(get(b.Relationship)), Primary: b.IsPrimary.Value}
	if b.Authority.Value != nil || get(b.RevokeAuthority) {
		if !h.canAttest(ctx) {
			return nil, studentError(access.ErrForbidden)
		}
		staff, err := h.Access.CurrentStaff(ctx)
		if err != nil {
			return nil, studentError(err)
		}
		a := &application.Authority{Verifier: staff, Revoke: get(b.RevokeAuthority)}
		if x := b.Authority.Value; x != nil {
			a.Basis, a.From, a.Document = x.Basis, x.ValidFrom, get(x.Document)
			a.Evidence, a.SeenOn = get(x.EvidenceRef), get(x.SeenOn)
			if x.ValidUntil.Value != nil {
				d, err := value.ParseDate(get(x.ValidUntil))
				if err != nil {
					return nil, studentError(application.ErrEvidence)
				}
				a.Until = &d
			}
		}
		e.Authority = a
	}
	return h.writeLink(ctx, e, nil)
}

func (h *Students) endGuardianLink(ctx context.Context, in *endGuardianLinkInput) (*result[GuardianLink], error) {
	if err := h.guardianAccess(ctx, "_link.end", nil, true); err != nil {
		return nil, err
	}
	return h.writeLink(ctx, application.LinkEdit{ID: in.LinkID, Version: version(in.IfMatch), Reason: in.Body.Reason}, nil)
}

func (h *Students) writePIN(ctx context.Context, id value.ID, b SetPINRequest, check, key string, headers *guardianResponseHeaders) (*result[PINState], error) {
	action := ".set_pin"
	if check != "" {
		action = ".reset_pin"
	}
	if err := h.guardianAccess(ctx, action, nil, true); err != nil {
		return nil, err
	}
	receipt, err := h.Guardians.SetPIN(ctx, id, key, b.PIN, b.PINConfirmation, check, h.Clock.Now())
	if err != nil {
		return nil, guardianWriteError(err)
	}
	headers.replayed(receipt.Replayed)
	return &result[PINState]{PINState{GuardianID: id, PINStatus: "active", SetAt: &receipt.SetAt}}, nil
}

func (h *Students) setGuardianPin(ctx context.Context, in *pinInput[SetPINRequest]) (*result[PINState], error) {
	return h.writePIN(ctx, in.GuardianID, in.Body, "", in.Key, &in.guardianResponseHeaders)
}

func (h *Students) resetGuardianPin(ctx context.Context, in *pinInput[ResetPINRequest]) (*result[PINState], error) {
	return h.writePIN(ctx, in.GuardianID, in.Body.SetPINRequest, in.Body.IdentityCheck, in.Key, &in.guardianResponseHeaders)
}
