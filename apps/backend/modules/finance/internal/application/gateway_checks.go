package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type GatewayReconciliationQuery struct {
	GatewayHistoryQuery
	History bool `query:"history"`
}

type GatewayReconciliationPage struct {
	Items      []GatewayReconciliation `json:"items" maxItems:"100" nullable:"false"`
	NextCursor *string                 `json:"nextCursor,omitempty" maxLength:"36" nullable:"false" format:"uuid"`
}

type GatewayIssue struct {
	Kind      string        `json:"kind" enum:"journal,receipt,payment,unbatched,withholding,unconfirmed,bank,statement,disputed,conflict,refund,fee,net" maxLength:"12"`
	Reference value.ID      `json:"reference" format:"uuid" maxLength:"36"`
	Wanted    *value.Rupiah `json:"wanted,omitempty" format:"int64" minimum:"0" maximum:"9007199254740991" nullable:"false"`
	Observed  *value.Rupiah `json:"observed,omitempty" format:"int64" minimum:"0" maximum:"9007199254740991" nullable:"false"`
}

type GatewayReconciliation struct {
	ID         value.ID       `json:"id" format:"uuid" maxLength:"36"`
	ThroughOn  string         `json:"throughOn" format:"date" maxLength:"10"`
	CheckedAt  time.Time      `json:"checkedAt" format:"date-time" maxLength:"40"`
	Source     string         `json:"source" enum:"nightly,retry" maxLength:"7"`
	Status     string         `json:"status" enum:"matched,review,incomplete" maxLength:"10"`
	Captured   value.Rupiah   `json:"captured" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Applied    value.Rupiah   `json:"applied" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Refunded   value.Rupiah   `json:"refunded" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Gross      value.Rupiah   `json:"gross" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Cost       value.Rupiah   `json:"cost" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Withheld   value.Rupiah   `json:"withheld" format:"int64" minimum:"0" maximum:"9007199254740991"`
	Bank       value.Rupiah   `json:"bank" format:"int64" minimum:"0" maximum:"9007199254740991"`
	IssueCount int32          `json:"issueCount" minimum:"0" maximum:"2147483647"`
	Issues     []GatewayIssue `json:"issues" maxItems:"100" nullable:"false"`
}
