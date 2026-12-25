package application

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

// SetScores keeps one final score per material; nil removes one (FR-010).
func (s *Service) SetScores(ctx context.Context, learner value.ID, version int32, scores map[value.ID]*int32) error {
	me, err := s.School.Caller(ctx, RecordScores)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		l, err := tx.Learner(ctx, learner)
		if err != nil {
			return err
		}
		if err := me.reach(ctx, tx, l.Cohort); err != nil {
			return err
		}
		if l.Version != version {
			return &d.VersionError{Current: l.Version}
		}
		c, err := tx.Cohort(ctx, l.Cohort)
		if err != nil {
			return err
		}
		p, err := tx.Programme(ctx, c.Programme)
		if err != nil {
			return err
		}
		if !p.Teaches(scores) {
			return &d.FieldError{Field: "body.items", Message: "Materi ini tidak ada di program"}
		}
		if err := tx.SaveScores(ctx, l, scores, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.score.update", Target: "course.learner", ID: learner, Fields: map[string]any{"materials": len(scores)}})
	})
}

// Certify issues a certificate with a number and the text as it is today (FR-012).
func (s *Service) Certify(ctx context.Context, learner value.ID) (d.Certificate, error) {
	out := d.Certificate{ID: value.NewID(), Learner: learner}
	me, err := s.office(ctx, CreateCertificate)
	if err != nil {
		return out, err
	}
	out.On = me.Today
	var student value.ID
	if err := s.Store.Within(ctx, func(tx Session) error {
		l, err := tx.Learner(ctx, learner)
		student = l.Student
		return err
	}); err != nil {
		return out, err
	}
	// Other modules answer over their own connection, so they are asked before the learner is held.
	names, err := s.named(ctx, student, me.Today)
	if err != nil {
		return out, err
	}
	return out, s.Store.Within(ctx, func(tx Session) error {
		l, err := tx.Learner(ctx, learner)
		if err != nil {
			return err
		}
		g, err := readGroup(ctx, tx, l.Cohort)
		if err != nil {
			return err
		}
		for _, c := range g.certificates {
			if c.Learner == learner && !c.Cancelled {
				return d.ErrIssued
			}
		}
		if out.Content, err = g.programme.Certify(l, g.programme.Follow(l, g.sessions, g.marks), g.scores[learner]); err != nil {
			return err
		}
		names.into(&out.Content)
		a, err := tx.Accreditation(ctx)
		if err != nil {
			return err
		}
		if out.Kind = g.programme.CertificateKind(a, me.Today); out.Kind == d.Competency {
			out.Content.Accreditation = a.Number
		}
		if out.Number, err = tx.Number(ctx, me.Today); err != nil {
			return err
		}
		if err := tx.AddCertificate(ctx, out, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.certificate.create", Target: "course.certificate", ID: out.ID, Fields: map[string]any{"kind": out.Kind}})
	})
}

// signature is who a certificate is for and which school gives it.
type signature struct {
	who  Person
	head Letterhead
}

func (s *Service) named(ctx context.Context, student value.ID, on value.Date) (out signature, err error) {
	if out.who, err = s.School.Person(ctx, student); err != nil {
		return out, err
	}
	out.head, err = s.School.Letterhead(ctx, on)
	return out, err
}

func (n signature) into(c *d.Content) {
	c.Learner, c.BirthPlace, c.BornOn = n.who.Name, n.who.BirthPlace, n.who.BornOn
	c.School, c.SchoolNumber, c.Address, c.SignedAt = n.head.School, n.head.Number, n.head.Address, n.head.Place
	c.Principal, c.PrincipalNumber = n.head.Principal, n.head.PrincipalNumber
}

// CancelCertificate keeps the certificate with the reason, and lets the office issue another (FR-013).
func (s *Service) CancelCertificate(ctx context.Context, id value.ID, reason string) error {
	me, err := s.office(ctx, WithdrawCertificate)
	if err != nil {
		return err
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return &d.FieldError{Field: "body.reason", Message: "Isi alasannya"}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		c, err := tx.Certificate(ctx, id)
		if err != nil {
			return err
		}
		if c.Cancelled {
			return d.ErrWithdrawn
		}
		if err := tx.CancelCertificate(ctx, id, reason, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.certificate.cancel", Target: "course.certificate", ID: id})
	})
}
