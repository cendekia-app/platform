// Package http binds student affairs to unit-scoped requests.
package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
)

// Handler serves student affairs. It has no service until the module has a database.
type Handler struct{ service *application.Service }

// NewHandler returns the module's handler.
func NewHandler(s *application.Service) Handler { return Handler{service: s} }

type IncidentPath struct {
	ID value.ID `path:"incidentId" format:"uuid" maxLength:"36" doc:"Report ID."`
}
type AchievementPath struct {
	ID value.ID `path:"achievementId" format:"uuid" maxLength:"36" doc:"Achievement ID."`
}
type ClubPath struct {
	ID value.ID `path:"clubId" format:"uuid" maxLength:"36" doc:"Club ID."`
}
type MeetingPath struct {
	ClubPath
	Day value.Date `path:"day" format:"date" maxLength:"10" doc:"Day of the meeting."`
}
type NotePath struct {
	ID value.ID `path:"noteId" format:"uuid" maxLength:"36" doc:"Counselling note ID."`
}

// Page is where a list goes on. Huma reads the fields of an embedded struct only when it is exported.
type Page struct {
	Limit  int      `query:"limit" minimum:"1" maximum:"100" default:"30" doc:"Maximum records per page."`
	Cursor value.ID `query:"cursor" format:"uuid" maxLength:"36" doc:"Token from the previous page."`
}

type (
	pupilsInput struct {
		Class value.ID `query:"classId" format:"uuid" maxLength:"36" doc:"Also list the pupils of this class."`
	}
	recordInput struct {
		ID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Pupil ID."`
	}
	savePolicyInput struct {
		app.ReadVersion
		Body ConductPolicyForm
	}
	listIncidentsInput struct {
		State string `query:"state" enum:"open,concluded" doc:"Only those that wait for a conclusion, or only those that have one."`
		Page
	}
	addIncidentInput struct {
		app.OnceKey
		Body ConductReportForm
	}
	saveIncidentInput struct {
		IncidentPath
		app.ReadVersion
		Body ConductReportForm
	}
	concludeInput struct {
		IncidentPath
		app.ReadVersion
		Body ConductConclusion
	}
	listAchievementsInput struct{ Page }
	addAchievementInput   struct {
		app.OnceKey
		Body AchievementForm
	}
	saveAchievementInput struct {
		AchievementPath
		app.ReadVersion
		Body AchievementForm
	}
	discardAchievementInput struct {
		AchievementPath
		app.ReadVersion
	}
	addClubInput struct {
		app.OnceKey
		Body ClubForm
	}
	saveClubInput struct {
		ClubPath
		app.ReadVersion
		Body ClubUpdate
	}
	saveMembersInput struct {
		ClubPath
		app.ReadVersion
		Body ClubMembersForm
	}
	saveMeetingInput struct {
		MeetingPath
		New  string `header:"If-None-Match" enum:"*" maxLength:"1" doc:"Send * for a new meeting, so it never replaces one that somebody else recorded for the day."`
		Body ClubMeetingForm
	}
	addNoteInput struct {
		app.OnceKey
		Body CounsellingForm
	}
	saveNoteInput struct {
		NotePath
		app.ReadVersion
		Body CounsellingText
	}
)

type noContent struct{}

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "affairs", Title: "Cendekia Student Affairs API", Description: "Conduct, achievements, clubs, and counselling notes that only counsellors read.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "affairs", Description: "Student affairs."}}, Contracts: h.contracts}
}

const (
	reads         = "Problems: affairs-off, affairs-unavailable"
	writes        = reads + ", affairs-no-staff-record"
	changes       = writes + ", version-conflict"
	notes         = reads + ", affairs-counsellors-only"
	oneReportPath = "/conduct/incidents/{incidentId}"
	medal         = "/achievements/{achievementId}"
	oneClub       = "/clubs/{clubId}"
	meeting       = oneClub + "/meetings/{day}"
	oneNote       = "/counselling/notes/{noteId}"
)

func form(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	app.Handle[pupilsInput, app.PrivateBody[AffairsPupils]](c, "unit", "affairs.pupil.read", huma.Operation{
		OperationID: "listAffairsPupils", Method: "GET", Path: "/pupils", Summary: "Find a pupil by class", Description: "Every class of this school year, so that a teacher on duty can report any pupil. " + reads + ".",
	}, h.pupils)
	h.aidContracts(c)
	h.conductContracts(c)
	h.achievementContracts(c)
	h.clubContracts(c)
	h.counsellingContracts(c)
}

func (h Handler) conductContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[ConductPolicy]](c, "unit", "affairs.policy.read", huma.Operation{
		OperationID: "getConductPolicy", Method: "GET", Path: "/conduct/policy", Summary: "Read the school rules", Description: "Without rules it answers empty lists at version 1. " + reads + ".",
	}, h.getPolicy)
	app.Handle[savePolicyInput, app.PrivateBody[ConductPolicy]](c, "unit", "affairs.policy.update", huma.Operation{
		OperationID: "saveConductPolicy", Method: "PUT", Path: "/conduct/policy", Summary: "Save the school rules", RequestBody: form("All rules and steps."),
		Description: "Earlier reports keep the rule and points they were written with. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.savePolicy)
	app.Handle[listIncidentsInput, app.PrivateBody[ConductReportPage]](c, "unit", "affairs.incident.read", huma.Operation{
		OperationID: "listConductReports", Method: "GET", Path: "/conduct/incidents", Summary: "List conduct reports", Description: "The caller's own and those of the class they lead, newest first. A principal reads all, a counsellor all but the unfounded ones. The read is audited. " + reads + ".",
	}, h.listIncidents)
	app.Handle[addIncidentInput, app.CreatedBody[ConductReport]](c, "unit", "affairs.incident.create", huma.Operation{
		OperationID: "createConductReport", Method: "POST", Path: "/conduct/incidents", Summary: "Report a breach of the school rules", DefaultStatus: 201, RequestBody: form("The pupil, the rule and what happened."),
		Description: "It counts for nothing until somebody concludes it. " + writes + ", affairs-rule-invalid, idempotency-key-reused.", Errors: []int{409},
	}, h.addIncident)
	app.Handle[saveIncidentInput, app.PrivateBody[ConductReport]](c, "unit", "affairs.incident.create", huma.Operation{
		OperationID: "updateConductReport", Method: "PUT", Path: oneReportPath, Summary: "Correct a report", RequestBody: form("The whole report."),
		Description: "Only the caller's own, until it is concluded. " + changes + ", affairs-concluded, affairs-rule-invalid.", Errors: []int{409, 412, 428},
	}, h.saveIncident)
	app.Handle[concludeInput, app.PrivateBody[ConductReport]](c, "unit", "affairs.incident.conclude", huma.Operation{
		OperationID: "concludeConductReport", Method: "POST", Path: oneReportPath + "/conclusion", Summary: "Conclude a report", DefaultStatus: 200, RequestBody: form("The outcome and what was agreed."),
		Description: "The homeroom teacher of the class or a principal. Only a principal refers a report or changes a conclusion. " + changes + ", affairs-concluded.", Errors: []int{409, 412, 428},
	}, h.conclude)
	app.Handle[recordInput, app.PrivateBody[PupilRecord]](c, "unit", "affairs.incident.read", huma.Operation{
		OperationID: "getPupilRecord", Method: "GET", Path: "/pupils/{studentId}/record", Summary: "Read a pupil's conduct and achievements", Description: "For a principal, a counsellor and the homeroom teacher. The read is audited. " + reads + ".",
	}, h.record)
}

func (h Handler) achievementContracts(c app.Contracts) {
	app.Handle[listAchievementsInput, app.PrivateBody[AchievementPage]](c, "unit", "affairs.achievement.read", huma.Operation{
		OperationID: "listAchievements", Method: "GET", Path: "/achievements", Summary: "List achievements", Description: "Latest entry first. " + reads + ".",
	}, h.listAchievements)
	app.Handle[addAchievementInput, app.CreatedBody[Achievement]](c, "unit", "affairs.achievement.update", huma.Operation{
		OperationID: "createAchievement", Method: "POST", Path: "/achievements", Summary: "Record an achievement", DefaultStatus: 201, RequestBody: form("The achievement and its pupils."),
		Description: "One or more pupils, each with their class on that day. " + writes + ", idempotency-key-reused.", Errors: []int{409},
	}, h.addAchievement)
	app.Handle[saveAchievementInput, app.PrivateBody[Achievement]](c, "unit", "affairs.achievement.update", huma.Operation{
		OperationID: "updateAchievement", Method: "PUT", Path: medal, Summary: "Correct an achievement", RequestBody: form("The whole achievement."),
		Description: "The caller's own; the office and a principal change any. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveAchievement)
	app.Handle[discardAchievementInput, noContent](c, "unit", "affairs.achievement.update", huma.Operation{
		OperationID: "discardAchievement", Method: "POST", Path: medal + "/discard", Summary: "Remove an achievement", DefaultStatus: 204,
		Description: "The caller's own; the office and a principal remove any. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.discardAchievement)
}

func (h Handler) clubContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[ClubList]](c, "unit", "affairs.club.read", huma.Operation{
		OperationID: "listClubs", Method: "GET", Path: "/clubs", Summary: "List clubs", Description: "Those the caller coaches; the office and a principal read all. " + reads + ".",
	}, h.listClubs)
	app.Handle[addClubInput, app.CreatedBody[Club]](c, "unit", "affairs.club.create", huma.Operation{
		OperationID: "createClub", Method: "POST", Path: "/clubs", Summary: "Set up a club", DefaultStatus: 201, RequestBody: form("Name, coach and weekly hours."),
		Description: writes + ", idempotency-key-reused.", Errors: []int{409},
	}, h.addClub)
	app.Handle[ClubPath, app.PrivateBody[Club]](c, "unit", "affairs.club.read", huma.Operation{
		OperationID: "getClub", Method: "GET", Path: oneClub, Summary: "Read a club", Description: "Its members with their attendance this semester, and its meetings. " + reads + ".",
	}, h.getClub)
	app.Handle[saveClubInput, app.PrivateBody[Club]](c, "unit", "affairs.club.create", huma.Operation{
		OperationID: "updateClub", Method: "PUT", Path: oneClub, Summary: "Change or archive a club", RequestBody: form("The whole club."),
		Description: "Members and meetings stay. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveClub)
	app.Handle[saveMembersInput, app.PrivateBody[Club]](c, "unit", "affairs.club.update", huma.Operation{
		OperationID: "saveClubMembers", Method: "PUT", Path: oneClub + "/members", Summary: "Save the members", RequestBody: form("All members."),
		Description: "Active pupils only. Earlier attendance stays. " + changes + ".", Errors: []int{409, 412, 428},
	}, h.saveMembers)
	app.Handle[MeetingPath, app.PrivateBody[ClubMeeting]](c, "unit", "affairs.club.read", huma.Operation{
		OperationID: "getClubMeeting", Method: "GET", Path: meeting, Summary: "Read a meeting", Description: reads + ".",
	}, h.getMeeting)
	app.Handle[saveMeetingInput, app.PrivateBody[ClubMeeting]](c, "unit", "affairs.club.update", huma.Operation{
		OperationID: "saveClubMeeting", Method: "PUT", Path: meeting, Summary: "Record a meeting", RequestBody: form("What was done and who came."),
		Description: "Saving a day again replaces it, so a retry changes nothing. Without marks the meeting is removed. " + writes + ", affairs-meeting-taken.", Errors: []int{409, 412},
	}, h.saveMeeting)
}

func (h Handler) counsellingContracts(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[CounselledPupils]](c, "unit", "affairs.counselling.read", huma.Operation{
		OperationID: "listCounselled", Method: "GET", Path: "/counselling", Summary: "List counselled pupils", Description: "Only for staff with the position counselor. The read is audited. " + notes + ".",
	}, h.listCounselled)
	app.Handle[addNoteInput, app.CreatedBody[CounsellingFile]](c, "unit", "affairs.counselling.update", huma.Operation{
		OperationID: "createCounsellingNote", Method: "POST", Path: "/counselling/notes", Summary: "Write a counselling note", DefaultStatus: 201, RequestBody: form("The pupil and the note."),
		Description: "Answers with everything counsellors wrote about the pupil. " + notes + ", idempotency-key-reused.",
	}, h.addNote)
	app.Handle[NotePath, app.PrivateBody[CounsellingFile]](c, "unit", "affairs.counselling.read", huma.Operation{
		OperationID: "getCounselling", Method: "GET", Path: oneNote, Summary: "Open the notes about the pupil of a note", Description: "The address names a note and never the pupil. The read is audited. " + notes + ".",
	}, h.getCounselling)
	app.Handle[saveNoteInput, app.PrivateBody[CounsellingFile]](c, "unit", "affairs.counselling.update", huma.Operation{
		OperationID: "updateCounsellingNote", Method: "PUT", Path: oneNote, Summary: "Change a counselling note", RequestBody: form("The whole note."),
		Description: "Only the caller's own. " + notes + ", version-conflict.", Errors: []int{412, 428},
	}, h.saveNote)
}
