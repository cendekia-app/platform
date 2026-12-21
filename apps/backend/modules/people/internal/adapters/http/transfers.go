package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

func (h *Students) transferStudentOut(ctx context.Context, in *versionedStudent[TransferOutRequest]) (*result[Student], error) {
	if err := h.allow(ctx, "transfer", &in.StudentID, true); err != nil {
		return nil, err
	}
	d := in.Body.Destination
	s, err := h.Transfers.ChangeEnrollment(ctx, application.Departure{Student: in.StudentID, Version: version(in.IfMatch), On: in.Body.EffectiveOn, Destination: d.UnitID.Value, School: get(d.SchoolName), NPSN: get(d.NPSN), Note: get(in.Body.Note)}, h.Clock.Now())
	return h.detail(ctx, "transferStudentOut", s, err)
}
func (h *Students) reinstateStudent(ctx context.Context, in *versionedStudent[ReinstateRequest]) (*result[Student], error) {
	if err := h.allow(ctx, "reinstate", &in.StudentID, true); err != nil {
		return nil, err
	}
	s, err := h.Transfers.ChangeEnrollment(ctx, application.Departure{Student: in.StudentID, Version: version(in.IfMatch), Reinstate: true, Note: in.Body.Reason}, h.Clock.Now())
	return h.detail(ctx, "reinstateStudent", s, err)
}

// listTransferUnits names the units a transfer can involve. An operator is usually a member of one unit only, so
// their own unit list cannot answer this.
func (h *Students) listTransferUnits(ctx context.Context, _ *struct{}) (*result[TransferUnitPage], error) {
	if err := h.allowUnit(ctx, "people.transfer.read", false); err != nil {
		return nil, err
	}
	if h.Peers == nil {
		return nil, studentError(application.ErrUnavailable)
	}
	units, err := h.Peers.TransferUnits(ctx)
	if err != nil {
		return nil, studentError(err)
	}
	page := TransferUnitPage{Items: make([]TransferUnit, len(units))}
	for i, u := range units {
		page.Items[i] = TransferUnit{ID: u.ID, Name: u.Name}
	}
	return &result[TransferUnitPage]{page}, nil
}

func offer(o application.Offer) IncomingTransfer {
	return IncomingTransfer{IncomingTransferSummary: IncomingTransferSummary{ID: o.ID, SourceUnitID: o.Source, Status: o.Status, EffectiveOn: o.On, StudentName: optional(o.Name), StudentNISN: optional(o.NISN), GuardianCount: o.Guardians, AcceptedStudentID: o.Accepted, ExpiresAt: o.Expires, CreatedAt: o.Created, Version: o.Version}, StudentBirthDate: optional(o.Birth)}
}
func (h *Students) listIncomingTransfers(ctx context.Context, in *listIncomingTransfersInput) (*result[IncomingTransferPage], error) {
	if err := h.allowUnit(ctx, "people.transfer.read", false); err != nil {
		return nil, err
	}
	rows, next, err := h.Transfers.Incoming(ctx, nil, in.Status, in.Cursor, in.Limit, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	page := IncomingTransferPage{Items: make([]IncomingTransferSummary, len(rows)), NextCursor: optional(next)}
	ids := make([]value.ID, len(rows))
	for i, o := range rows {
		page.Items[i] = offer(o).IncomingTransferSummary
		ids[i] = o.ID
	}
	if err := h.sensitive(ctx, "listIncomingTransfers", "transfer", ids); err != nil {
		return nil, err
	}
	return &result[IncomingTransferPage]{page}, nil
}
func (h *Students) getIncomingTransfer(ctx context.Context, in *TransferPath) (*result[IncomingTransfer], error) {
	if err := h.allowUnit(ctx, "people.transfer.read", false); err != nil {
		return nil, err
	}
	rows, _, err := h.Transfers.Incoming(ctx, &in.TransferID, "", "", 1, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	if err := h.sensitive(ctx, "getIncomingTransfer", "transfer", []value.ID{in.TransferID}); err != nil {
		return nil, err
	}
	return &result[IncomingTransfer]{offer(rows[0])}, nil
}
func (h *Students) acceptIncomingTransfer(ctx context.Context, in *acceptTransferInput) (*result[Student], error) {
	if err := h.allowUnit(ctx, "people.transfer.accept", true); err != nil {
		return nil, err
	}
	_, s, err := h.Transfers.Decide(ctx, application.Decision{ID: in.TransferID, Key: in.Key, On: in.Body.EffectiveOn, NIS: get(in.Body.NIS)}, h.Clock.Now())
	return h.detail(ctx, "acceptIncomingTransfer", s, err)
}
func (h *Students) declineIncomingTransfer(ctx context.Context, in *declineTransferInput) (*result[IncomingTransfer], error) {
	if err := h.allowUnit(ctx, "people.transfer.decline", true); err != nil {
		return nil, err
	}
	o, _, err := h.Transfers.Decide(ctx, application.Decision{ID: in.TransferID, Version: version(in.IfMatch), Reason: in.Body.Reason}, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	return &result[IncomingTransfer]{offer(o)}, nil
}
