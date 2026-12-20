package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type Refusal string

func (r Refusal) Error() string { return string(r) }

type PurposeChange struct {
	ID                        value.ID
	Version                   int32
	Action, Key, Name, Reason string
	Max                       *value.Rupiah
}

func (p *DeductionPurpose) Apply(c PurposeChange, staff value.ID, now time.Time) error {
	if c.Version != p.Version {
		return ErrStaleVersion
	}
	if c.Action == "deactivate" || c.Action == "reactivate" {
		if p.PendingAction != nil {
			return Refusal("purpose-change-pending")
		}
		if c.Action == "deactivate" && p.Status != "active" || c.Action == "reactivate" && p.Status != "deactivated" {
			return Refusal("purpose-state-invalid")
		}
		p.PendingAction = &c.Action
		p.ProposedBy = staff
		p.ProposedAt = now
		p.DecidedAt = nil
		p.DecidedBy = nil
		p.DecisionReason = nil
	} else {
		if p.PendingAction == nil {
			return Refusal("no-pending-change")
		}
		if p.ProposedBy == staff {
			return Refusal("same-person-refused")
		}
		switch c.Action {
		case "approve":
			p.Status = "active"
			if *p.PendingAction == "deactivate" {
				p.Status = "deactivated"
			}
		case "reject":
			if p.Status == "proposed" {
				p.Status = "rejected"
			}
			p.DecisionReason = &c.Reason
		default:
			return ErrCashInvalid
		}
		p.PendingAction = nil
		p.DecidedBy = &staff
		p.DecidedAt = &now
	}
	p.Version++
	return nil
}

// DeductionPurpose describes deduction purpose.
type DeductionPurpose struct {
	ID             value.ID      `json:"id" format:"uuid" maxLength:"36"`
	Name           string        `json:"name" minLength:"3" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	MaxAmount      *value.Rupiah `json:"maxAmount,omitempty" format:"int64" minimum:"1" maximum:"1000000000000" doc:"Cap per deduction; absent if none." nullable:"false"`
	Status         string        `json:"status" enum:"proposed,active,rejected,deactivated"`
	PendingAction  *string       `json:"pendingAction,omitempty" enum:"activate,deactivate,reactivate" nullable:"false"`
	PayableBalance *value.Rupiah `json:"payableBalance,omitempty" format:"int64" minimum:"0" maximum:"1000000000000" doc:"Collected and not yet paid out; present for treasurer and principal." nullable:"false"`
	ProposedBy     value.ID      `json:"proposedBy" format:"uuid" maxLength:"36"`
	ProposedAt     time.Time     `json:"proposedAt" format:"date-time" maxLength:"40"`
	DecidedBy      *value.ID     `json:"decidedBy,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	DecidedAt      *time.Time    `json:"decidedAt,omitempty" format:"date-time" maxLength:"40" nullable:"false"`
	DecisionReason *string       `json:"decisionReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
	Version        int32         `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

// SchemaDescription describes DeductionPurpose in the OpenAPI document.
func (DeductionPurpose) SchemaDescription() string { return "Deduction purpose." }

// DeductionPurposePage describes deduction purpose page.
type DeductionPurposePage struct {
	Items      []DeductionPurpose `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string            `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false"`
}

// SchemaDescription describes DeductionPurposePage in the OpenAPI document.
func (DeductionPurposePage) SchemaDescription() string {
	return "One page of deduction purpose records."
}
