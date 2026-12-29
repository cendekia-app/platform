package application

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// MaxUsageWeeks fits 100 units for 26 weeks. The contract's maxItems repeats it.
const MaxUsageWeeks = 2600

type PilotMetrics struct {
	FoundationID value.ID         `json:"foundationId" format:"uuid" maxLength:"36"`
	From         string           `json:"from" format:"date" maxLength:"10"`
	To           string           `json:"to" format:"date" maxLength:"10"`
	Weeks        []UnitWeek       `json:"weeks" maxItems:"2600"`
	Months       []MonthIncidents `json:"months" maxItems:"7"`
}

type UnitWeek struct {
	UnitID                 value.ID     `json:"unitId" format:"uuid" maxLength:"36"`
	WeekStart              string       `json:"weekStart" format:"date" maxLength:"10"`
	State                  string       `json:"state" enum:"on_target,below_target,no_school"`
	OpenDays               int32        `json:"openDays" format:"int32" minimum:"0" maximum:"7"`
	TreasurersTotal        int32        `json:"treasurersTotal" format:"int32" minimum:"0" maximum:"2147483647"`
	TreasurersActive       int32        `json:"treasurersActive" format:"int32" minimum:"0" maximum:"2147483647"`
	HomeroomTotal          int32        `json:"homeroomTotal" format:"int32" minimum:"0" maximum:"2147483647"`
	HomeroomActive         int32        `json:"homeroomActive" format:"int32" minimum:"0" maximum:"2147483647"`
	ActiveShare            int32        `json:"activeShare" format:"int32" minimum:"0" maximum:"10000" doc:"Basis points, excluded for no_school."`
	DepositsCount          int32        `json:"depositsCount" format:"int32" minimum:"0" maximum:"2147483647"`
	DepositsTotal          value.Rupiah `json:"depositsTotal" format:"int64" minimum:"0" maximum:"9007199254740991" doc:"Rupiah."`
	DailyCloses            int32        `json:"dailyCloses" format:"int32" minimum:"0" maximum:"7"`
	UnexplainedDifferences int32        `json:"unexplainedDifferences" format:"int32" minimum:"0" maximum:"2147483647"`
	CleanWeek              bool         `json:"cleanWeek"`
}

type MonthIncidents struct {
	Month                        string `json:"month" maxLength:"7" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	CriticalOpened               int32  `json:"criticalOpened" format:"int32" minimum:"0" maximum:"2147483647"`
	CriticalOverThreeWorkingDays int32  `json:"criticalOverThreeWorkingDays" format:"int32" minimum:"0" maximum:"2147483647"`
	MaxCriticalAgeWorkingDays    int32  `json:"maxCriticalAgeWorkingDays" format:"int32" minimum:"0" maximum:"2147483647"`
}
