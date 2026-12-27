package application

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func TestDuePage(t *testing.T) {
	t.Parallel()
	class, left := value.NewID(), value.Date{}
	due := []domain.DuePayout{
		{Account: value.NewID(), Name: "Siti Rahma", Class: &class, Balance: 3000},
		{Account: value.NewID(), Name: "Ahmad Fauzi", Class: &class, Balance: 1000},
		{Account: value.NewID(), Name: "budi santoso", Balance: 2000, LeftOn: &left},
	}
	for name, tt := range map[string]struct {
		q     PayoutFilter
		names []string
		total value.Rupiah
		next  int
	}{
		"all by name":  {PayoutFilter{Limit: 10}, []string{"Ahmad Fauzi", "budi santoso", "Siti Rahma"}, 6000, 0},
		"first page":   {PayoutFilter{Limit: 2}, []string{"Ahmad Fauzi", "budi santoso"}, 6000, 2},
		"last page":    {PayoutFilter{Limit: 2, Offset: 2}, []string{"Siti Rahma"}, 6000, 0},
		"past the end": {PayoutFilter{Limit: 2, Offset: 9}, nil, 6000, 0},
		"search":       {PayoutFilter{Limit: 10, Query: "RAHMA siti"}, []string{"Siti Rahma"}, 3000, 0},
		"class":        {PayoutFilter{Limit: 10, Class: class}, []string{"Ahmad Fauzi", "Siti Rahma"}, 4000, 0},
		"left":         {PayoutFilter{Limit: 10, OnlyLeaver: true}, []string{"budi santoso"}, 2000, 0},
	} {
		page, err := duePage(append([]domain.DuePayout{}, due...), tt.q)
		if err != nil || page.Total != tt.total || page.Next != tt.next || len(page.Items) != len(tt.names) {
			t.Errorf("%s: %+v %v", name, page, err)
			continue
		}
		for i, want := range tt.names {
			if page.Items[i].Name != want {
				t.Errorf("%s: %q at %d", name, page.Items[i].Name, i)
			}
		}
	}
}
