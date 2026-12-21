package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	financehttp "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type replayStore struct {
	application.DepositStore
	err error
}

func (s *replayStore) Submit(_ context.Context, d domain.Submission) (domain.RecordedDeposit, error) {
	return domain.RecordedDeposit{ID: value.NewID(), Replayed: true, Class: d.Class, Channel: "collective", Lines: []domain.RecordedLine{{DepositLine: d.Lines[0], Number: "R-1"}}}, s.err
}

func TestDepositResponses(t *testing.T) {
	_, api := humatest.New(t)
	store := &replayStore{}
	h := financehttp.NewSavings(nil)
	h.Deposits = application.Deposits{Store: store}
	h.Register(api)
	class := value.NewID()
	post := func() *http.Response {
		return api.Post("/savings/deposits/collective", "Idempotency-Key: k", "Content-Type: application/json", strings.NewReader(`{"classGroupId":"`+class.String()+`","lines":[{"accountId":"`+value.NewID().String()+`","amount":5000}]}`)).Result()
	}
	res := post()
	defer res.Body.Close()
	var out financehttp.CollectiveDeposit
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || res.StatusCode != http.StatusCreated || res.Header.Get("Idempotent-Replayed") != "true" || out.ClassGroupID == nil || *out.ClassGroupID != class || len(out.Lines) != 1 || out.Lines[0].Status != "pending" || out.Lines[0].ReceiptNumber != "R-1" {
		t.Fatal(res.StatusCode, out, err)
	}
	for _, tc := range []struct {
		err    error
		status int
		kind   string
	}{
		{domain.ErrChannelDisabled, 422, "channel-not-enabled"},
		{domain.ErrCardBlocked, 409, "card-blocked"},
		{domain.ErrClosed, 409, "account-closed"},
		{domain.ErrForbidden, 403, "forbidden"},
		{domain.ErrIdempotencyKeyReused, 422, "idempotency-key-reused"},
		{domain.ClassMismatch{Index: 0}, 422, "student-not-in-class"},
		{domain.ErrNotCleared, 409, "savings-not-cleared"},
		{domain.ErrUnavailable, 501, "not-implemented"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			store.err = tc.err
			r := post()
			defer r.Body.Close()
			var p app.ProblemDetails
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil || r.StatusCode != tc.status || !strings.HasSuffix(p.Type, "/"+tc.kind) {
				t.Fatal(r.StatusCode, p, err)
			}
			if tc.kind == "student-not-in-class" && (len(p.Errors) != 1 || p.Errors[0].Location != "body.lines[0].accountId") {
				t.Fatal(p)
			}
		})
	}
}
