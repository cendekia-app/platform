package application

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/modules/people"

	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrKeyReused  = errors.New("idempotency-key-reused")
	ErrConflict   = errors.New("import-not-editable")
	ErrVersion    = errors.New("version-conflict")
	ErrMissing    = errors.New("import-not-found")
	ErrPurged     = errors.New("import-purged")
	ErrProvenance = errors.New("invalid-provenance")
)

type Submission struct {
	LabelSupplied                 bool
	ID, JobID, UploadID           value.ID
	SemesterID                    *value.ID
	Key, Hash, Name, Kind, Source string
	Provenance                    Provenance
	Created, Expires              time.Time
}

type Import struct {
	Replayed bool
	Issues   []people.RowIssue
	Submission
	Status, Digest    string
	Counts            map[string]map[string]int32
	Warnings, Version int32
}

type Job struct {
	ID, ImportID, ExportID value.ID
	Status, Code, Kind     string
	Progress               int32
	Created                time.Time
	Finished               *time.Time
}

type Ref struct {
	Sheet  string
	Number int32
}

type Filter struct {
	Sheet, Outcome string
	Offset, Limit  int32
}

type Repository interface {
	ErrorReport(context.Context, value.ID, string, time.Time) (string, error)
	Approve(context.Context, Approval) (Import, error)
	Cancel(context.Context, value.ID, int32) (Import, error)
	Create(context.Context, Submission) (Import, error)
	Get(context.Context, value.ID) (Import, error)
	List(context.Context, string, int32, int32) ([]Import, error)
	Job(context.Context, value.ID) (Job, error)
	Rows(context.Context, value.ID, Filter) ([]Outcome, error)
	Exclude(context.Context, value.ID, int32, []Ref, bool) (Import, error)
	Validate(context.Context, value.ID) error
	Fail(context.Context, value.ID) error
}

type Validation struct {
	Repository
	Queue job.Queue
	Clock value.Clock
}

const validateJob = "importer.validate"

func (v Validation) Register() {
	v.Queue.Handle(validateJob, func(ctx context.Context, raw json.RawMessage) error {
		var id value.ID
		if err := json.Unmarshal(raw, &id); err != nil {
			return ErrMissing
		}
		for range 2 {
			if err := v.Validate(ctx, id); err == nil {
				return nil
			}
		}
		return v.Fail(ctx, id)
	})
}

func (v Validation) Start(ctx context.Context, s Submission) (Import, error) {
	now := v.Clock.Now()
	s.ID = value.NewID()
	s.JobID = value.NewID()
	s.Created = now
	s.Expires = now.Add(7 * 24 * time.Hour)
	i, err := v.Create(ctx, s)
	if err != nil || i.Replayed {
		return i, err
	}
	return v.enqueue(ctx, i)
}

func (v Validation) Recheck(ctx context.Context, id value.ID, version int32, refs []Ref, excluded bool) (Import, error) {
	i, err := v.Exclude(ctx, id, version, refs, excluded)
	if err != nil {
		return Import{}, err
	}
	return v.enqueue(ctx, i)
}

func (v Validation) enqueue(ctx context.Context, i Import) (Import, error) {
	if i.Status == "validating" || i.Status == "committing" {
		if err := v.Queue.Enqueue(ctx, validateJob, i.JobID); err != nil {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			return Import{}, errors.Join(err, v.Fail(cleanup, i.JobID))
		}
	}
	return i, nil
}
