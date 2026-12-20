package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

type taskCursor struct {
	After time.Time
	ID    value.ID
}

func (h *Savings) listSavingsTasks(ctx context.Context, in *listSavingsTasksInput) (*result[SavingsTaskPage], error) {
	q := application.TaskFilter{Limit: in.Limit}
	if in.Cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(in.Cursor)
		var key taskCursor
		if err != nil || json.Unmarshal(raw, &key) != nil || key.After.IsZero() {
			return nil, cashProblem(domain.ErrCursor)
		}
		q.After, q.ID = key.After, key.ID
	}
	rows, err := h.Tasks.List(ctx, q)
	if err != nil {
		return nil, cashProblem(err)
	}
	page := SavingsTaskPage{Items: []SavingsTask{}}
	for i, r := range rows {
		if i == int(q.Limit) && i > 0 {
			last := rows[i-1]
			id := value.ID{}
			if last.Target != nil {
				id = *last.Target
			}
			raw, err := json.Marshal(taskCursor{After: last.Since, ID: id})
			if err != nil {
				return nil, cashProblem(err)
			}
			page.NextCursor = new(base64.RawURLEncoding.EncodeToString(raw))
			break
		}
		page.Items = append(page.Items, SavingsTask{Kind: r.Kind, TargetID: r.Target, HolderStaffID: r.Holder, BusinessDate: &r.On, Amount: r.Amount, Since: r.Since})
	}
	return &result[SavingsTaskPage]{Body: page}, nil
}
