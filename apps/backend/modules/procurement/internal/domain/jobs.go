package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

type RepairReport struct {
	Place  string `json:"place" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Issue  string `json:"issue" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
	Danger bool   `json:"danger"`
	Photo  []byte `json:"photo,omitempty" maxLength:"699052" format:"byte" contentEncoding:"base64" nullable:"false"`
}

type RepairAssignment struct {
	WorkerID value.ID   `json:"workerId" format:"uuid" maxLength:"36"`
	Due      value.Date `json:"due" format:"date" maxLength:"10"`
	Urgent   bool       `json:"urgent"`
}

type MaintenancePlan struct {
	Place    string     `json:"place" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Issue    string     `json:"issue" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
	WorkerID value.ID   `json:"workerId" format:"uuid" maxLength:"36"`
	Due      value.Date `json:"due" format:"date" maxLength:"10"`
}

type RepairCompletion struct {
	Result string `json:"result" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
	Safe   bool   `json:"safe"`
	Photo  []byte `json:"photo" minLength:"1" maxLength:"699052" format:"byte" contentEncoding:"base64"`
}

type RepairPhotos struct {
	Before []byte `json:"before,omitempty" maxLength:"699052" format:"byte" contentEncoding:"base64" nullable:"false"`
	After  []byte `json:"after,omitempty" maxLength:"699052" format:"byte" contentEncoding:"base64" nullable:"false"`
}

type RepairRegister struct {
	Today      value.Date         `json:"today" format:"date" maxLength:"10"`
	Staff      []ProcurementStaff `json:"staff" maxItems:"10000" nullable:"false"`
	Items      []RepairJob        `json:"items" maxItems:"50" nullable:"false"`
	NextCursor *value.ID          `json:"nextCursor,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}

type RepairJob struct {
	ProcurementSaved
	Place      string            `json:"place" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]+$"`
	Issue      string            `json:"issue" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
	Danger     bool              `json:"danger"`
	Planned    bool              `json:"planned"`
	HasPhoto   bool              `json:"hasPhoto"`
	Reported   value.Date        `json:"reported" format:"date" maxLength:"10"`
	Closed     *value.Date       `json:"closed,omitempty" format:"date" maxLength:"10" nullable:"false"`
	Result     string            `json:"result,omitempty" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$" nullable:"false"`
	PurchaseID *value.ID         `json:"purchaseId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Reporter   ProcurementStaff  `json:"reporter"`
	Assignment *RepairAssignment `json:"assignment,omitempty" nullable:"false"`
	Worker     string            `json:"worker,omitempty" maxLength:"180" pattern:"^[^\\x00-\\x1f]*$"`
}
