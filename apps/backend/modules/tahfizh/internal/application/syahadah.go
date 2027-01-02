package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/tahfizh/internal/domain"
)

var (
	ErrPrincipal  = errors.New("tahfizh: principal required")
	ErrSigner     = errors.New("tahfizh: incomplete signatory")
	ErrIneligible = errors.New("tahfizh: exam not eligible")
	ErrChanged    = errors.New("tahfizh: review out of date")
	ErrActive     = errors.New("tahfizh: cancel certificate first")
	ErrNumber     = errors.New("tahfizh: number already issued")
)

type Signer struct{ School, Principal, StaffNumber string }

type Paper struct {
	ID, Exam, Student value.ID
	Edition           int32
	Number, Pupil     string
	Signer
	Subject          string
	Mark             int32
	HeldOn, IssuedOn value.Date
	Reason, Review   string
}

type CertificateSession interface {
	LockExam(ctx context.Context, id value.ID) (d.Exam, error)
	Latest(ctx context.Context, exam value.ID) (Paper, error)
	ByNumber(ctx context.Context, number string) (Paper, error)
	ByKey(ctx context.Context, key string) (Paper, error)
	Issue(ctx context.Context, p Paper, by Caller, key string) (Paper, error)
	Cancel(ctx context.Context, id value.ID, by Caller, reason string) error
}

func (s *Service) Review(ctx context.Context, id value.ID) (Paper, error) {
	me, err := s.School.Principal(ctx, ReadProgress)
	if err != nil {
		return Paper{}, err
	}
	p, err := s.prepare(ctx, id, me)
	if err != nil {
		return Paper{}, err
	}
	return p, s.School.Seen(ctx, "reviewSyahadah", []value.ID{p.Student})
}

func (s *Service) prepare(ctx context.Context, id value.ID, me Caller) (Paper, error) {
	var p Paper
	err := s.Store.Within(ctx, func(tx Session) error {
		e, err := tx.Exam(ctx, id)
		if err != nil {
			return err
		}
		if !e.Passed || e.Voided {
			return ErrIneligible
		}
		last, err := tx.Latest(ctx, id)
		if err != nil {
			return err
		}
		if last.Number != "" && last.Reason == "" {
			p = last
			return nil
		}
		p = Paper{Exam: id, Student: e.Student, Edition: last.Edition + 1, Mark: e.Mark, HeldOn: e.On, IssuedOn: me.Today}
		p.Subject, err = examSubject(ctx, tx, e)
		return err
	})
	if err != nil || p.Number != "" {
		return p, err
	}
	pupils, err := s.School.Students(ctx, []value.ID{p.Student})
	if err != nil {
		return Paper{}, err
	}
	if len(pupils) != 1 || strings.TrimSpace(pupils[0].Name) == "" {
		return Paper{}, d.ErrNotFound
	}
	p.Pupil = pupils[0].Name
	if p.Signer, err = s.School.Signer(ctx, me.Today); err != nil {
		return Paper{}, err
	}
	if !p.hasSigner() {
		return Paper{}, ErrSigner
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return Paper{}, fmt.Errorf("encode review: %w", err)
	}
	p.Review = fmt.Sprintf("%x", sha256.Sum256(raw))
	return p, nil
}

func (s Signer) hasSigner() bool {
	return strings.TrimSpace(s.Principal) != "" && strings.TrimSpace(s.StaffNumber) != "" && strings.TrimSpace(s.School) != ""
}

func examSubject(ctx context.Context, tx BookSession, e d.Exam) (string, error) {
	if e.Book == nil {
		if e.LastJuz == e.FirstJuz {
			return fmt.Sprintf("Juz %d", e.FirstJuz), nil
		}
		return fmt.Sprintf("Juz %d–%d", e.FirstJuz, e.LastJuz), nil
	}
	books, err := tx.Books(ctx)
	if err != nil {
		return "", err
	}
	for _, b := range books {
		if b.ID == *e.Book {
			return b.Name, nil
		}
	}
	return "", d.ErrNotFound
}

func (s *Service) Issue(ctx context.Context, id value.ID, review, key string) (Paper, bool, error) {
	me, err := s.School.Principal(ctx, UpdateProgress)
	if err != nil {
		return Paper{}, false, err
	}
	draft, prepareErr := s.prepare(ctx, id, me)
	var out Paper
	var replay bool
	err = s.Store.Within(ctx, func(tx Session) error {
		e, err := tx.LockExam(ctx, id)
		if err != nil {
			return err
		}
		prior, err := tx.ByKey(ctx, key)
		if err != nil {
			return err
		}
		if prior.Number != "" {
			if prior.Exam != id || prior.Review != review {
				return d.ErrKeyReused
			}
			out, replay = prior, true
			return nil
		}
		if prepareErr != nil {
			return prepareErr
		}
		if e.Voided || !e.Passed {
			return ErrIneligible
		}
		last, err := tx.Latest(ctx, id)
		if err != nil {
			return err
		}
		if draft.Number != "" || draft.Review != review || draft.Edition != last.Edition+1 {
			return ErrChanged
		}
		if out, err = tx.Issue(ctx, draft, me, key); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "tahfizh.syahadah.issue", Target: "tahfizh.syahadah", ID: out.ID,
			Redacted: []string{"examId", "studentId", "edition", "number", "pupil", "school", "principal",
				"staffNumber", "subject", "mark", "heldOn", "issuedOn", "issuedBy", "issuedAt"}})
	})
	return out, replay, err
}

func (s *Service) Find(ctx context.Context, number string) (Paper, error) {
	if _, err := s.School.Principal(ctx, ReadProgress); err != nil {
		return Paper{}, err
	}
	var p Paper
	err := s.Store.Within(ctx, func(tx Session) error {
		var err error
		p, err = tx.ByNumber(ctx, number)
		return err
	})
	if err != nil {
		return Paper{}, err
	}
	return p, s.School.Seen(ctx, "findSyahadah", []value.ID{p.Student})
}

func (s *Service) Cancel(ctx context.Context, id value.ID, reason string) error {
	me, err := s.School.Principal(ctx, UpdateProgress)
	if err != nil {
		return err
	}
	text, err := d.VoidText(reason)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := tx.Cancel(ctx, id, me, text); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "tahfizh.syahadah.cancel", Target: "tahfizh.syahadah", ID: id,
			Redacted: []string{"cancelledAt", "cancelledBy", "reason"}})
	})
}

func (f *Family) Paper(ctx context.Context, id value.ID) (Paper, error) {
	if _, err := f.School.Open(ctx); err != nil {
		return Paper{}, err
	}
	p, err := f.Store.ChildPaper(ctx, id)
	if err != nil {
		return Paper{}, err
	}
	return p, f.School.Seen(ctx, "getChildSyahadah")
}
