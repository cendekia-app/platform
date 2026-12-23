package application

import (
	"context"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Incident struct {
	ID, FoundationID                    value.ID
	UnitIDs                             []value.ID
	DetectedAt                          time.Time
	Severity, Summary                   string
	ProcessorAwareAt, ControllerAwareAt *time.Time
	PublicNoticeRequired                bool
	AffectedSubjectCount                *int32
	Status                              string
	Notices                             []Dispatch
	Version                             int32
}
type Dispatch struct {
	ID          value.ID
	Recipient   string
	DueAt       time.Time
	Status      string
	SentAt      *time.Time
	Channel     string
	EvidenceRef *value.ID
}
type Attempt struct {
	Channel                                                            string
	SentAt                                                             time.Time
	ExposureCategories, ExposureTimingAndMethod, MitigationAndRecovery string
	EvidenceRef                                                        value.ID
	Complete                                                           bool
}
type Edit struct {
	Severity, Summary     *string
	Processor, Controller *time.Time
	Public                *bool
	Count                 *int32
	Status                *string
}
type Incidents interface {
	Open(context.Context, string, Incident) (Incident, error)
	Update(context.Context, value.ID, int32, Edit) (Incident, error)
	PublicNotice(context.Context, value.ID) (Dispatch, error)
	Send(context.Context, value.ID, Attempt) (Dispatch, error)
	Incidents(context.Context, Search) ([]Incident, error)
}

const Future Problem = "detected-in-future"

func (r Incident) Required(now time.Time) (map[string]time.Time, error) {
	if r.DetectedAt.After(now) {
		return nil, Future
	}
	due := map[string]time.Time{}
	if r.ProcessorAwareAt != nil {
		if r.ProcessorAwareAt.After(now) {
			return nil, Invalid
		}
		due["foundation"] = r.ProcessorAwareAt.Add(24 * time.Hour)
	}
	if r.ControllerAwareAt != nil {
		if r.ControllerAwareAt.After(now) {
			return nil, Invalid
		}
		deadline := r.ControllerAwareAt.Add(72 * time.Hour)
		due["data_subjects"], due["authority"] = deadline, deadline
		if r.PublicNoticeRequired {
			due["public"] = deadline
		}
	} else if r.PublicNoticeRequired {
		return nil, Transition
	}
	return due, nil
}
func preserve(old **time.Time, next *time.Time) error {
	if next == nil {
		return nil
	}
	if *old != nil && (*old).UnixMicro() != next.UnixMicro() {
		return Transition
	}
	*old = next
	return nil
}
func (r *Incident) Apply(edit Edit) error {
	if r.Status == "closed" {
		return Transition
	}
	if err := preserve(&r.ProcessorAwareAt, edit.Processor); err != nil {
		return err
	}
	if err := preserve(&r.ControllerAwareAt, edit.Controller); err != nil {
		return err
	}
	if edit.Severity != nil {
		r.Severity = *edit.Severity
	}
	if edit.Summary != nil {
		r.Summary = *edit.Summary
	}
	if edit.Count != nil {
		r.AffectedSubjectCount = edit.Count
	}
	if edit.Public != nil {
		if r.PublicNoticeRequired && !*edit.Public {
			return Transition
		}
		r.PublicNoticeRequired = *edit.Public
	}
	if edit.Status != nil {
		contain := r.Status == "open" && *edit.Status == "contained"
		closeIncident := r.Status == "contained" && *edit.Status == "closed"
		if !contain && !closeIncident {
			return Transition
		}
		r.Status = *edit.Status
	}
	r.Version++
	return nil
}
func (a Attempt) Valid(now time.Time) bool {
	return !a.SentAt.After(now) && !a.SentAt.IsZero() && a.EvidenceRef != (value.ID{}) && strings.TrimSpace(a.ExposureCategories) != "" && strings.TrimSpace(a.ExposureTimingAndMethod) != "" && strings.TrimSpace(a.MitigationAndRecovery) != "" && a.Channel != ""
}
