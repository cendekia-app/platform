// Package domain defines school meal services and class portions.
package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

type MealSaved struct {
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type Portions struct {
	Regular int32 `json:"regular" minimum:"0" maximum:"100000"`
	Special int32 `json:"special" minimum:"0" maximum:"100000"`
}
type ClassPortions struct {
	Group value.ID `json:"group" format:"uuid" maxLength:"36"`
	Count Portions `json:"count"`
}
type MealPlan struct {
	Day         value.Date      `json:"day" format:"date" maxLength:"10"`
	Slot        string          `json:"slot" enum:"dawn,breakfast,lunch,snack,dinner,iftar" maxLength:"10"`
	Source      string          `json:"source" enum:"mbg,kitchen" maxLength:"7"`
	Supplier    string          `json:"supplier" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Menu        string          `json:"menu" minLength:"1" maxLength:"400" pattern:"^[^\\x00-\\x1f]+$"`
	Alternative string          `json:"alternative" maxLength:"400" pattern:"^[^\\x00-\\x1f]*$"`
	Classes     []ClassPortions `json:"classes" nullable:"false" minItems:"1" maxItems:"250"`
}
type MealCancellation struct {
	Reason string `json:"reason" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
}
type MealReceipt struct {
	Time      string   `json:"time" minLength:"5" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	Reference string   `json:"reference" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Packaging string   `json:"packaging" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]+$"`
	Arrived   Portions `json:"arrived"`
	Rejected  Portions `json:"rejected"`
	Check     string   `json:"check" enum:"pass,stop" maxLength:"4"`
	Notes     string   `json:"notes" minLength:"1" maxLength:"400" pattern:"^[^\\x00-\\x1f]+$"`
}
type MealHandoff struct {
	Group   value.ID `json:"group" format:"uuid" maxLength:"36"`
	Served  Portions `json:"served"`
	Checked bool     `json:"checked"`
}
type MealReturn struct {
	Returns  string `json:"returns" minLength:"1" maxLength:"240" pattern:"^[^\\x00-\\x1f]+$"`
	FollowUp string `json:"followUp" minLength:"1" maxLength:"400" pattern:"^[^\\x00-\\x1f]+$"`
}
type MealGroup struct {
	Group  value.ID  `json:"group" format:"uuid" maxLength:"36"`
	Name   string    `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]+$"`
	Served *Portions `json:"served,omitempty" nullable:"false"`
}
type MealService struct {
	ID           value.ID          `json:"id" format:"uuid" maxLength:"36"`
	Version      int32             `json:"version" minimum:"1" maximum:"2147483647"`
	Plan         MealPlan          `json:"plan"`
	Duty         value.ID          `json:"duty" format:"uuid" maxLength:"36"`
	Groups       []MealGroup       `json:"groups" nullable:"false" maxItems:"250"`
	Receipt      *MealReceipt      `json:"receipt,omitempty" nullable:"false"`
	Closing      *MealReturn       `json:"closing,omitempty" nullable:"false"`
	Cancellation *MealCancellation `json:"cancellation,omitempty" nullable:"false"`
}
type MealWeek struct {
	Today value.Date    `json:"today" format:"date" maxLength:"10"`
	Start value.Date    `json:"start" format:"date" maxLength:"10"`
	Me    value.ID      `json:"me" format:"uuid" maxLength:"36"`
	Items []MealService `json:"items" nullable:"false"`
}
type MealPupil struct {
	Name    string `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]+$"`
	Allergy string `json:"allergy" maxLength:"1000" pattern:"^[^\\x00]*$"`
}
type AllergyCheck struct {
	Pupils      []MealPupil `json:"pupils" nullable:"false" maxItems:"200"`
	Unavailable int32       `json:"unavailable" minimum:"0" maximum:"200"`
}
