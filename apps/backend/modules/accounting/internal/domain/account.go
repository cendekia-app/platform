package domain

import (
	"regexp"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// AccountText is what a person may change on an account.
type AccountText struct {
	Code, Name string
	Line       Line
	Archived   bool
}

// Account is one account of the school's chart.
type Account struct {
	ID value.ID
	AccountText
	// Filled are the accounts of finance whose postings appear here.
	Filled []ledger.Kind
	// Locked means that only finance posts here.
	Locked  bool
	Version int32
}

var accountCode = regexp.MustCompile(`^[0-9]{3,8}$`)

// Clean trims and checks the text of an account.
func (t AccountText) Clean() (AccountText, error) {
	t.Name = strings.Join(strings.Fields(t.Name), " ")
	switch {
	case !accountCode.MatchString(t.Code):
		return t, &FieldError{"body.code", "Isi kode dengan 3 sampai 8 angka"}
	case t.Name == "":
		return t, &FieldError{"body.name", "Isi nama akun"}
	case t.Line.Kind() == "":
		return t, &FieldError{"body.line", "Pilih baris laporan"}
	}
	return t, nil
}

// Change applies new text. used tells whether an entry names the account.
func (a *Account) Change(t AccountText, used bool) error {
	t, err := t.Clean()
	if err != nil {
		return err
	}
	if len(a.Filled) > 0 && (t.Archived || t.Line != a.Line) {
		return ErrAccountInUse
	}
	if used && t.Line != a.Line && (t.Line.Kind() != a.Line.Kind() || t.Line.counted() || a.Line.counted()) {
		return ErrAccountInUse
	}
	a.AccountText = t
	a.Version++
	return nil
}

// FundText is what a person may change on a fund.
type FundText struct {
	Name     string
	Archived bool
}

// Fund is money of one purpose. A restricted fund may only pay for what its giver allowed.
type Fund struct {
	ID value.ID
	FundText
	Restricted bool
	// General is the fund of everything finance records. It is free and cannot be archived.
	General bool
	Version int32
}

// Clean trims and checks the text of a fund.
func (t FundText) Clean() (FundText, error) {
	if t.Name = strings.Join(strings.Fields(t.Name), " "); t.Name == "" {
		return t, &FieldError{"body.name", "Isi nama dana"}
	}
	return t, nil
}

// Change applies new text.
func (f *Fund) Change(t FundText) error {
	t, err := t.Clean()
	if err != nil {
		return err
	}
	if f.General && t.Archived {
		return &FieldError{"body.archived", "Dana ini dipakai untuk uang sekolah dan tabungan"}
	}
	f.FundText = t
	f.Version++
	return nil
}

// Chart is every account and fund of a school.
type Chart struct {
	Accounts []Account
	Funds    []Fund
}

// Account finds an account.
func (c Chart) Account(id value.ID) (Account, bool) {
	for _, a := range c.Accounts {
		if a.ID == id {
			return a, true
		}
	}
	return Account{}, false
}

// Fund finds a fund.
func (c Chart) Fund(id value.ID) (Fund, bool) {
	for _, f := range c.Funds {
		if f.ID == id {
			return f, true
		}
	}
	return Fund{}, false
}

// General is the fund of what finance records.
func (c Chart) General() value.ID {
	for _, f := range c.Funds {
		if f.General {
			return f.ID
		}
	}
	return value.ID{}
}

// Holder finds the account that shows a kind of finance account.
func (c Chart) Holder(k ledger.Kind) (Account, bool) {
	for _, a := range c.Accounts {
		for _, filled := range a.Filled {
			if filled == k {
				return a, true
			}
		}
	}
	return Account{}, false
}

// OpeningAccount takes the difference of an opening balance.
func (c Chart) OpeningAccount() (Account, bool) { return c.Holder(ledger.KindOpeningBalance) }

var startingAccounts = []struct {
	code, name string
	line       Line
	locked     bool
	filled     []ledger.Kind
}{
	{"1110", "Kas biaya sekolah", Cash, false, []ledger.Kind{ledger.KindFeeCash, ledger.KindContributionCash}},
	{"1120", "Bank biaya sekolah", Cash, false, []ledger.Kind{ledger.KindFeeBank, ledger.KindContributionBank}},
	{"1130", "Kas kecil", Cash, false, nil},
	{"1140", "Bank BOS", Cash, false, nil},
	{"1150", "Kas tabungan murid", Cash, true, []ledger.Kind{ledger.KindCustodyCash}},
	{"1160", "Bank tabungan murid", Cash, true, []ledger.Kind{ledger.KindBank}},
	{"1210", "Piutang biaya sekolah", Receivable, true, []ledger.Kind{ledger.KindFeeReceivable}},
	{"1220", "Piutang pegawai", Receivable, true, []ledger.Kind{ledger.KindStaffReceivable}},
	{"1230", "Pembayaran daring belum cair", Receivable, true, []ledger.Kind{ledger.KindFeeClearing}},
	{"1310", "Perlengkapan", OtherCurrent, false, nil},
	{"1320", "Biaya dibayar di muka", OtherCurrent, false, nil},
	{"1410", "Investasi jangka pendek", ShortInvestment, false, nil},
	{"1510", "Tanah", Fixed, false, nil},
	{"1520", "Gedung", Fixed, false, nil},
	{"1530", "Peralatan dan mebel", Fixed, false, nil},
	{"1540", "Kendaraan", Fixed, false, nil},
	{"1590", "Akumulasi penyusutan", Fixed, false, nil},
	{"1610", "Investasi jangka panjang", Investment, false, nil},
	{"2110", "Utang usaha", Payable, false, nil},
	{"2120", "Utang dari potongan tabungan", Payable, true, []ledger.Kind{ledger.KindPayableRecipient}},
	{"2130", "Selisih kas belum dijelaskan", Payable, true, []ledger.Kind{ledger.KindSuspense}},
	{"2140", "Setoran tabungan belum dihitung", Payable, true, []ledger.Kind{ledger.KindDepositClearing}},
	{"2150", "Pembayaran biaya belum dicatat ulang", Payable, true, []ledger.Kind{ledger.KindFeeUnallocated}},
	{"2160", "Pembayaran daring belum dicocokkan", Payable, true, []ledger.Kind{ledger.KindGatewaySuspense}},
	{"2170", "Uang lebih yang harus dikembalikan", Payable, true, []ledger.Kind{ledger.KindRefundPayable}},
	{"2210", "Pendapatan diterima di muka", Deferred, false, nil},
	{"2310", "Tabungan murid", Savings, true, []ledger.Kind{ledger.KindStudentSavings}},
	{"2410", "Utang bank jangka panjang", LongPayable, false, nil},
	{"2510", "Kewajiban imbalan kerja", Benefits, false, nil},
	{"3110", "Saldo awal aset neto", Opening, false, []ledger.Kind{ledger.KindOpeningBalance}},
	{"3210", "Pelepasan pembatasan", Release, false, nil},
	{"4110", "Uang sekolah", Service, false, []ledger.Kind{ledger.KindFeeIncome}},
	{"4120", "Infak dan sumbangan", Donation, false, []ledger.Kind{ledger.KindContributionIncome}},
	{"4130", "Dana BOS", Donation, false, nil},
	{"4140", "Bantuan pemerintah lain", Donation, false, nil},
	{"4210", "Pendapatan bunga", InvestmentGain, false, nil},
	{"4310", "Penerimaan dari lembaga lain", FromUnits, false, nil},
	{"4910", "Pendapatan lain", OtherIncome, false, nil},
	{"5110", "Gaji guru dan pegawai", Salaries, false, nil},
	{"5120", "Honor dan tunjangan", Salaries, false, nil},
	{"5210", "Jasa profesional", Professional, false, nil},
	{"5310", "Alat tulis dan perlengkapan", Administrative, false, nil},
	{"5320", "Listrik, air, dan internet", Administrative, false, nil},
	{"5330", "Pemeliharaan", Administrative, false, nil},
	{"5340", "Kegiatan murid", Administrative, false, nil},
	{"5350", "Buku dan bahan ajar", Administrative, false, nil},
	{"5360", "Biaya layanan pembayaran daring", Administrative, false, []ledger.Kind{ledger.KindGatewayExpense}},
	{"5410", "Penyusutan", Depreciation, false, nil},
	{"5510", "Bunga pinjaman", Interest, false, nil},
	{"5810", "Penyaluran ke lembaga lain", ToUnits, false, nil},
	{"5910", "Beban lain", OtherExpense, false, nil},
}

// DefaultChart is what a school starts with. There is no official chart for private schools, so names are those a treasurer
// uses and every account may be renamed.
func DefaultChart() Chart {
	var c Chart
	for _, a := range startingAccounts {
		c.Accounts = append(c.Accounts, Account{ID: value.NewID(), AccountText: AccountText{Code: a.code, Name: a.name, Line: a.line}, Filled: a.filled, Locked: a.locked, Version: 1})
	}
	c.Funds = []Fund{
		{ID: value.NewID(), FundText: FundText{Name: "Umum"}, General: true, Version: 1},
		{ID: value.NewID(), FundText: FundText{Name: "BOS"}, Restricted: true, Version: 1},
	}
	return c
}
