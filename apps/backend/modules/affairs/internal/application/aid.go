package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

const (
	readAid  = "affairs.aid.read"
	writeAid = "affairs.aid.update"
	// aidTarget names records in the logs. The pupil stays out of them: who receives aid tells what a family earns.
	aidTarget = "affairs.aid_record"
)

// Identity is what the register shows of a pupil, to match an official result by NISN.
type Identity struct{ Name, NISN string }

// Aided is a record with its pupil.
type Aided struct {
	d.AidRecord
	Pupil Identity
}

type AidPage struct {
	Items []Aided
	More  bool
}

// AidRegister is the aid records of the caller's own unit.
type AidRegister interface {
	Trail
	AidPage(ctx context.Context, before value.ID, limit int) ([]d.AidRecord, error)
	AidRecord(ctx context.Context, id value.ID) (d.AidRecord, error)
	MatchCheckedNISN(ctx context.Context, student value.ID, expected string) (bool, error)
	// AddAidRecord refuses a second record of the same pupil, source and period.
	AddAidRecord(ctx context.Context, a d.AidRecord, key value.Submission) (value.ID, bool, error)
	SaveAidRecord(ctx context.Context, a d.AidRecord) error
}

func (s *Service) aided(ctx context.Context, rows []d.AidRecord) ([]Aided, error) {
	ids := make([]value.ID, len(rows))
	for i, r := range rows {
		ids[i] = r.Student
	}
	pupils, err := s.School.Identities(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Aided, len(rows))
	for i, r := range rows {
		out[i] = Aided{AidRecord: r, Pupil: pupils[r.Student]}
	}
	return out, nil
}

// AidRecords lists the register, the newest proposal entry first, and logs the read.
func (s *Service) AidRecords(ctx context.Context, before value.ID, limit int) (AidPage, error) {
	if _, err := s.School.Caller(ctx, readAid); err != nil {
		return AidPage{}, err
	}
	var rows []d.AidRecord
	if err := s.Store.Aid(ctx, false, func(tx AidRegister) (e error) {
		rows, e = tx.AidPage(ctx, before, limit+1)
		return e
	}); err != nil {
		return AidPage{}, err
	}
	out := AidPage{More: len(rows) > limit}
	var err error
	if out.Items, err = s.aided(ctx, rows[:min(limit, len(rows))]); err != nil {
		return AidPage{}, err
	}
	ids := make([]value.ID, len(out.Items))
	for i, r := range out.Items {
		ids[i] = r.ID
	}
	return out, s.School.Seen(ctx, "listAidRecords", aidTarget, ids)
}

func (s *Service) oneAided(ctx context.Context, a d.AidRecord) (Aided, error) {
	out, err := s.aided(ctx, []d.AidRecord{a})
	if err != nil {
		return Aided{}, err
	}
	return out[0], nil
}

// AddAidRecord records a proposal and whatever is already known about it.
func (s *Service) AddAidRecord(ctx context.Context, key value.Submission, a d.AidRecord) (Aided, bool, error) {
	me, err := s.writer(ctx, writeAid)
	if err != nil {
		return Aided{}, false, err
	}
	if a, err = a.Clean(me.Today); err != nil {
		return Aided{}, false, err
	}
	pupils, err := s.School.Identities(ctx, []value.ID{a.Student})
	if err != nil {
		return Aided{}, false, err
	}
	if _, ok := pupils[a.Student]; !ok {
		return Aided{}, false, d.ErrNotFound
	}
	a.ID, a.RecordedBy, a.CreatedAt, a.Version = value.NewID(), me.Staff, me.At, 1
	replay := false
	err = s.Store.Aid(ctx, true, func(tx AidRegister) error {
		id, added, err := tx.AddAidRecord(ctx, a, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "affairs.aid.create", Target: aidTarget, ID: id})
		}
		replay = true
		a.ID = id
		return nil
	})
	if err != nil {
		return Aided{}, false, err
	}
	out, err := s.oneAided(ctx, a)
	return out, replay, err
}

// SaveAidRecord replaces the ground, days, decision and amount. The pupil, source and period stay.
func (s *Service) SaveAidRecord(ctx context.Context, version int32, a d.AidRecord, expectedNISN *string) (Aided, error) {
	me, err := s.writer(ctx, writeAid)
	if err != nil {
		return Aided{}, err
	}
	var next d.AidRecord
	err = s.Store.Aid(ctx, true, func(tx AidRegister) error {
		old, err := tx.AidRecord(ctx, a.ID)
		if err != nil {
			return err
		}
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		if expectedNISN != nil {
			matches, err := tx.MatchCheckedNISN(ctx, old.Student, *expectedNISN)
			if err != nil {
				return err
			}
			if !matches {
				return d.ErrAidIdentity
			}
		}
		next = old
		next.Ground, next.ProposedOn, next.Decision, next.Version = a.Ground, a.ProposedOn, a.Decision, old.Version+1
		next.DecidedOn, next.Amount, next.ActiveOn, next.Receipt = a.DecidedOn, a.Amount, a.ActiveOn, a.Receipt
		if next, err = next.Clean(me.Today); err != nil {
			return err
		}
		if err := tx.SaveAidRecord(ctx, next); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.aid.update", Target: aidTarget, ID: next.ID})
	})
	if err != nil {
		return Aided{}, err
	}
	return s.oneAided(ctx, next)
}
