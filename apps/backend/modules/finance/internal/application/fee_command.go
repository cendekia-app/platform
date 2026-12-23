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
}
type FeeStore interface {
	ExecuteFee(context.Context, FeeCommand) (json.RawMessage, error)
}

func (a FeeAccess) Execute(ctx context.Context, c FeeCommand) (json.RawMessage, error) {
	subject, ok := auth.Subject(ctx)
	if !ok || subject == (value.ID{}) {
		return nil, FeeForbidden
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
		return nil, FeeForbidden
	}
	c.Subject, c.Staff = subject, staff
	if a.Store == nil {
		return nil, FeeDependency
	}
	return a.Store.ExecuteFee(ctx, c)
}
