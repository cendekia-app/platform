package application

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

type FeeCommand struct {
	Operation, Permission, Key string
	Target, Subject, Staff     value.ID
	Version                    int32
	Input                      any
	Read                       bool
	Report                     *ProviderReport `json:"-"`
	Replayed                   *bool           `json:"-"`
}
type FeeStore interface {
	ExecuteFee(context.Context, FeeCommand) (json.RawMessage, error)
}

func (a FeeAccess) Execute(ctx context.Context, c FeeCommand) (json.RawMessage, error) {
	// Authorize has already checked the permission. An account that cannot be tied to a person is a fault in the school's records,
	// not a refusal, and nothing is read or written for it.
	subject, ok := auth.Subject(ctx)
	if !ok || subject == (value.ID{}) {
		return nil, FeeDependency
	}
	if strings.HasPrefix(c.Permission, "finance.guardian_fee_") {
		if !a.GuardianVerification || !c.Read || a.Store == nil {
			return nil, FeeForbidden
		}
		c.Subject = subject
		return a.Store.ExecuteFee(ctx, c)
	}
	staff, e := a.Access.CurrentStaff(ctx)
	if e != nil || staff == (value.ID{}) {
		return nil, FeeDependency
	}
	c.Subject, c.Staff = subject, staff
	if in, ok := c.Input.(GatewayReportRequest); ok {
		on, err := value.ParseDate(in.Day)
		if err != nil {
			return nil, FeeInvalid
		}
		// A lost response remains replayable even when the reporting channel is unavailable.
		if report, err := ReadReport(ctx, a.Gateway, on); err == nil {
			c.Report = &report
		}
	}
	if a.Store == nil {
		return nil, FeeDependency
	}
	return a.Store.ExecuteFee(ctx, c)
}
