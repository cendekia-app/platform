package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// AuditView is an audit with the findings that its reader may see.
type AuditView struct {
	d.Audit
	School   Unit
	Findings []d.Finding
	Today    value.Date
}

// Late counts the findings that nobody settled in time.
func (a AuditView) Late() int {
	n := 0
	for _, f := range a.Findings {
		if f.Late(a.Today) {
			n++
		}
	}
	return n
}

// AuditPage is what a unit reads.
type AuditPage struct {
	Items []AuditView
	// Schools can be audited. Empty in a unit that is not the office.
	Schools []Unit
	Me      Person
}

func sent(findings []d.Finding) []d.Finding {
	out := []d.Finding{}
	for _, f := range findings {
		if f.SentOn != nil {
			out = append(out, f)
		}
	}
	return out
}

func (g *Governance) audits(ctx context.Context, units map[value.ID]Unit, today value.Date) ([]AuditView, error) {
	var out []AuditView
	err := g.Records.Audits(ctx, false, func(tx Audits) error {
		rows, err := tx.Audits(ctx)
		if err != nil {
			return err
		}
		ids := make([]value.ID, len(rows))
		for i, a := range rows {
			ids[i] = a.ID
		}
		findings, err := tx.Findings(ctx, ids...)
		if err != nil {
			return err
		}
		of := map[value.ID][]d.Finding{}
		for _, f := range findings {
			of[f.Audit] = append(of[f.Audit], f)
		}
		for _, a := range rows {
			out = append(out, AuditView{Audit: a, School: units[a.School], Findings: of[a.ID], Today: today})
		}
		return nil
	})
	return out, err
}

// Audits lists the audits of the unit, the newest first. A school does not see an audit that has not begun.
func (g *Governance) Audits(ctx context.Context) (AuditPage, error) {
	out := AuditPage{Items: []AuditView{}, Schools: []Unit{}}
	me, units, err := g.beside(ctx)
	if out.Me = me; err != nil {
		return out, err
	}
	out.Schools = schools(me, units)
	rows, err := g.audits(ctx, units, me.Today)
	for _, a := range rows {
		if me.Office || a.KnownToSchool(a.Findings, me.Today) {
			out.Items = append(out.Items, a)
		}
	}
	return out, err
}

// Audit reads one audit.
func (g *Governance) Audit(ctx context.Context, id value.ID) (AuditView, error) {
	return g.audit(ctx, id, false, func(Audits, *AuditView, Person) error { return nil })
}

// audit reads one audit with its findings, runs a step on it and returns it as it is after.
func (g *Governance) audit(ctx context.Context, id value.ID, write bool, step func(Audits, *AuditView, Person) error) (AuditView, error) {
	me, units, err := g.beside(ctx)
	if err == nil && write && !me.Office {
		err = d.ErrNotOffice
	}
	out := AuditView{Today: me.Today}
	if err != nil {
		return out, err
	}
	err = g.Records.Audits(ctx, write, func(tx Audits) error {
		read := tx.Audit
		if write {
			read = tx.HoldAudit
		}
		if out.Audit, err = read(ctx, id); err != nil {
			return err
		}
		if out.Findings, err = tx.Findings(ctx, id); err != nil {
			return err
		}
		if !me.Office && !out.KnownToSchool(out.Findings, me.Today) {
			return d.ErrNotFound
		}
		out.School = units[out.AuditText.School]
		return step(tx, &out, me)
	})
	return out, err
}

// PlanAudit adds an audit of one school.
func (g *Governance) PlanAudit(ctx context.Context, key string, t d.AuditText) (AuditView, bool, error) {
	me, units, err := g.beside(ctx)
	if err == nil && !me.Office {
		err = d.ErrNotOffice
	}
	if err != nil {
		return AuditView{}, false, err
	}
	if t, err = t.Clean(); err != nil {
		return AuditView{}, false, err
	}
	if _, known := units[t.School]; !known || t.School == me.Unit {
		return AuditView{}, false, &d.FieldError{Field: "body.schoolId", Message: "Pilih lembaga di yayasan ini"}
	}
	a, fresh := d.Audit{ID: value.NewID(), Office: me.Unit, AuditText: t, Version: 1}, false
	err = g.Records.Audits(ctx, true, func(tx Audits) error {
		id, added, err := tx.AddAudit(ctx, a, key)
		if err != nil {
			return err
		}
		if fresh = added; added {
			return tx.Record(ctx, auditChange("create", a))
		}
		if a, err = tx.Audit(ctx, id); err == nil && a.AuditText != t {
			err = d.ErrKeyReused
		}
		return err
	})
	return AuditView{Audit: a, School: units[t.School], Findings: []d.Finding{}, Today: me.Today}, !fresh, err
}

func (g *Governance) ChangeAudit(ctx context.Context, id value.ID, read int32, t d.AuditText) (AuditView, error) {
	return g.saveAudit(ctx, id, read, "update", func(a *AuditView, _ Person) error { return a.Change(t) })
}

// CloseAudit ends an audit whose findings are all done.
func (g *Governance) CloseAudit(ctx context.Context, id value.ID, read int32, conclusion string) (AuditView, error) {
	return g.saveAudit(ctx, id, read, "close", func(a *AuditView, me Person) error { return a.Close(a.Findings, conclusion, me.Today) })
}

func (g *Governance) saveAudit(ctx context.Context, id value.ID, read int32, done string, step func(*AuditView, Person) error) (AuditView, error) {
	return g.audit(ctx, id, true, func(tx Audits, a *AuditView, me Person) error {
		if err := atVersion(a.Version, read); err != nil {
			return err
		}
		if err := step(a, me); err != nil {
			return err
		}
		if err := tx.SaveAudit(ctx, a.Audit); err != nil {
			return err
		}
		return tx.Record(ctx, auditChange(done, a.Audit))
	})
}

func auditChange(done string, a d.Audit) Change {
	return Change{Action: "consolidation.audit." + done, Target: "consolidation.audit", ID: a.ID, Fields: map[string]any{"schoolId": a.School.String()}}
}
