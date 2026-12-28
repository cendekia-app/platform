package http

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

func (h Handler) stalls(ctx context.Context, _ *struct{}) (*app.PrivateBody[CanteenStalls], error) {
	return read(h, func(s *application.Service) ([]application.Counter, error) { return s.Counters(ctx) }, func(rows []application.Counter) CanteenStalls {
		out := CanteenStalls{Items: make([]CanteenStall, len(rows))}
		for i, x := range rows {
			row := CanteenStall{ID: x.ID, Name: x.Name, Outside: x.Outside, Cashiers: make([]PocketStaff, len(x.Cashiers)), Menu: make([]StallMenuItem, len(x.Menu)), Owed: x.Owed, Mine: x.Mine, Version: x.Version}
			for j, id := range x.Cashiers {
				row.Cashiers[j] = PocketStaff{ID: id, Name: x.Names[j]}
			}
			for j, item := range x.Menu {
				row.Menu[j] = StallMenuItem{ID: item.ID, Name: item.Name, Price: item.Price, Learning: item.Learning}
			}
			out.Items[i] = row
		}
		return out
	})
}

func (h Handler) colleagues(ctx context.Context, _ *struct{}) (*app.PrivateBody[CanteenStaff], error) {
	return read(h, func(s *application.Service) ([]application.Colleague, error) { return s.Colleagues(ctx) }, func(rows []application.Colleague) CanteenStaff {
		out := CanteenStaff{Items: make([]PocketStaff, len(rows))}
		for i, x := range rows {
			out.Items[i] = PocketStaff(x)
		}
		return out
	})
}

func (f StallForm) stall() domain.Stall {
	return domain.Stall{Name: strings.TrimSpace(f.Name), Outside: f.Outside, Cashiers: f.CashierIDs}
}

func (h Handler) createStall(ctx context.Context, in *createStallInput) (*app.PrivateBody[StallSaved], error) {
	return read(h, func(s *application.Service) (value.ID, error) { return s.SaveStall(ctx, in.Body.stall()) }, func(id value.ID) StallSaved { return StallSaved{ID: id} })
}

func (h Handler) updateStall(ctx context.Context, in *updateStallInput) (*noContent, error) {
	x := in.Body.stall()
	x.ID, x.Version, x.Archived = in.ID, in.Version(), in.Body.Archived
	return write(h, func(s *application.Service) error {
		_, err := s.SaveStall(ctx, x)
		return err
	})
}

func (h Handler) setMenu(ctx context.Context, in *menuInput) (*noContent, error) {
	x := domain.Stall{ID: in.ID, Version: in.Version(), Menu: make([]domain.Item, len(in.Body.Items))}
	for i, item := range in.Body.Items {
		x.Menu[i] = domain.Item{Name: strings.TrimSpace(item.Name), Price: item.Price, Learning: item.Learning}
		if item.ID != nil {
			x.Menu[i].ID = *item.ID
		}
	}
	return write(h, func(s *application.Service) error { return s.SaveMenu(ctx, x) })
}

func (h Handler) pay(ctx context.Context, in *paymentInput) (*app.CreatedBody[PocketRecorded], error) {
	return record(h, 1, func(s *application.Service) (bool, error) {
		return s.PayStall(ctx, in.ID, in.Body.Via, in.Body.Amount, in.Key)
	})
}

func buyerBody(b application.Buyer) StallBuyer {
	return StallBuyer{StudentID: b.ID, Name: b.Name, ClassName: b.Class, Spendable: b.Spendable}
}

func (h Handler) buyers(ctx context.Context, in *StallPath) (*app.PrivateBody[StallBuyers], error) {
	return read(h, func(s *application.Service) ([]application.Buyer, error) { return s.Buyers(ctx, in.ID) }, func(rows []application.Buyer) StallBuyers {
		out := StallBuyers{Items: make([]StallBuyer, len(rows))}
		for i, b := range rows {
			out.Items[i] = buyerBody(b)
		}
		return out
	})
}

func (h Handler) scan(ctx context.Context, in *cardInput) (*app.PrivateBody[StallBuyer], error) {
	return read(h, func(s *application.Service) (application.Buyer, error) {
		return s.Scan(ctx, in.ID, strings.TrimPrefix(in.Body.Card, "CDK1:"))
	}, buyerBody)
}

func (h Handler) sell(ctx context.Context, in *saleInput) (*app.CreatedBody[StallSale], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	cart := domain.Cart{Student: in.Body.StudentID, Stall: in.ID, Picks: make([]domain.Pick, len(in.Body.Items)), Other: in.Body.OtherAmount, Total: in.Body.Total, SoldAt: in.Body.SoldAt}
	for i, p := range in.Body.Items {
		cart.Picks[i] = domain.Pick{Item: p.ItemID, Quantity: p.Quantity}
	}
	out, replay, err := h.service.Sell(ctx, cart, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(StallSale{ID: out.Movement.ID, Buyer: buyerBody(out.Buyer), Amount: out.Movement.Amount, Late: out.Movement.Late}, replay), nil
}

func (h Handler) sales(ctx context.Context, in *StallPath) (*app.PrivateBody[StallSales], error) {
	return read(h, func(s *application.Service) (application.Sales, error) { return s.Sales(ctx, in.ID) }, func(x application.Sales) StallSales {
		out := StallSales{Items: make([]StallSaleRecord, len(x.Items)), Today: x.Today}
		for i, m := range x.Items {
			row := StallSaleRecord{PocketMovement: movementBody(m, x.Staff, nil), Refundable: m.Kind == domain.Sale && !m.Returned && value.DayOf(m.At) == x.Today}
			if m.Student != nil {
				row.StudentName = x.Pupils[*m.Student].Name
			}
			out.Items[i] = row
		}
		return out
	})
}

func (h Handler) refund(ctx context.Context, in *refundInput) (*noContent, error) {
	return write(h, func(s *application.Service) error { return s.TakeBack(ctx, in.ID) })
}
