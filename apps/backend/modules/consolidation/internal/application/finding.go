package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// FindingView is a finding on the day it is read.
type FindingView struct {
	d.Finding
	Today value.Date
}

// AddFinding writes a draft that only the office sees.
func (g *Governance) AddFinding(ctx context.Context, key string, audit value.ID, t d.FindingText) (FindingView, bool, error) {
	t, err := t.Clean()
	if err != nil {
		return FindingView{}, false, err
	}
	f, fresh := d.Finding{ID: value.NewID(), Audit: audit, FindingText: t, State: d.FindingDraft, Version: 1}, false
	in, err := g.audit(ctx, audit, true, func(tx Audits, a *AuditView, _ Person) error {
		if a.ClosedOn != nil {
			return d.ErrAuditClosed
		}
		f.Office, f.School = a.Office, a.AuditText.School
		id, added, err := tx.AddFinding(ctx, f, key)
		if err != nil {
			return err
		}
		if fresh = added; added {
			return tx.Record(ctx, findingChange("create", f))
		}
		if f, err = tx.Finding(ctx, id); err == nil && (f.FindingText != t || f.Audit != audit) {
			err = d.ErrKeyReused
		}
		return err
	})
	return FindingView{f, in.Today}, !fresh, err
}

// step moves a finding at the version the caller read. The office does everything but answer.
func (g *Governance) step(ctx context.Context, id value.ID, read int32, done string, byOffice bool, fn func(*d.Finding, value.Date) error) (FindingView, error) {
	me, err := g.Callers.Caller(ctx)
	if err == nil && byOffice && !me.Office {
		err = d.ErrNotOffice
	}
	if err != nil {
		return FindingView{}, err
	}
	var f d.Finding
	err = g.Records.Audits(ctx, true, func(tx Audits) error {
		if f, err = tx.Finding(ctx, id); err != nil {
			return err
		}
		if !byOffice && f.School != me.Unit {
			return d.ErrNotFound
		}
		if err := atVersion(f.Version, read); err != nil {
			return err
		}
		if err := fn(&f, me.Today); err != nil {
			return err
		}
		if err := tx.SaveFinding(ctx, f); err != nil {
			return err
		}
		return tx.Record(ctx, findingChange(done, f))
	})
	return FindingView{f, me.Today}, err
}

func (g *Governance) ChangeFinding(ctx context.Context, id value.ID, read int32, t d.FindingText) (FindingView, error) {
	return g.step(ctx, id, read, "update", true, func(f *d.Finding, _ value.Date) error { return f.Change(t) })
}

func (g *Governance) SendFinding(ctx context.Context, id value.ID, read int32) (FindingView, error) {
	return g.step(ctx, id, read, "send", true, func(f *d.Finding, today value.Date) error { return f.Send(today) })
}

// AnswerFinding is the only step of the school.
func (g *Governance) AnswerFinding(ctx context.Context, id value.ID, read int32, answer string) (FindingView, error) {
	return g.step(ctx, id, read, "answer", false, func(f *d.Finding, today value.Date) error { return f.Reply(answer, today) })
}

// DecideFinding settles an answer, or returns it with a reason.
func (g *Governance) DecideFinding(ctx context.Context, id value.ID, read int32, accept bool, reason string) (FindingView, error) {
	return g.step(ctx, id, read, "decide", true, func(f *d.Finding, _ value.Date) error {
		if accept {
			return f.Accept()
		}
		return f.Return(reason)
	})
}

func (g *Governance) WithdrawFinding(ctx context.Context, id value.ID, read int32, reason string) (FindingView, error) {
	return g.step(ctx, id, read, "withdraw", true, func(f *d.Finding, _ value.Date) error { return f.Withdraw(reason) })
}

func findingChange(done string, f d.Finding) Change {
	return Change{Action: "consolidation.finding." + done, Target: "consolidation.finding", ID: f.ID, Fields: map[string]any{"state": string(f.State), "auditId": f.Audit.String()}}
}
