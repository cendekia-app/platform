package ledger

import (
	"errors"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestApplyMovesNormalSideBalances(t *testing.T) {
	t.Parallel()
	cash, student := value.NewID(), value.NewID()
	accounts := map[AccountID]accountState{
		cash:    {ID: cash, Kind: KindCustodyCash},
		student: {ID: student, Kind: KindStudentSavings, Balance: 5_000},
	}
	after, err := apply(accounts, []Posting{{Account: cash, Amount: 10_000}, {Account: student, Amount: -10_000}})
	if err != nil {
		t.Fatal(err)
	}
	if after[0] != 10_000 || after[1] != 15_000 {
		t.Errorf("balances after = %v, want [10000 15000]", after)
	}
}

func TestApplyRefusesNegativeClosedAndMissing(t *testing.T) {
	t.Parallel()
	cash, student, closed := value.NewID(), value.NewID(), value.NewID()
	accounts := map[AccountID]accountState{
		cash:    {ID: cash, Kind: KindCustodyCash, Balance: 9_000},
		student: {ID: student, Kind: KindStudentSavings, Balance: 5_000},
		closed:  {ID: closed, Kind: KindStudentSavings, Closed: true},
	}
	_, err := apply(accounts, []Posting{{Account: student, Amount: 7_000}, {Account: cash, Amount: -7_000}})
	var ib *InsufficientBalanceError
	if !errors.As(err, &ib) || ib.Account != student || ib.Balance != 5_000 || ib.Shortfall != 2_000 {
		t.Errorf("err = %v, want insufficient balance 5000 short 2000 on the student", err)
	}
	if _, err := apply(accounts, []Posting{{Account: closed, Amount: -1}, {Account: cash, Amount: 1}}); !errors.Is(err, ErrAccountClosed) {
		t.Errorf("closed account: err = %v, want ErrAccountClosed", err)
	}
	if _, err := apply(accounts, []Posting{{Account: value.NewID(), Amount: -1}, {Account: cash, Amount: 1}}); !errors.Is(err, ErrAccountNotFound) {
		t.Errorf("missing account: err = %v, want ErrAccountNotFound", err)
	}
}

func TestApplyRefusesOverflow(t *testing.T) {
	t.Parallel()
	cash, student := value.NewID(), value.NewID()
	accounts := map[AccountID]accountState{
		cash:    {ID: cash, Kind: KindCustodyCash, Balance: 1<<63 - 1},
		student: {ID: student, Kind: KindStudentSavings, Balance: 1<<63 - 1},
	}
	if _, err := apply(accounts, []Posting{{Account: cash, Amount: 1}, {Account: student, Amount: -1}}); !errors.Is(err, ErrAmountOutOfRange) {
		t.Errorf("err = %v, want ErrAmountOutOfRange", err)
	}
}

func TestValidFields(t *testing.T) {
	t.Parallel()
	ok := Journal{Source: SourceTellerDeposit, SourceRef: value.NewID(), On: day(t, "2027-01-11"), Memo: "Setoran"}
	if !validFields(ok) {
		t.Fatal("a valid journal was refused")
	}
	bad := map[string]func(j *Journal){
		"reversal source":   func(j *Journal) { j.Source = SourceReversal },
		"bad source":        func(j *Journal) { j.Source = "Finance.Deposit" },
		"long source":       func(j *Journal) { j.Source = Source("finance." + strings.Repeat("a", 60)) },
		"zero source ref":   func(j *Journal) { j.SourceRef = value.ID{} },
		"zero day":          func(j *Journal) { j.On = value.Date{} },
		"long memo":         func(j *Journal) { j.Memo = strings.Repeat("a", 201) },
		"control character": func(j *Journal) { j.Memo = "a\nb" },
	}
	for name, mutate := range bad {
		j := ok
		mutate(&j)
		if validFields(j) {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestCheckDay(t *testing.T) {
	t.Parallel()
	locked, open := day(t, "2027-01-11"), day(t, "2027-01-12")
	cases := []struct {
		on   string
		want error
	}{
		{"2027-01-10", ErrDayLocked},
		{"2027-01-11", ErrDayLocked},
		{"2027-01-12", nil},
		{"2027-01-13", ErrDateOutOfRange},
	}
	for _, c := range cases {
		if err := checkDay(day(t, c.on), locked, true, open); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.on, err, c.want)
		}
	}
	if err := checkDay(day(t, "2020-01-01"), value.Date{}, false, open); err != nil {
		t.Errorf("never locked, past day: err = %v, want nil", err)
	}
}

func TestOpenDay(t *testing.T) {
	t.Parallel()
	next := day(t, "2027-01-14")
	if got := openDay(day(t, "2027-01-12"), day(t, "2027-01-11"), true, next); got != day(t, "2027-01-12") {
		t.Errorf("today after lock: %s", got)
	}
	if got := openDay(day(t, "2027-01-12"), day(t, "2027-01-12"), true, next); got != next {
		t.Errorf("today locked: %s, want next posting day", got)
	}
}
