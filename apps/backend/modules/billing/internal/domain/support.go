package domain

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// TicketContact is what every support ticket tells about the contact.
type TicketContact struct {
	FoundationID value.ID  `json:"foundationId" format:"uuid" maxLength:"36"`
	UnitID       *value.ID `json:"unitId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Category     string    `json:"category" enum:"sign_in,data_import,savings_flow,report,bug,question,privacy,other"`
	ReporterRole string    `json:"reporterRole" enum:"operator,treasurer,teller,homeroom_teacher,teacher,principal,foundation_board,guardian,other"`
	Summary      string    `json:"summary" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" doc:"Describe the contact without personal data."`
	IncidentID   *value.ID `json:"incidentId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	ReceivedAt   time.Time `json:"receivedAt" doc:"Time of contact within the last seven days." maxLength:"35"`
}

type CreateSupportTicketRequest struct {
	TicketContact
	Channel string `json:"channel" enum:"whatsapp,email,phone,in_person"`
}

type SupportTicket struct {
	TicketContact
	Channel                     string     `json:"channel" enum:"whatsapp,email,phone,in_person,app" doc:"app is a question somebody sent from the app."`
	Page                        string     `json:"page,omitempty" maxLength:"100" pattern:"^/[a-z/-]*$" doc:"The page a question from the app is about."`
	ID                          value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Status                      string     `json:"status" enum:"open,responded,resolved"`
	RespondedAt                 *time.Time `json:"respondedAt,omitempty" maxLength:"35" nullable:"false"`
	ResolvedAt                  *time.Time `json:"resolvedAt,omitempty" maxLength:"35" nullable:"false"`
	FirstResponseWorkingMinutes *int32     `json:"firstResponseWorkingMinutes,omitempty" minimum:"0" maximum:"2147483647" nullable:"false"`
	CreatedBy                   value.ID   `json:"createdBy" format:"uuid" maxLength:"36"`
	Version                     int32      `json:"version" minimum:"1" maximum:"2147483647"`
}
type SupportTicketPage struct {
	Items      []SupportTicket `json:"items" maxItems:"200"`
	NextCursor string          `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$"`
}
type UpdateSupportTicketRequest struct {
	UnitID     *value.ID `json:"unitId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
	Category   *string   `json:"category,omitempty" enum:"sign_in,data_import,savings_flow,report,bug,question,privacy,other" nullable:"false"`
	Summary    *string   `json:"summary,omitempty" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" nullable:"false"`
	IncidentID *value.ID `json:"incidentId,omitempty" format:"uuid" maxLength:"36" nullable:"false"`
}
type RespondSupportTicketRequest struct {
	RespondedAt time.Time `json:"respondedAt" maxLength:"35"`
}
type ResolveSupportTicketRequest struct {
	Resolution string `json:"resolution" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" doc:"Describe the resolution without personal data."`
}
