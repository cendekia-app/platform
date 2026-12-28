package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var ErrPhoto = errors.New("invalid repair photo")

func (j RepairJob) Priority() int {
	switch {
	case j.Closed != nil:
		return 3
	case j.Danger:
		return 0
	case j.Assignment != nil && j.Assignment.Urgent:
		return 1
	default:
		return 2
	}
}

func (j *RepairJob) Assign(x RepairAssignment, today value.Date) error {
	if j.Closed != nil {
		return ErrState
	}
	if x.Due.IsZero() || x.Due.Before(today) {
		return ErrInvalid
	}
	j.Assignment = &x
	return nil
}

func (j *RepairJob) Finish(x RepairCompletion, today value.Date) error {
	if j.Closed != nil || j.Assignment == nil {
		return ErrState
	}
	if blank(x.Result) || j.Danger && !x.Safe {
		return ErrInvalid
	}
	if len(x.Photo) == 0 {
		return ErrPhoto
	}
	j.Closed = &today
	j.Result = x.Result
	return nil
}

func Report(place, issue string, reporter value.ID, today value.Date) (*RepairJob, error) {
	if blank(place) || blank(issue) {
		return nil, ErrInvalid
	}
	return &RepairJob{Place: place, Issue: issue, Reporter: ProcurementStaff{ID: reporter}, Reported: today}, nil
}
