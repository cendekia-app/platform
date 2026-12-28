package application

import (
	"regexp"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	FeeStatementInvalid  FeeError = "bank-statement-invalid"
	FeeStatementConflict FeeError = "bank-statement-conflict"
)

var statementReference = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_-]{3,63}$")

func (in FeeStatementImport) Validate(last4 string, today value.Date) error {
	if len(in.Lines) < 1 || len(in.Lines) > 200 || len(last4) != 4 {
		return FeeStatementInvalid
	}
	for _, line := range in.Lines {
		day, err := value.ParseDate(line.ReceivedOn)
		if err != nil || day.After(today) || line.AccountLast4 != last4 || !statementReference.MatchString(line.Reference) || line.Amount < 1 || line.Amount > 100000000 {
			return FeeStatementInvalid
		}
	}
	return nil
}

func (in FeeStatementConfirmation) Verified() bool {
	return in.Checked && statementReference.MatchString(in.Reference)
}
