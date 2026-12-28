package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type ChildBill struct {
	ID            value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Title         string       `json:"title" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	DueOn         string       `json:"dueOn" format:"date" maxLength:"10"`
	Balance       value.Rupiah `json:"balance" format:"int64" minimum:"0" maximum:"100000000"`
	Version       int32        `json:"version" minimum:"1" maximum:"2147483647"`
	InstructionID *value.ID    `json:"instructionId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}

type ChildBills struct {
	Items      []ChildBill `json:"items" maxItems:"50" nullable:"false"`
	NextCursor *string     `json:"nextCursor,omitempty" maxLength:"36" nullable:"false" format:"uuid"`
	CanPay     bool        `json:"canPay"`
}

type CollectionRequest struct {
	InvoiceID value.ID `json:"invoiceId" format:"uuid" maxLength:"36"`
	Version   int32    `json:"version" minimum:"1" maximum:"2147483647"`
	Channel   string   `json:"channel" enum:"va,qris" maxLength:"4"`
}

type CollectionInstruction struct {
	ID             value.ID     `json:"id" format:"uuid" maxLength:"36"`
	InvoiceID      value.ID     `json:"invoiceId" format:"uuid" maxLength:"36"`
	Merchant       string       `json:"merchant" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Channel        string       `json:"channel" enum:"va,qris" maxLength:"4"`
	Amount         value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	ExpiresAt      time.Time    `json:"expiresAt" format:"date-time" maxLength:"40"`
	Status         string       `json:"status" enum:"pending,expired,changed,paid,partial,review" maxLength:"8"`
	VirtualAccount string       `json:"virtualAccount,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	QRCode         string       `json:"qrCode,omitempty" maxLength:"32768" format:"byte"`
	Receipt        *FeeReceipt  `json:"receipt,omitempty" nullable:"false"`
}

type GatewayPayment struct {
	ID         value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Channel    string       `json:"channel" enum:"va,qris" maxLength:"4"`
	ReceivedAt time.Time    `json:"receivedAt" format:"date-time" maxLength:"40"`
	Amount     value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	Applied    value.Rupiah `json:"applied" format:"int64" minimum:"0" maximum:"100000000"`
	Available  value.Rupiah `json:"available" format:"int64" minimum:"0" maximum:"100000000"`
	Held       value.Rupiah `json:"held" format:"int64" minimum:"0" maximum:"100000000"`
	Reason     string       `json:"reason" enum:"applied,excess,unavailable,expired,duplicate,amount,settled,changed" maxLength:"11"`
	Disputed   bool         `json:"disputed"`
	ReceiptID  *value.ID    `json:"receiptId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}

type GatewayPage struct {
	Items      []GatewayPayment `json:"items" maxItems:"100" nullable:"false"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"36" nullable:"false" format:"uuid"`
}

type GatewayQuery struct {
	Cursor string `query:"cursor" maxLength:"36" pattern:"^[A-Fa-f0-9-]+$"`
	Limit  int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
	Held   bool   `query:"held" default:"false"`
}
