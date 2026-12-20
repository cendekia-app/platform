package http

import (
	"errors"
	"reflect"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
)

func TestExactAmountContract(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"Expected", "Actual"} {
		f, ok := reflect.TypeOf(ReconciliationDifference{}).FieldByName(name)
		if !ok || f.Tag.Get("minimum") != "-9007199254740991" || f.Tag.Get("maximum") != "9007199254740991" {
			t.Errorf("%s has unsafe bounds", name)
		}
	}
	for _, problem := range []func(error) error{cashProblem, depositProblem, accountProblem} {
		var p *app.ProblemDetails
		if !errors.As(problem(ledger.ErrAmountOutOfRange), &p) || p.Status != 422 {
			t.Error("expected a 422 refusal")
		}
	}
}
