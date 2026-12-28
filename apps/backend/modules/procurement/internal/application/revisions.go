package application

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

const (
	Rules    = "rules"
	Purchase = "purchase"
	Goods    = "goods"
	Repair   = "repair"
)

type Caller struct {
	d.Actor
	Today    value.Date
	At       time.Time
	All      bool
	UnitName string
}

type School interface {
	Seen(ctx context.Context, operation, kind string, ids []value.ID) error
	Caller(ctx context.Context, permission string, goods bool) (Caller, error)
	Staff(ctx context.Context, on value.Date) ([]d.ProcurementStaff, error)
}

type Record struct {
	d.ProcurementSaved
	Rules    *d.PurchaseRules
	Purchase *d.Purchase
	Goods    *d.SchoolGoods
	Job      *d.RepairJob `json:",omitempty"`
	Photo    []byte       `json:"-"`
}

type Command struct {
	Key     string
	Action  string
	ID      value.ID
	Version int32
	Body    any
}

type Revision struct {
	Record
	Kind        string
	By          Caller
	Action, Key string
	Digest      []byte
}

type Store interface {
	Within(ctx context.Context, write bool, fn func(Session) error) error
}

type Session interface {
	Retry(ctx context.Context, key string, digest []byte) (d.ProcurementSaved, bool, error)
	Load(ctx context.Context, kind string, id value.ID) (Record, error)
	Page(ctx context.Context, kind string, cursor, owner *value.ID) ([]Record, error)
	Jobs(ctx context.Context, cursor, owner *value.ID) ([]d.RepairJob, error)
	Photos(ctx context.Context, id value.ID, owner *value.ID) (d.RepairPhotos, error)
	Allocated(ctx context.Context, id value.ID, line int32) (int64, error)
	Append(ctx context.Context, r Revision) error
	Audit(ctx context.Context, action, kind string, record d.ProcurementSaved) error
}

type Service struct {
	Store  Store
	School School
}

type Stale struct{ Current int32 }

func (e *Stale) Error() string { return "stale revision" }

func (c Command) kind() string {
	switch c.Action {
	case ReportRepair, PlanMaintenance, AssignRepair, RequestRepairParts, CloseRepair:
		return Repair
	case SetPurchaseRules:
		return Rules
	case RegisterSchoolGoods, MoveSchoolGoods, LendSchoolGoods, ReturnSchoolGoods, CountSchoolGoods, AdjustSchoolSupply, RetireSchoolGoods:
		return Goods
	default:
		return Purchase
	}
}

func (c Command) staff() value.ID {
	switch x := c.Body.(type) {
	case d.MaintenancePlan:
		return x.WorkerID
	case d.RepairAssignment:
		return x.WorkerID
	case d.GoodsRegistration:
		return x.CustodianID
	case d.GoodsLoan:
		return x.BorrowerID
	case d.GoodsLocation:
		return x.CustodianID
	}
	return value.ID{}
}

func (s Service) Write(ctx context.Context, c Command) (d.ProcurementSaved, bool, error) {
	var result d.ProcurementSaved
	var replay bool
	kind := c.kind()
	by, err := s.School.Caller(ctx, c.Action, kind == Goods)
	if err != nil {
		return result, false, err
	}
	if err = s.purchaseAccess(ctx, c); err != nil {
		return result, false, err
	}
	data, err := json.Marshal(struct {
		Command
		Actor d.Actor
	}{c, by.Actor})
	if err != nil {
		return result, false, fmt.Errorf("encode procurement command: %w", err)
	}
	digest := sha256.Sum256(data)
	var staff []d.ProcurementStaff
	needsStaff := slices.Contains([]string{RegisterSchoolGoods, MoveSchoolGoods, LendSchoolGoods, PlanMaintenance, AssignRepair}, c.Action)
	if needsStaff {
		staff, err = s.School.Staff(ctx, by.Today)
		if err != nil {
			return result, false, err
		}
	}
	err = s.Store.Within(ctx, true, func(tx Session) error {
		saved, ok, err := tx.Retry(ctx, c.Key, digest[:])
		if err != nil {
			return err
		}
		if ok {
			result, replay = saved, true
			return nil
		}
		if needsStaff {
			if !slices.ContainsFunc(staff, func(person d.ProcurementStaff) bool { return person.ID == c.staff() }) {
				return d.ErrEmployee
			}
		}
		r, err := c.apply(ctx, tx, by)
		if err != nil {
			return err
		}
		result = r.ProcurementSaved
		if err = tx.Append(ctx, Revision{r, kind, by, c.Action, c.Key, digest[:]}); err != nil {
			return err
		}
		return tx.Audit(ctx, c.Action, kind, result)
	})
	return result, replay, err
}

func (s Service) purchaseAccess(ctx context.Context, c Command) error {
	if c.Action == RequestRepairParts {
		_, err := s.School.Caller(ctx, RequestPurchase, false)
		return err
	}
	if x, ok := c.Body.(d.GoodsRegistration); ok && x.PurchaseID != nil {
		reader, err := s.School.Caller(ctx, ListPurchases, false)
		if err != nil {
			return err
		}
		if !reader.All {
			return d.ErrSource
		}
	}
	return nil
}

func (c Command) apply(ctx context.Context, tx Session, by Caller) (Record, error) {
	kind := c.kind()
	r := Record{ProcurementSaved: d.ProcurementSaved{ID: value.NewID()}}
	if !slices.Contains([]string{RequestPurchase, RegisterSchoolGoods, ReportRepair, PlanMaintenance}, c.Action) {
		current, err := tx.Load(ctx, kind, c.ID)
		if err != nil {
			return r, err
		}
		if current.Version != c.Version {
			return r, &Stale{current.Version}
		}
		if current.Version != 0 {
			r = current
		}
	}
	r.Version++
	if kind == Repair {
		return c.repair(ctx, tx, by, r)
	}
	switch x := c.Body.(type) {
	case d.PurchaseRules:
		r.Rules = &x
		return r, x.Validate()
	case d.PurchaseRequest:
		rules, err := tx.Load(ctx, Rules, value.ID{})
		if err != nil {
			return r, err
		}
		p, err := d.Submit(x, rules.Rules, by.Actor, by.Today)
		r.Purchase = &p
		return r, err
	case d.GoodsRegistration:
		if err := x.Validate(by.Today); err != nil {
			return r, err
		}
		if x.PurchaseID != nil {
			p, err := tx.Load(ctx, Purchase, *x.PurchaseID)
			if err != nil {
				return r, err
			}
			used, err := tx.Allocated(ctx, *x.PurchaseID, *x.Line)
			if err != nil {
				return r, err
			}
			if err = x.CheckReceipt(*p.Purchase, used); err != nil {
				return r, err
			}
		}
		r.Goods = &d.SchoolGoods{Registration: x}
		return r, nil
	default:
		return r, c.advance(r, by)
	}
}

func (c Command) advance(r Record, by Caller) error {
	switch x := c.Body.(type) {
	case d.PurchaseDecision:
		if c.Action == ReviewPurchaseCorrection {
			return r.Purchase.Review(by.Actor, x)
		}
		return r.Purchase.Decide(by.Actor, x)
	case d.FoundationDecision:
		return r.Purchase.RecordFoundation(by.Actor, x)
	case d.PurchaseOrder:
		return r.Purchase.Award(x)
	case d.PurchaseDelivery:
		return r.Purchase.Receive(x)
	case d.PurchaseInvoice:
		return r.Purchase.Bill(x)
	case d.PurchasePayment:
		return r.Purchase.Pay(x, by.Today)
	case d.PurchaseCorrection:
		return r.Purchase.Correct(by.Actor, x)
	case d.GoodsLocation:
		return r.Goods.Move(x)
	case d.GoodsLoan:
		return r.Goods.Lend(x, by.Today)
	case d.GoodsReturn:
		return r.Goods.Return(x)
	case d.GoodsCount:
		return r.Goods.Count(x, by.Today)
	case d.GoodsAdjustment:
		return r.Goods.Adjust(x)
	case d.GoodsRetirement:
		return r.Goods.Retire(x, by.Today)
	}
	return d.ErrInvalid
}
