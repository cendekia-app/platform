package application

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

type FeeStatementCredit struct {
	AccountLast4 string       `json:"accountLast4" minLength:"4" maxLength:"4" pattern:"^[0-9]{4}$"`
	ReceivedOn   string       `json:"receivedOn" format:"date" maxLength:"10"`
	Reference    string       `json:"reference" minLength:"4" maxLength:"64" pattern:"^[A-Za-z0-9][A-Za-z0-9_-]{3,63}$"`
	Amount       value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
}

type FeeStatementImport struct {
	BankAccountID value.ID             `json:"bankAccountId" format:"uuid" maxLength:"36"`
	Lines         []FeeStatementCredit `json:"lines" minItems:"1" maxItems:"200"`
}

type FeeStatementResult struct {
	Added    int32 `json:"added" minimum:"0" maximum:"200"`
	Repeated int32 `json:"repeated" minimum:"0" maximum:"200"`
}

type FeeStatementQuery struct {
	Suffix string `query:"suffix" minLength:"1" maxLength:"4" pattern:"^[A-Za-z0-9_-]{1,4}$"`
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" minLength:"36" maxLength:"36" pattern:"^[A-Fa-f0-9-]+$"`
	Status string `query:"status" enum:"all,pending,claimed" maxLength:"7" default:"pending"`
}

type FeeStatementLine struct {
	ID              value.ID     `json:"id" format:"uuid" maxLength:"36"`
	BankLabel       string       `json:"bankLabel" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	AccountLast4    string       `json:"accountLast4" minLength:"4" maxLength:"4" pattern:"^[0-9]{4}$"`
	ReceivedOn      string       `json:"receivedOn" format:"date" maxLength:"10"`
	ReferenceSuffix string       `json:"referenceSuffix" minLength:"4" maxLength:"4" pattern:"^[A-Za-z0-9_-]{4}$"`
	Amount          value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	Status          string       `json:"status" enum:"pending,claimed,conflict,gateway" maxLength:"8"`
	Suggested       *FeeInvoice  `json:"suggested,omitempty" nullable:"false"`
}

type FeeStatementPage struct {
	Items      []FeeStatementLine `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string            `json:"nextCursor,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
}

type FeeStatementConfirmation struct {
	FeeInvoiceID value.ID `json:"feeInvoiceId" format:"uuid" maxLength:"36"`
	Reference    string   `json:"reference" minLength:"4" maxLength:"64" pattern:"^[A-Za-z0-9][A-Za-z0-9_-]{3,63}$"`
	Checked      bool     `json:"checked"`
}
