package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type CreateSupportTicketRequest struct {
	FoundationID value.ID  `json:"foundationId" format:"uuid" maxLength:"36"`
	UnitID       *value.ID `json:"unitId,omitempty" format:"uuid" maxLength:"36"`
	Channel      string    `json:"channel" enum:"whatsapp,email,phone,in_person"`
	Category     string    `json:"category" enum:"sign_in,data_import,savings_flow,report,bug,question,privacy,other"`
	ReporterRole string    `json:"reporterRole" enum:"operator,treasurer,teller,homeroom_teacher,principal,foundation_board,guardian,other"`
	Summary      string    `json:"summary" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" doc:"Describe the contact without personal data."`
	IncidentID   *value.ID `json:"incidentId,omitempty" format:"uuid" maxLength:"36"`
	ReceivedAt   time.Time `json:"receivedAt" doc:"Time of contact within the last seven days."`
}

type SupportTicket struct {
	CreateSupportTicketRequest
	ID                          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Status                      string     `json:"status" enum:"open,responded,resolved"`
	RespondedAt                 *time.Time `json:"respondedAt,omitempty"`
	ResolvedAt                  *time.Time `json:"resolvedAt,omitempty"`
	FirstResponseWorkingMinutes *int32     `json:"firstResponseWorkingMinutes,omitempty" minimum:"0"`
	CreatedBy                   value.ID   `json:"createdBy" format:"uuid" maxLength:"36"`
	Version                     int32      `json:"version" minimum:"1"`
}
type SupportTicketPage struct {
	Items      []SupportTicket `json:"items" maxItems:"200"`
	NextCursor string          `json:"nextCursor,omitempty" maxLength:"200"`
}
type UpdateSupportTicketRequest struct {
	UnitID     *value.ID `json:"unitId,omitempty" format:"uuid" maxLength:"36"`
	Category   *string   `json:"category,omitempty" enum:"sign_in,data_import,savings_flow,report,bug,question,privacy,other"`
	Summary    *string   `json:"summary,omitempty" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$"`
	IncidentID *value.ID `json:"incidentId,omitempty" format:"uuid" maxLength:"36"`
}
type RespondSupportTicketRequest struct {
	RespondedAt time.Time `json:"respondedAt"`
}
type ResolveSupportTicketRequest struct {
	Resolution string `json:"resolution" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" doc:"Describe the resolution without personal data."`
}
