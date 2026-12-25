// Package http serves the view of a foundation.
package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/application"
)

// Handler serves the overview and the governance of a foundation. It has no service until the module has a database.
type Handler struct {
	service    *application.Service
	governance *application.Governance
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, g *application.Governance) Handler { return Handler{s, g} }

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

type foundationInput struct {
	FoundationID value.ID `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are read."`
}

type UnitAttendance struct {
	Day     value.Date `json:"day" format:"date" maxLength:"10" doc:"Last day with a register."`
	Present int64      `json:"present" format:"int64" minimum:"0" maximum:"1000000"`
	Counted int64      `json:"counted" format:"int64" minimum:"0" maximum:"1000000" doc:"Pupils in the registers of that day."`
}

type UnitFees struct {
	Billed   value.Rupiah `json:"billed" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"This month."`
	Received value.Rupiah `json:"received" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"This month, for bills of any month."`
	Unpaid   value.Rupiah `json:"unpaid" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"All bills."`
}

type UnitPulse struct {
	UnitID        value.ID        `json:"unitId" format:"uuid" maxLength:"36"`
	Name          string          `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Level         string          `json:"level" maxLength:"20" pattern:"^[a-z_]+$"`
	Pupils        int64           `json:"pupils" format:"int64" minimum:"0" maximum:"1000000"`
	Staff         int64           `json:"staff" format:"int64" minimum:"0" maximum:"1000000"`
	Attendance    *UnitAttendance `json:"attendance,omitempty" doc:"Absent without a register in the last two weeks."`
	Savings       *value.Rupiah   `json:"savings,omitempty" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991" doc:"What the unit holds for pupils. Absent when it keeps no savings."`
	Fees          *UnitFees       `json:"fees,omitempty" doc:"Absent when the unit bills no fees here."`
	UnlockedSince *value.Date     `json:"unlockedSince,omitempty" format:"date" maxLength:"10" doc:"First day before today whose cash is not closed."`
}

type UnitsOverview struct {
	Today value.Date  `json:"today" format:"date" maxLength:"10"`
	Month value.Date  `json:"month" format:"date" maxLength:"10" doc:"First day of the month the fees cover."`
	Units []UnitPulse `json:"units" maxItems:"200" nullable:"false"`
}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "consolidation", Title: "Cendekia Consolidation API", Description: "A foundation's units side by side, and its profile, policies and internal audits.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "consolidation", Description: "The view of a foundation."}}, Contracts: h.contracts}
}

func (h Handler) contracts(c app.Contracts) {
	app.Handle[foundationInput, app.PrivateBody[UnitsOverview]](c, "foundation", "consolidation.overview.read", huma.Operation{
		OperationID: "getFoundationOverview", Method: "GET", Path: "/foundation/overview", Summary: "Read every unit of a foundation today",
		Description: "Totals only. Units that are not in the view of their foundation are left out. Problems: consolidation-unavailable.",
	}, h.overview)
	h.governanceContracts(c)
	h.auditContracts(c)
}

func (h Handler) overview(ctx context.Context, _ *foundationInput) (*app.PrivateBody[UnitsOverview], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	o, err := h.service.Overview(ctx)
	if err != nil {
		return nil, app.Failure(503, "Ringkasan yayasan belum bisa dibaca", err)
	}
	out := UnitsOverview{Today: o.Today, Month: o.Month, Units: make([]UnitPulse, len(o.Units))}
	for i, u := range o.Units {
		out.Units[i] = pulse(u)
	}
	return app.Private(out), nil
}

func pulse(u application.Pulse) UnitPulse {
	out := UnitPulse{UnitID: u.ID, Name: u.Name, Level: u.Level, Pupils: u.Pupils, Staff: u.Staff, Savings: u.Savings, UnlockedSince: u.UnlockedSince}
	if a := u.Attendance; a != nil {
		out.Attendance = &UnitAttendance{Day: a.Day, Present: a.Present, Counted: a.Counted}
	}
	if f := u.Fees; f != nil {
		out.Fees = &UnitFees{Billed: f.Billed, Received: f.Received, Unpaid: f.Unpaid}
	}
	return out
}
