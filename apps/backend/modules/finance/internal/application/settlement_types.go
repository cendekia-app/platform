package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CollectionRefundQuery struct {
	GatewayHistoryQuery
	Pending bool `query:"pending"`
}

type GatewayHistoryQuery struct {
	Cursor string `query:"cursor" maxLength:"36" pattern:"^[A-Fa-f0-9-]+$"`
	Limit  int32  `query:"limit" minimum:"1" maximum:"100" default:"50"`
}

type CollectionRefundCreate struct {
	CaptureID value.ID     `json:"captureId" format:"uuid" maxLength:"36"`
	Amount    value.Rupiah `json:"amount" format:"int64" minimum:"1" maximum:"100000000"`
	Reason    string       `json:"reason" enum:"excess,duplicate,unallocated" maxLength:"11"`
}

type CollectionRefund struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	CollectionRefundCreate
	PaymentID       value.ID     `json:"paymentId" format:"uuid" maxLength:"36"`
	RequestedByName string       `json:"requestedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	RequestedBy     value.ID     `json:"requestedBy" format:"uuid" maxLength:"36"`
	RequestedAt     time.Time    `json:"requestedAt" format:"date-time" maxLength:"40"`
	Channel         string       `json:"channel" enum:"va,qris" maxLength:"4"`
	Status          string       `json:"status" enum:"pending,approved,rejected,completed,failed" maxLength:"9"`
	Version         int32        `json:"version" minimum:"1" maximum:"2147483647"`
	Available       value.Rupiah `json:"available" format:"int64" minimum:"0" maximum:"100000000"`
	CanDecide       bool         `json:"canDecide"`
	Disputed        bool         `json:"disputed"`
}
type CollectionRefundPage struct {
	Items      []CollectionRefund `json:"items" maxItems:"100" nullable:"false"`
	NextCursor *string            `json:"nextCursor,omitempty" maxLength:"36" nullable:"false" format:"uuid"`
}
type GatewaySettlement struct {
	ProviderID value.ID     `json:"providerId" format:"uuid" maxLength:"36"`
	ID         value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Date       string       `json:"date" format:"date" maxLength:"10"`
	Gross      value.Rupiah `json:"gross" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Cost       value.Rupiah `json:"cost" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Withheld   value.Rupiah `json:"withheld" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Net        value.Rupiah `json:"net" format:"int64" minimum:"-9007199254740991" maximum:"9007199254740991"`
	Status     string       `json:"status" enum:"matched,waiting,bank,conflict,payment,refund,fee,net" maxLength:"8"`
	LineID     *value.ID    `json:"lineId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}
type GatewaySettlementPage struct {
	Items      []GatewaySettlement `json:"items" maxItems:"100" nullable:"false"`
	NextCursor *string             `json:"nextCursor,omitempty" maxLength:"36" nullable:"false" format:"uuid"`
}
type GatewayReportRequest struct {
	Day string `json:"day" format:"date" maxLength:"10"`
}
type GatewayReportResult struct {
	Day         string `json:"day" format:"date" maxLength:"10"`
	Settlements int32  `json:"settlements" minimum:"0" maximum:"2147483647"`
	Refunds     int32  `json:"refunds" minimum:"0" maximum:"2147483647"`
	Exceptions  int32  `json:"exceptions" minimum:"0" maximum:"2147483647"`
}
