package postgres

import (
	"context"
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// Suggestions and submission use identical history rules. The class sample
// spans the whole class even when the form fetches only one page.
func (s PendingStore) Suggestions(ctx context.Context, q domain.Selection) (domain.Form, error) {
	var form domain.Form
	err := s.scoped(ctx, q, false, func(x session) error {
		q.Class = x.class
		placed, err := s.Directory.Placed(ctx, x.tx, x.on, q)
		if err != nil {
			return err
		}
		members, next, err := s.Directory.Members(ctx, x.tx, placed, q, false)
		if err != nil {
			return err
		}
		counter, err := s.counter(ctx, x.access)
		if err != nil {
			return err
		}
		suggestions, err := x.history(ctx, members, q.Account != (value.ID{}), counter, value.Today(s.Repo.clock))
		if err != nil {
			return err
		}
		form = domain.Form{On: x.on, Next: next, Items: make([]domain.Suggestion, 0, len(members))}
		for _, m := range members {
			form.Items = append(form.Items, suggestions[m.Account])
		}
		return nil
	})
	if err != nil {
		return domain.Form{}, fmt.Errorf("deposit suggestions: %w", err)
	}
	return form, nil
}

// percentile_disc selects the lower middle amount without averaging rupiah.
var historySQL = `
WITH eligible AS (
 SELECT l.account_id,l.amount,l.id,d.posted_on,d.class_group_id
 FROM effective_deposit_line l JOIN deposit d ON (d.unit_id,d.id)=(l.unit_id,l.deposit_id)
 WHERE l.amount>0 AND (l.account_id=ANY($1::uuid[]) OR d.class_group_id=$2)
 AND d.posted_on <= $3::date AND extract(isodow FROM d.posted_on)=extract(isodow FROM $3::date)
 AND NOT EXISTS (SELECT FROM ledger_journal j WHERE j.reversal_of=l.journal_id)
 AND NOT ` + lineHiddenFromCounter("l.id", "$4", "$5") + `
), prior AS (
 SELECT *,row_number() OVER (PARTITION BY account_id ORDER BY posted_on DESC,id DESC) AS rn
 FROM eligible WHERE posted_on<$3
), fallback AS (
 SELECT percentile_disc(0.5) WITHIN GROUP (ORDER BY amount) AS median FROM prior
 WHERE class_group_id=$2 AND posted_on IN (
 SELECT DISTINCT posted_on FROM prior WHERE class_group_id=$2 ORDER BY posted_on DESC LIMIT 4)
), personal AS (
 SELECT account_id,percentile_disc(0.5) WITHIN GROUP (ORDER BY amount) AS median
 FROM prior WHERE rn<=4 GROUP BY account_id
), today AS (
 SELECT account_id,sum(amount)::bigint AS total FROM eligible WHERE posted_on=$3 GROUP BY account_id
)
SELECT a.account_id,coalesce(p.median,f.median,0),coalesce(t.total,0),
 CASE WHEN p.median IS NOT NULL THEN 'student_weekday_median'
 WHEN f.median IS NOT NULL THEN 'class_median' ELSE 'none' END
FROM unnest($1::uuid[]) a(account_id) CROSS JOIN fallback f
LEFT JOIN personal p USING(account_id) LEFT JOIN today t USING(account_id)`

func (x session) history(ctx context.Context, members []domain.Candidate, teller bool, counter value.ID, today value.Date) (map[value.ID]domain.Suggestion, error) {
	ids := make([]value.ID, len(members))
	result := make(map[value.ID]domain.Suggestion, len(members))
	for i, m := range members {
		ids[i] = m.Account
		result[m.Account] = domain.Suggestion{Candidate: m}
	}
	var fallback *value.ID
	if !teller {
		fallback = &x.class
	}
	rows, err := x.tx.Query(ctx, historySQL, ids, fallback, x.on, optionalID(counter), today)
	if err != nil {
		return nil, fmt.Errorf("query deposit history: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id value.ID
		var amount, today value.Rupiah
		var basis string
		if err := rows.Scan(&id, &amount, &today, &basis); err != nil {
			return nil, fmt.Errorf("scan suggestion: %w", err)
		}
		if _, err := ledger.ExactSum(0, today); err != nil {
			return nil, err
		}
		s := result[id]
		s.Amount, s.Today, s.Basis = amount, today, basis
		result[id] = s
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate suggestions: %w", err)
	}
	return result, nil
}
