package http

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

func (h Handler) products(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopProducts], error) {
	return read(h, func(s *application.Service) (application.Shelves, error) { return s.Shelves(ctx) }, func(x application.Shelves) CoopProducts {
		return CoopProducts{SchoolGoodsOpen: x.Schoolwear, Items: each(x.Products, func(p domain.Product) CoopProduct {
			return CoopProduct{ID: p.ID, Name: p.Name, Kind: p.Kind, About: p.About, Version: p.Version, Variants: each(p.Variants, func(v domain.Variant) CoopVariant {
				return CoopVariant{ID: v.ID, Label: v.Label, Price: v.Price, Quantity: v.Quantity, Worth: v.Worth}
			})}
		})}
	})
}

func (f CoopProductForm) product() domain.Product {
	return domain.Product{Name: strings.TrimSpace(f.Name), Kind: f.Kind, About: strings.TrimSpace(f.About), Variants: each(f.Variants, func(v CoopVariantForm) domain.Variant {
		out := domain.Variant{Label: strings.TrimSpace(v.Label), Price: v.Price}
		if v.ID != nil {
			out.ID = *v.ID
		}
		return out
	})}
}

func (h Handler) createProduct(ctx context.Context, in *createProductInput) (*app.PrivateBody[CoopProductSaved], error) {
	return read(h, func(s *application.Service) (value.ID, error) { return s.SaveProduct(ctx, in.Body.product()) }, func(id value.ID) CoopProductSaved { return CoopProductSaved{ID: id} })
}

func (h Handler) updateProduct(ctx context.Context, in *updateProductInput) (*noContent, error) {
	p := in.Body.product()
	p.ID, p.Version, p.Archived = in.ID, in.Version(), in.Body.Archived
	return write(h, func(s *application.Service) error {
		_, err := s.SaveProduct(ctx, p)
		return err
	})
}

func (h Handler) receive(ctx context.Context, in *goodsInput) (*app.CreatedBody[CoopRecorded], error) {
	x := application.Delivery{Via: in.Body.Via, Note: strings.TrimSpace(in.Body.Note), Items: each(in.Body.Items, func(i CoopDelivered) application.Delivered {
		return application.Delivered{Pick: domain.Pick{Variant: i.VariantID, Quantity: i.Quantity}, Cost: i.Cost}
	})}
	return record(h, len(x.Items), func(s *application.Service) (bool, error) { return s.Receive(ctx, x, in.Key) })
}

func (h Handler) count(ctx context.Context, in *countInput) (*app.CreatedBody[CoopRecorded], error) {
	counted := each(in.Body.Items, func(i CoopCounted) domain.Pick { return domain.Pick{Variant: i.VariantID, Quantity: i.Quantity} })
	return record(h, len(counted), func(s *application.Service) (bool, error) {
		return s.CountShelf(ctx, strings.TrimSpace(in.Body.Reason), counted, in.Key)
	})
}

func picks(items []CoopPick) []domain.Pick {
	return each(items, func(i CoopPick) domain.Pick { return domain.Pick{Variant: i.VariantID, Quantity: i.Quantity} })
}

func (h Handler) sell(ctx context.Context, in *saleInput) (*app.CreatedBody[CoopRecorded], error) {
	c := application.Cart{Member: in.Body.MemberID, Student: in.Body.StudentID, Order: in.Body.OrderID, Via: in.Body.Via, Picks: picks(in.Body.Items), Total: in.Body.Total}
	return record(h, len(c.Picks), func(s *application.Service) (bool, error) { return s.Sell(ctx, c, in.Key) })
}

func (h Handler) takeBack(ctx context.Context, in *returnInput) (*app.CreatedBody[CoopRecorded], error) {
	x := application.Back{Sale: in.ID, Via: in.Body.Via, Items: picks(in.Body.Items), Exchange: picks(in.Body.Exchange), Total: in.Body.ExchangeTotal}
	return record(h, len(x.Items), func(s *application.Service) (bool, error) { return s.TakeBack(ctx, x, in.Key) })
}

func (h Handler) sales(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopSales], error) {
	return read(h, func(s *application.Service) (application.Sales, error) { return s.Sales(ctx) }, func(x application.Sales) CoopSales {
		return CoopSales{Today: x.Today, Items: each(x.Items, func(m application.Sale) CoopSale {
			return CoopSale{CoopMovement: movementBody(m.Kept, x.Staff, m.Left), BuyerName: m.Buyer}
		})}
	})
}

func (h Handler) orders(ctx context.Context, _ *struct{}) (*app.PrivateBody[CoopOrders], error) {
	return read(h, func(s *application.Service) (application.Orders, error) { return s.Orders(ctx) }, func(x application.Orders) CoopOrders {
		return CoopOrders{
			Items: each(x.Items, func(o application.Wish) CoopOrder {
				return CoopOrder{ID: o.ID, StudentID: o.Student, StudentName: o.Pupil.Name, ClassName: o.Pupil.Class, State: o.State, Reason: o.Reason, OrderedAt: o.At, Lines: each(o.Lines, func(l domain.OrderLine) CoopOrderLine {
					return CoopOrderLine{VariantID: l.Variant, Name: l.Name, Price: l.Price, Quantity: l.Quantity}
				})}
			}),
			Needs: each(x.Needs, func(n application.Need) CoopNeed {
				return CoopNeed{VariantID: n.Variant, Name: n.Name, Ordered: n.Ordered, OnShelf: n.OnShelf}
			}),
		}
	})
}

func (h Handler) changeOrder(ctx context.Context, in *orderInput) (*noContent, error) {
	return write(h, func(s *application.Service) error {
		return s.ChangeOrder(ctx, in.ID, in.Body.State, strings.TrimSpace(in.Body.Reason))
	})
}

func (h Handler) childCoop(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildCoop], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	c, err := h.family.Coop(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := ChildCoop{
		Movements: each(c.Movements, func(m application.ChildMovement) ChildCoopMovement {
			return ChildCoopMovement{ID: m.ID, Kind: m.Kind, Amount: m.Amount, Note: m.Note, RecordedAt: m.At, Corrected: m.Corrected, Lines: each(m.Lines, func(l domain.Line) ChildCoopLine {
				return ChildCoopLine{Name: l.Name, Price: l.Price, Quantity: l.Quantity}
			})}
		}),
		Products: each(c.Products, func(p application.Offered) ChildCoopProduct {
			return ChildCoopProduct{ID: p.ID, Name: p.Name, Kind: p.Kind, About: p.About, Variants: each(p.Offers, func(v application.Offer) ChildCoopVariant { return ChildCoopVariant(v) })}
		}),
		Orders: each(c.Orders, func(o domain.Order) ChildCoopOrder {
			return ChildCoopOrder{ID: o.ID, State: o.State, Reason: o.Reason, OrderedAt: o.At, Lines: each(o.Lines, func(l domain.OrderLine) ChildCoopLine {
				return ChildCoopLine{Name: l.Name, Price: l.Price, Quantity: l.Quantity}
			})}
		}),
	}
	if c.Member != nil {
		out.Member = &ChildCoopMember{Number: c.Member.Number, JoinedOn: c.Member.JoinedOn, Savings: savedBody(c.Member.Savings)}
	}
	return app.Private(out), nil
}

func (h Handler) place(ctx context.Context, in *placeInput) (*app.CreatedBody[ChildOrderPlaced], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	id, replay, err := h.family.Order(ctx, each(in.Body.Items, func(i ChildOrderItem) domain.Pick { return domain.Pick{Variant: i.VariantID, Quantity: i.Quantity} }), in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(ChildOrderPlaced{ID: id}, replay), nil
}

func (h Handler) cancel(ctx context.Context, in *cancelInput) (*noContent, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	if err := h.family.Cancel(ctx, in.ID); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}
