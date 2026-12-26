// Package application keeps pocket money and the stalls that sell for it, over the module's own store and the facts of others.
package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// Permissions decide what a caller reaches: the whole unit, or what a task gives them.
const (
	ReadRules         = "canteen.rules.read"
	SetRules          = "canteen.rules.update"
	ReadPocket        = "canteen.pocket.read"
	MovePocket        = "canteen.pocket.create"
	SetLimit          = "canteen.limit.update"
	ReadCorrections   = "canteen.correction.read"
	AskCorrection     = "canteen.correction.create"
	DecideCorrections = "canteen.correction.approve"
	ReadReport        = "canteen.report.read"
	ReadStalls        = "canteen.stall.read"
	ManageStalls      = "canteen.stall.update"
	SetMenu           = "canteen.menu.update"
	PayStalls         = "canteen.payment.create"
	SellAtStall       = "canteen.sale.create"
	ReadSales         = "canteen.sale.read"
)

// daysShown is how far back movements are listed for a keeper, a cashier's stall and a guardian (FR-018).
const daysShown = 90

type (
	// Caller is the signed-in person. All means the whole unit. Staff is zero without a staff record.
	Caller struct {
		Account, Staff, Unit value.ID
		At                   time.Time
		Today                value.Date
		All                  bool
	}
	// Pupil is one of the unit, also after leaving it. Class is empty without a place in one.
	Pupil struct {
		ID          value.ID
		Name, Class string
		Active      bool
	}
	// Colleague works at the unit.
	Colleague struct {
		ID   value.ID
		Name string
	}
	// Card is what an identity card says.
	Card struct {
		Student value.ID
		Blocked bool
	}
)

// School answers what other modules know. It refuses a unit without the flag.
type School interface {
	Caller(ctx context.Context, permission string) (Caller, error)
	OutsideStalls(ctx context.Context) (bool, error)
	// Classes names the class of every pupil who has a place in one on the day.
	Classes(ctx context.Context, on value.Date) (map[value.ID]string, error)
	// PupilsByID leaves out pupils of another unit. It knows no classes.
	PupilsByID(ctx context.Context, ids []value.ID) (map[value.ID]Pupil, error)
	// Works answers ErrNotFound for staff who do not work here on the day.
	Works(ctx context.Context, staff value.ID, on value.Date) error
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Colleagues lists who works here on the day, by name.
	Colleagues(ctx context.Context, on value.Date) ([]Colleague, error)
	// Card answers ErrCardUnknown for a code that belongs to no pupil of the unit.
	Card(ctx context.Context, code string) (Card, error)
	// Seen logs who was read about; an unlogged read shows nothing.
	Seen(ctx context.Context, operation, target string, ids []value.ID) error
}

// Change is what a write leaves in the audit log. Fields never hold a name, a note or a reason.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Store interface {
	// Within runs fn in one transaction of the unit.
	Within(ctx context.Context, fn func(Session) error) error
	// Moving is Within for one writer of money at a time, so what fn reads is still true when it posts (NFR-001).
	Moving(ctx context.Context, fn func(Session) error) error
}

type (
	// Rules are what the school decided. An empty limit is no limit.
	Rules struct {
		Limit   *value.Rupiah
		Version int32
		Keepers []value.ID
	}
	// Pots is all the school holds and owes: cash by who has it, and what each stall is owed.
	Pots struct {
		Bank, Pocket value.Rupiah
		Cash, Owed   map[value.ID]value.Rupiah
	}
	// Kept is a movement as it is on record.
	Kept struct {
		d.Movement
		Corrected string // the state of the last request, empty without one
		Returned  bool   // a purchase that was taken back
	}
	// Wanted narrows a list of movements. A nil field does not narrow.
	Wanted struct {
		Student, Stall *value.ID
		Between        bool      // pots only
		Of             *value.ID // staff on either side of a move between pots
		Since          time.Time
	}
)

type Session interface {
	Record(ctx context.Context, c Change) error
	Money
	Stalls
	Rules(ctx context.Context) (Rules, error)
	// SaveRules stores version r.Version over the one before it.
	SaveRules(ctx context.Context, r Rules, by value.ID, at time.Time) error
	SaveLimit(ctx context.Context, student value.ID, limit *value.Rupiah, setBy string, by value.ID, at time.Time) error
	// AddCorrection answers ErrAsked when the movement has a request that waits or was approved.
	AddCorrection(ctx context.Context, c d.Correction) error
	Correction(ctx context.Context, id value.ID) (d.Correction, error)
	// Corrections lists those that wait and those that were decided since, newest first.
	Corrections(ctx context.Context, since time.Time) ([]d.Correction, error)
	// Decide answers ErrDecided when somebody was first.
	Decide(ctx context.Context, c d.Correction) error
}

type Money interface {
	// Purses holds an entry for every pupil who has or had money, spent something on the day or has a limit; with students
	// given, for each of those.
	Purses(ctx context.Context, day value.Date, students ...value.ID) (map[value.ID]d.Purse, error)
	Pots(ctx context.Context) (Pots, error)
	// ByKey lists what a request recorded before, by pupil.
	ByKey(ctx context.Context, key string) ([]d.Movement, error)
	// Post records movements with their journals, all or none. It answers an EntryError with ErrBalanceShort for a pupil and
	// ErrCashShort for a pot or stall that has too little.
	Post(ctx context.Context, ms []d.Movement) error
	// Undo reverses the journal of a movement.
	Undo(ctx context.Context, m d.Movement, c d.Correction) error
	// Movements lists the newest first, at most 1,000.
	Movements(ctx context.Context, w Wanted) ([]Kept, error)
	Movement(ctx context.Context, id value.ID) (Kept, error)
	Month(ctx context.Context, first, last value.Date) (Month, error)
}

type Stalls interface {
	// Stalls lists all of them by name with their cashiers and menu, archived ones included.
	Stalls(ctx context.Context) ([]d.Stall, error)
	// SaveStall stores version s.Version of a stall over the one before it, without its menu.
	SaveStall(ctx context.Context, s d.Stall) error
	// SaveMenu stores version s.Version over the one before it. An item that is left out is taken off the menu.
	SaveMenu(ctx context.Context, s d.Stall) error
}

type (
	// Month is what happened to the pocket money of a month.
	Month struct {
		Opening, Closing value.Rupiah
		Kinds            []MonthKind
		Late             int32
		Stalls           map[value.ID]StallMonth
		Cash, Bank       value.Rupiah // at the end
	}
	// MonthKind sums one kind of movement as it changed pocket money. Corrected is a kind of its own.
	MonthKind struct {
		Kind  string
		Count int32
		Sum   value.Rupiah
	}
	// StallMonth is what the school owed a stall, and why.
	StallMonth struct{ Opening, Sold, Refunded, Paid, Corrected, Closing value.Rupiah }
)

// Corrected is the kind of a reversal in a month.
const Corrected = "corrected"
