package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CreateClientReportRequest struct {
	FoundationID        value.ID `json:"foundationId" format:"uuid" maxLength:"36"`
	Month               string   `json:"month" maxLength:"7" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	Availability        int32    `json:"availability" format:"int32" minimum:"0" maximum:"10000"`
	BackupDaysSucceeded int32    `json:"backupDaysSucceeded" format:"int32" minimum:"0" maximum:"31"`
	RestoreDrillOutcome string   `json:"restoreDrillOutcome" enum:"passed,failed,not_run"`
	Notes               string   `json:"notes,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$"`
}

type RecordClientReportSentRequest struct {
	SentAt      time.Time `json:"sentAt" format:"date-time" maxLength:"40" doc:"From creation through the current time."`
	SentChannel string    `json:"sentChannel" enum:"email,whatsapp,in_person"`
}

type ReportHeader struct {
	CreateClientReportRequest
	ID          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	CreatedBy   value.ID   `json:"createdBy" format:"uuid" maxLength:"36"`
	CreatedAt   time.Time  `json:"createdAt" format:"date-time" maxLength:"40"`
	SentAt      *time.Time `json:"sentAt,omitempty" format:"date-time" maxLength:"40"`
	SentChannel string     `json:"sentChannel,omitempty" enum:"email,whatsapp,in_person"`
	Version     int32      `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}
