package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

func (s Service) Purchases(ctx context.Context, cursor *value.ID) (d.PurchaseRegister, error) {
	var out d.PurchaseRegister
	by, err := s.School.Caller(ctx, ListPurchases, false)
	if err != nil {
		return out, err
	}
	out.StaffID = by.Staff
	out.Today = by.Today
	var owner *value.ID
	if !by.All {
		owner = &by.Staff
	}
	staff, err := s.School.Staff(ctx, by.Today)
	if err != nil {
		return out, err
	}
	names := map[value.ID]string{}
	for _, person := range staff {
		names[person.ID] = person.Name
	}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		rules, err := tx.Load(ctx, Rules, value.ID{})
		if err != nil {
			return err
		}
		out.Rules = rules.Rules
		out.RulesVersion = rules.Version
		rows, err := tx.Page(ctx, Purchase, cursor, owner)
		if err != nil {
			return err
		}
		out.Items = []d.SchoolPurchase{}
		for _, r := range rows {
			if len(out.Items) == 50 {
				out.NextCursor = &out.Items[49].ID
				break
			}
			row := r.Purchase.SchoolPurchase
			row.ProcurementSaved = r.ProcurementSaved
			row.Requester.Name = names[row.Requester.ID]
			out.Items = append(out.Items, row)
		}
		return nil
	})
	if err == nil {
		ids := make([]value.ID, len(out.Items))
		for i, row := range out.Items {
			ids[i] = row.ID
		}
		err = s.School.Seen(ctx, "listPurchases", Purchase, ids)
	}
	return out, err
}

func (s Service) Inventory(ctx context.Context, cursor *value.ID) (d.GoodsRegister, error) {
	var out d.GoodsRegister
	by, err := s.School.Caller(ctx, ListSchoolGoods, true)
	if err != nil {
		return out, err
	}
	if !by.All {
		return out, d.ErrStaff
	}
	out.Today = by.Today
	out.Staff, err = s.School.Staff(ctx, by.Today)
	if err != nil {
		return out, err
	}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		rows, err := tx.Page(ctx, Goods, cursor, nil)
		if err != nil {
			return err
		}
		out.Items = []d.SchoolGoods{}
		for _, r := range rows {
			if len(out.Items) == 50 {
				out.NextCursor = &out.Items[49].ID
				break
			}
			row := *r.Goods
			row.ProcurementSaved = r.ProcurementSaved
			out.Items = append(out.Items, row)
		}
		return nil
	})
	if err == nil {
		ids := make([]value.ID, len(out.Items))
		for i, row := range out.Items {
			ids[i] = row.ID
		}
		err = s.School.Seen(ctx, "listSchoolGoods", Goods, ids)
	}
	return out, err
}
