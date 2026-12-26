package application

import (
	"cmp"
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

type (
	// Shelves is what the shop sells. Schoolwear says whether uniforms and textbooks are open.
	Shelves struct {
		Products   []d.Product
		Schoolwear bool
	}
	// Delivery is goods that came in, with what each size cost altogether.
	Delivery struct {
		Via, Note string
		Items     []Delivered
	}
	Delivered struct {
		d.Pick
		Cost value.Rupiah
	}
	// Cart is what somebody buys. A pupil who is a member buys as both. Total is what the screen showed.
	Cart struct {
		Member, Student, Order *value.ID
		Via                    string
		Picks                  []d.Pick
		Total                  value.Rupiah
	}
	// Back is what comes back of a sale, and what goes out for it instead.
	Back struct {
		Sale     value.ID
		Via      string
		Items    []d.Pick
		Exchange []d.Pick
		Total    value.Rupiah // of the exchange
	}
	// Sale is a sale or a return as the list shows it. Left counts the pieces that can still come back, by size.
	Sale struct {
		Kept
		Buyer string
		Left  map[value.ID]int32
	}
	Sales struct {
		Items []Sale
		Staff map[value.ID]string
		Today value.Date
	}
	// Wish is an order with the name of the child.
	Wish struct {
		d.Order
		Pupil Pupil
	}
	// Need is what the open orders ask of one size, and what of it lies on the shelf.
	Need struct {
		Variant          value.ID
		Name             string
		Ordered, OnShelf int32
	}
	Orders struct {
		Items []Wish
		Needs []Need
	}
)

// Shelves lists what is in use.
func (s *Service) Shelves(ctx context.Context) (Shelves, error) {
	open, err := s.School.SchoolGoods(ctx)
	if err != nil {
		return Shelves{}, err
	}
	out := Shelves{Schoolwear: open}
	err = s.reading(ctx, func(_ Caller, tx Session) (err error) {
		out.Products, err = tx.Products(ctx)
		return err
	})
	out.Products = slices.DeleteFunc(out.Products, func(p d.Product) bool { return p.Archived })
	for i, p := range out.Products {
		out.Products[i].Variants = slices.DeleteFunc(p.Variants, func(v d.Variant) bool { return v.Archived })
	}
	return out, err
}

// SaveProduct adds a product, or stores version p.Version+1 of one (FR-010).
func (s *Service) SaveProduct(ctx context.Context, p d.Product) (value.ID, error) {
	me, err := s.writer(ctx, ManageStock)
	if err != nil {
		return p.ID, err
	}
	if err := d.CheckVariants(p.Variants); err != nil {
		return p.ID, err
	}
	if err := s.allowed(ctx, p); err != nil && !p.Archived {
		return p.ID, err
	}
	action := "coop.product.update"
	if p.Version == 0 {
		p.ID, action = value.NewID(), "coop.product.create"
	}
	p.Version++
	return p.ID, s.Store.Moving(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		before := d.Product{}
		if p.Version > 1 {
			all, err := tx.Products(ctx)
			if err != nil {
				return err
			}
			i := slices.IndexFunc(all, func(x d.Product) bool { return x.ID == p.ID && !x.Archived })
			if i < 0 {
				return d.ErrNotFound
			}
			before = all[i]
		}
		if err := sizes(&p, before); err != nil {
			return err
		}
		if err := tx.SaveProduct(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "coop.product", ID: p.ID, Fields: map[string]any{"kind": p.Kind, "sizes": len(p.Variants), "archived": p.Archived}})
	})
}

// sizes gives new ones an ID, and refuses to take away one that still lies on the shelf.
func sizes(p *d.Product, before d.Product) error {
	for i, v := range p.Variants {
		if v.ID == (value.ID{}) {
			p.Variants[i].ID = value.NewID()
		} else if !slices.ContainsFunc(before.Variants, func(b d.Variant) bool { return b.ID == v.ID }) {
			return d.ErrNotFound
		}
	}
	for _, b := range before.Variants {
		stays := slices.ContainsFunc(p.Variants, func(v d.Variant) bool { return v.ID == b.ID })
		if b.Quantity > 0 && (p.Archived || !stays) {
			return d.ErrStockLeft
		}
	}
	return nil
}

func (s *Service) allowed(ctx context.Context, p d.Product) error {
	if !p.ForSchool() {
		return nil
	}
	open, err := s.School.SchoolGoods(ctx)
	if err == nil && !open {
		err = d.ErrSchoolGoods
	}
	return err
}

// goods finds sizes with their product.
type goods map[value.ID]struct {
	d.Variant
	Product d.Product
}

// goodsOf reads the shelf. closed leaves out what is archived.
func goodsOf(ctx context.Context, tx Session) (goods, error) {
	all, err := tx.Products(ctx)
	out := goods{}
	for _, p := range all {
		for _, v := range p.Variants {
			v.Archived = v.Archived || p.Archived
			out[v.ID] = struct {
				d.Variant
				Product d.Product
			}{v, p}
		}
	}
	return out, err
}

// pick refuses a size twice and one that is not sold.
func (g goods) pick(items []d.Pick) error {
	seen := make(map[value.ID]bool, len(items))
	for i, x := range items {
		if v, ok := g[x.Variant]; !ok || v.Archived || seen[x.Variant] {
			return &d.EntryError{Index: i, Err: d.ErrNotFound}
		}
		seen[x.Variant] = true
	}
	return nil
}

// Receive puts goods on the shelf at what they cost (FR-011).
func (s *Service) Receive(ctx context.Context, x Delivery, key string) (bool, error) {
	me, err := s.writer(ctx, ManageStock)
	if err != nil {
		return false, err
	}
	m := me.movement(d.Goods, key, 1)
	m.Via, m.Note = x.Via, x.Note
	picks := make([]d.Pick, len(x.Items))
	for i, item := range x.Items {
		picks[i] = item.Pick
		m.Lines = append(m.Lines, d.Line{Variant: item.Variant, Quantity: item.Quantity, Cost: item.Cost})
	}
	if m.Amount = m.Cost(); m.Amount == 0 {
		return false, &d.FieldError{Field: "body.items", Message: "Isi harga belinya. Barang gratis dicatat lewat hitung stok"}
	}
	return s.once(ctx, me, key, sameAs([]d.Movement{m}), func(tx Session) error {
		known, err := goodsOf(ctx, tx)
		if err != nil {
			return err
		}
		if err := known.pick(picks); err != nil {
			return err
		}
		for i, l := range m.Lines {
			m.Lines[i].Name = known[l.Variant].Product.Called(known[l.Variant].Variant)
		}
		return post(ctx, tx, m)
	})
}

// CountShelf brings the shelf to what somebody counted (FR-012).
func (s *Service) CountShelf(ctx context.Context, reason string, counted []d.Pick, key string) (bool, error) {
	me, err := s.writer(ctx, ManageStock)
	if err != nil {
		return false, err
	}
	m := me.movement(d.Count, key, 1)
	m.Note, m.Counted = reason, counted
	same := func(before []d.Movement) bool {
		return before[0].Kind == d.Count && before[0].Note == reason && before[0].Staff == me.Staff && slices.Equal(before[0].Counted, counted)
	}
	return s.once(ctx, me, key, same, func(tx Session) error {
		known, err := goodsOf(ctx, tx)
		if err != nil {
			return err
		}
		if err := known.pick(counted); err != nil {
			return err
		}
		for _, x := range counted {
			v := known[x.Variant]
			if quantity, cost := v.Counted(x.Quantity); quantity != 0 {
				m.Lines = append(m.Lines, d.Line{Variant: x.Variant, Name: v.Product.Called(v.Variant), Quantity: quantity, Cost: cost})
			}
		}
		m.Amount = max(m.Cost(), -m.Cost())
		return post(ctx, tx, m)
	})
}

// lines are what leaves the shelf, at the prices that are known now unless an order fixed them.
func (s *Service) lines(ctx context.Context, known goods, picks []d.Pick, fixed []d.OrderLine) ([]d.Line, value.Rupiah, error) {
	if err := known.pick(picks); err != nil {
		return nil, 0, err
	}
	out := make([]d.Line, len(picks))
	var total value.Rupiah
	for i, x := range picks {
		v := known[x.Variant]
		if err := s.allowed(ctx, v.Product); err != nil {
			return nil, 0, err
		}
		cost, err := v.Take(x.Quantity)
		if err != nil {
			return nil, 0, &d.EntryError{Index: i, Err: err}
		}
		price := v.Price
		if j := slices.IndexFunc(fixed, func(l d.OrderLine) bool { return l.Variant == x.Variant }); j >= 0 {
			price = fixed[j].Price
		}
		out[i] = d.Line{Variant: x.Variant, Name: v.Product.Called(v.Variant), Price: price, Quantity: -x.Quantity, Cost: -cost}
		total += price * value.Rupiah(x.Quantity)
	}
	return out, total, nil
}

// Sell records a sale (FR-013). One of an order ends it (FR-015).
func (s *Service) Sell(ctx context.Context, c Cart, key string) (bool, error) {
	me, err := s.writer(ctx, SellGoods)
	if err != nil {
		return false, err
	}
	if c.Student != nil {
		pupils, err := s.School.PupilsByID(ctx, []value.ID{*c.Student})
		if err != nil {
			return false, err
		}
		if _, ok := pupils[*c.Student]; !ok {
			return false, d.ErrNotFound
		}
	}
	m := me.movement(d.Sale, key, 1)
	m.Via, m.Order, m.Student, m.Amount = c.Via, c.Order, c.Student, c.Total
	return s.once(ctx, me, key, c.replay(me.Staff), func(tx Session) error {
		if err := buyer(ctx, tx, &m, c.Member); err != nil {
			return err
		}
		var fixed []d.OrderLine
		if c.Order != nil {
			o, err := tx.Order(ctx, *c.Order)
			if err != nil {
				return err
			}
			if c.Student == nil || o.Student != *c.Student {
				return d.ErrNotFound
			}
			if err := tx.SetOrder(ctx, o.ID, []string{d.Placed, d.Ready}, d.Collected, "", me.At); err != nil {
				return err
			}
			fixed = o.Lines
		}
		known, err := goodsOf(ctx, tx)
		if err != nil {
			return err
		}
		total := value.Rupiah(0)
		if m.Lines, total, err = s.lines(ctx, known, c.Picks, fixed); err != nil {
			return err
		}
		if total != c.Total {
			return d.ErrPriceChanged
		}
		return post(ctx, tx, m)
	})
}

// buyer names the member of a sale: the one that was picked, or the pupil's own membership.
func buyer(ctx context.Context, tx Session, m *d.Movement, member *value.ID) error {
	all, err := tx.Members(ctx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(x Member) bool {
		return x.LeftOn == nil && (member != nil && x.ID == *member || m.Student != nil && x.Student != nil && *x.Student == *m.Student)
	})
	if i < 0 && member != nil {
		return d.ErrNotFound
	}
	if i >= 0 {
		m.Member = &all[i].ID
		if m.Student == nil {
			m.Student = all[i].Student
		}
	}
	return nil
}

func (c Cart) replay(staff value.ID) func([]d.Movement) bool {
	return func(before []d.Movement) bool {
		return len(before) == 1 && before[0].Staff == staff && before[0].Via == c.Via &&
			id(before[0].Order) == id(c.Order) && c.sameBuyer(before[0]) && sold(before[0], c.Total, c.Picks)
	}
}

// The till may have filled in a pupil's membership or a member's pupil ID.
func (c Cart) sameBuyer(before d.Movement) bool {
	if c.Student == nil && c.Member == nil {
		return before.Student == nil && before.Member == nil
	}
	return (c.Student == nil || before.Student != nil && *c.Student == *before.Student) &&
		(c.Member == nil || before.Member != nil && *c.Member == *before.Member)
}

func sold(before d.Movement, total value.Rupiah, picks []d.Pick) bool {
	return before.Kind == d.Sale && before.Amount == total &&
		slices.EqualFunc(before.Lines, picks, func(l d.Line, p d.Pick) bool { return l.Variant == p.Variant && l.Quantity == -p.Quantity })
}

func (x Back) replay(staff value.ID) func([]d.Movement) bool {
	return func(before []d.Movement) bool {
		last := before[len(before)-1]
		exchanged := len(before) == 2 && len(x.Exchange) > 0 && sold(before[0], x.Total, x.Exchange)
		refunded := len(before) == 1 && len(x.Exchange) == 0 && x.Total == 0
		return (exchanged || refunded) && last.Kind == d.Return && last.Staff == staff && *last.ReturnOf == x.Sale && last.Via == x.Via &&
			slices.EqualFunc(last.Lines, x.Items, func(l d.Line, p d.Pick) bool { return l.Variant == p.Variant && l.Quantity == p.Quantity })
	}
}

// TakeBack returns the money of what comes back, and sells what goes out for it in the same step (FR-014).
func (s *Service) TakeBack(ctx context.Context, x Back, key string) (bool, error) {
	me, err := s.writer(ctx, SellGoods)
	if err != nil {
		return false, err
	}
	return s.once(ctx, me, key, x.replay(me.Staff), func(tx Session) error {
		sale, err := tx.Movement(ctx, x.Sale)
		if err != nil {
			return err
		}
		if sale.Kind != d.Sale {
			return d.ErrNotFound
		}
		m := me.movement(d.Return, key, 2)
		m.Via, m.ReturnOf, m.Member, m.Student = x.Via, &x.Sale, sale.Member, sale.Student
		if m.Lines, err = back(ctx, tx, sale.Movement, x.Items); err != nil {
			return err
		}
		for _, l := range m.Lines {
			m.Amount += l.Price * value.Rupiah(l.Quantity)
		}
		if len(x.Exchange) == 0 {
			if x.Total != 0 {
				return d.ErrPriceChanged
			}
			return post(ctx, tx, m)
		}
		known, err := goodsOf(ctx, tx)
		if err != nil {
			return err
		}
		out := me.movement(d.Sale, key, 1)
		out.Via, out.Member, out.Student, out.Amount = x.Via, sale.Member, sale.Student, x.Total
		total := value.Rupiah(0)
		if out.Lines, total, err = s.lines(ctx, known, x.Exchange, nil); err != nil {
			return err
		}
		if total != x.Total {
			return d.ErrPriceChanged
		}
		// The sale goes first, so that an empty pot can still give the money of the return.
		return post(ctx, tx, out, m)
	})
}

// back are the lines of a return: at the price and the cost of the sale, and never more than is left of it.
func back(ctx context.Context, tx Session, sale d.Movement, items []d.Pick) ([]d.Line, error) {
	returned, err := tx.Returns(ctx, sale.ID)
	if err != nil {
		return nil, err
	}
	out := make([]d.Line, len(items))
	for i, x := range items {
		j := slices.IndexFunc(sale.Lines, func(l d.Line) bool { return l.Variant == x.Variant })
		if j < 0 || slices.ContainsFunc(out[:i], func(l d.Line) bool { return l.Variant == x.Variant }) {
			return nil, &d.EntryError{Index: i, Err: d.ErrNotFound}
		}
		left := d.Shelf{Quantity: -sale.Lines[j].Quantity, Worth: -sale.Lines[j].Cost}
		for _, r := range returned {
			if r.Variant == x.Variant {
				left.Quantity, left.Worth = left.Quantity-r.Quantity, left.Worth-r.Cost
			}
		}
		cost, err := left.Take(x.Quantity)
		if err != nil {
			return nil, &d.EntryError{Index: i, Err: d.ErrReturned}
		}
		out[i] = d.Line{Variant: x.Variant, Name: sale.Lines[j].Name, Price: sale.Lines[j].Price, Quantity: x.Quantity, Cost: cost}
	}
	return out, nil
}

// Sales lists what was sold and came back in the last 90 days.
func (s *Service) Sales(ctx context.Context) (Sales, error) {
	var out Sales
	var me Caller
	var members []Member
	if err := s.reading(ctx, func(caller Caller, tx Session) error {
		me = caller
		out.Today = me.Today
		rows, err := tx.Movements(ctx, Wanted{Kinds: []string{d.Sale, d.Return}, Since: me.At.AddDate(0, 0, -daysShown)})
		if err != nil {
			return err
		}
		out.Items = left(rows)
		members, err = tx.Members(ctx)
		return err
	}); err != nil {
		return out, err
	}
	return out, s.nameSales(ctx, members, &out)
}

// left works out what can still come back. A return is always newer than its sale, so both are in the list.
func left(rows []Kept) []Sale {
	out := make([]Sale, len(rows))
	at := make(map[value.ID]int, len(rows))
	for i, m := range rows {
		out[i] = Sale{Kept: m, Left: map[value.ID]int32{}}
		at[m.ID] = i
		if m.Kind == d.Sale {
			for _, l := range m.Lines {
				out[i].Left[l.Variant] = -l.Quantity
			}
		}
	}
	for _, m := range rows {
		if m.Kind != d.Return {
			continue
		}
		if i, ok := at[*m.ReturnOf]; ok {
			for _, l := range m.Lines {
				out[i].Left[l.Variant] -= l.Quantity
			}
		}
	}
	return out
}

func (s *Service) nameSales(ctx context.Context, members []Member, out *Sales) error {
	staffOf := make(map[value.ID]value.ID, len(members))
	for _, m := range members {
		if m.Staff != nil {
			staffOf[m.ID] = *m.Staff
		}
	}
	var students, staff []value.ID
	seen := make([]value.ID, 0, len(out.Items))
	for _, x := range out.Items {
		seen, staff = append(seen, x.ID), append(staff, x.Staff)
		if x.Student != nil {
			students = append(students, *x.Student)
		} else if x.Member != nil {
			staff = append(staff, staffOf[*x.Member])
		}
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return err
	}
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return err
	}
	for i, x := range out.Items {
		if x.Student != nil {
			out.Items[i].Buyer = pupils[*x.Student].Name
		} else if x.Member != nil {
			out.Items[i].Buyer = out.Staff[staffOf[*x.Member]]
		}
	}
	return s.School.Seen(ctx, "listCoopSales", "coop.movement", seen)
}

// Orders lists the orders with what is missing for the open ones (FR-016).
func (s *Service) Orders(ctx context.Context) (Orders, error) {
	var out Orders
	var me Caller
	var orders []d.Order
	if err := s.reading(ctx, func(caller Caller, tx Session) (err error) {
		me = caller
		if orders, err = tx.Orders(ctx, me.At.AddDate(0, 0, -daysShown)); err != nil {
			return err
		}
		known, err := goodsOf(ctx, tx)
		out.Needs = needs(orders, known)
		return err
	}); err != nil {
		return out, err
	}
	students, seen := make([]value.ID, len(orders)), make([]value.ID, len(orders))
	for i, o := range orders {
		students[i], seen[i] = o.Student, o.ID
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return out, err
	}
	classes, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return out, err
	}
	for _, o := range orders {
		p := pupils[o.Student]
		p.Class = classes[o.Student]
		out.Items = append(out.Items, Wish{Order: o, Pupil: p})
	}
	return out, s.School.Seen(ctx, "listCoopOrders", "coop.order", seen)
}

func needs(orders []d.Order, known goods) []Need {
	at := map[value.ID]int{}
	var out []Need
	for _, o := range orders {
		if o.State != d.Placed && o.State != d.Ready {
			continue
		}
		for _, l := range o.Lines {
			i, ok := at[l.Variant]
			if !ok {
				i = len(out)
				at[l.Variant] = i
				out = append(out, Need{Variant: l.Variant, Name: known[l.Variant].Product.Called(known[l.Variant].Variant), OnShelf: known[l.Variant].Quantity})
			}
			out[i].Ordered += l.Quantity
		}
	}
	slices.SortFunc(out, func(a, b Need) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Variant.String(), b.Variant.String()))
	})
	return out
}

// ChangeOrder marks an order as ready, or cancels it with a reason (FR-015).
func (s *Service) ChangeOrder(ctx context.Context, order value.ID, to, reason string) error {
	me, err := s.writer(ctx, ChangeOrders)
	if err != nil {
		return err
	}
	from := []string{d.Placed}
	if to == d.Cancelled {
		from = []string{d.Placed, d.Ready}
		if reason == "" {
			return &d.FieldError{Field: "body.reason", Message: "Tulis alasannya. Wali membacanya"}
		}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		if _, err := tx.Order(ctx, order); err != nil {
			return err
		}
		if err := tx.SetOrder(ctx, order, from, to, reason, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "coop.order." + to, Target: "coop.order", ID: order, Fields: map[string]any{}})
	})
}
