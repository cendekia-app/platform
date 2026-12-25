package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PartnerForm struct {
	Name           string      `json:"name" minLength:"1" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Kind           string      `json:"kind" enum:"business,industry,state_company,government,school,other" doc:"School is a unit of the school itself, such as a teaching factory. It needs no agreement."`
	Address        string      `json:"address" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Contact        string      `json:"contact" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$" doc:"Who to call, and how. Pupils and guardians of the partner read it."`
	Agreement      string      `json:"agreement" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Number of the agreement. Empty without one."`
	AgreementUntil *value.Date `json:"agreementUntil,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"Its last day."`
	Archived       bool        `json:"archived" doc:"Takes no new pupils."`
}

type VocationalPartner struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	PartnerForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type VacancyText struct {
	Title       string     `json:"title" minLength:"1" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Description string     `json:"description" minLength:"1" maxLength:"2000" pattern:"^[^\\x00]*$"`
	How         string     `json:"how" minLength:"1" maxLength:"500" pattern:"^[^\\x00]*$" doc:"How a pupil applies to the partner."`
	Until       value.Date `json:"until" format:"date" maxLength:"10" doc:"The last day to apply."`
}

type VacancyForm struct {
	PartnerID value.ID `json:"partnerId" format:"uuid" maxLength:"36"`
	VacancyText
}

type VacancyChange struct {
	VacancyText
	Closed bool `json:"closed" doc:"Hides it from pupils at once."`
}

type VocationalVacancy struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	VacancyForm
	Closed  bool  `json:"closed"`
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type VocationalPartners struct {
	Items     []VocationalPartner `json:"items" maxItems:"10000" nullable:"false" doc:"Archived ones last."`
	Vacancies []VocationalVacancy `json:"vacancies" maxItems:"500" nullable:"false" doc:"Closed ones last."`
	Today     value.Date          `json:"today" format:"date" maxLength:"10"`
}

type PlacementTerms struct {
	SupervisorID value.ID   `json:"supervisorId" format:"uuid" maxLength:"36" doc:"The teacher who follows the pupil."`
	Mentor       string     `json:"mentor" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Who guides the pupil at the partner."`
	Ends         value.Date `json:"ends" format:"date" maxLength:"10"`
	Mode         string     `json:"mode" enum:"onsite,online,both"`
	Consent      bool       `json:"consent" doc:"The partner agreed in writing to online work. Needed unless the mode is onsite."`
}

type PlacementForm struct {
	PartnerID  value.ID   `json:"partnerId" format:"uuid" maxLength:"36"`
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"40" nullable:"false"`
	Starts     value.Date `json:"starts" format:"date" maxLength:"10"`
	PlacementTerms
}

type PlacementChange struct{ PlacementTerms }

type PlacementNeeds struct {
	Visit      bool `json:"visit" doc:"Nobody from the school followed the pupil yet."`
	Reading    bool `json:"reading" doc:"Journal entries wait for the supervisor."`
	Assessment bool `json:"assessment" doc:"It ended without the mentor's assessment."`
}

type VocationalPlacement struct {
	ID        value.ID   `json:"id" format:"uuid" maxLength:"36"`
	StudentID value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	Name      string     `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	PartnerID value.ID   `json:"partnerId" format:"uuid" maxLength:"36"`
	Partner   string     `json:"partner" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Starts    value.Date `json:"starts" format:"date" maxLength:"10"`
	PlacementTerms
	Supervisor   string         `json:"supervisor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Entries      int32          `json:"entries" minimum:"0" maximum:"100000" doc:"Days in the journal."`
	Unread       int32          `json:"unread" minimum:"0" maximum:"100000"`
	Visits       int32          `json:"visits" minimum:"0" maximum:"100000"`
	Assessed     bool           `json:"assessed"`
	Needs        PlacementNeeds `json:"needs"`
	CancelReason *string        `json:"cancelReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false" doc:"Present when it was cancelled."`
	Version      int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

type VocationalPlacements struct {
	Items []VocationalPlacement `json:"items" maxItems:"100000" nullable:"false" doc:"Newest first. Placements that ended more than two years ago are left out."`
	Today value.Date            `json:"today" format:"date" maxLength:"10"`
}

type InternshipEntryText struct {
	Status string `json:"status" enum:"present,sick,excused"`
	Text   string `json:"text" minLength:"1" maxLength:"1000" pattern:"^[^\\x00]*$" doc:"What the pupil did, or why they were away."`
}

type InternshipEntryForm struct{ InternshipEntryText }

type InternshipEntry struct {
	Day value.Date `json:"day" format:"date" maxLength:"10"`
	InternshipEntryText
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
	Read    bool  `json:"read" doc:"The supervisor read it, so it no longer changes."`
}

type InternshipEntryMark struct {
	Day     value.Date `json:"day" format:"date" maxLength:"10"`
	Version int32      `json:"version" minimum:"1" maximum:"2147483647" doc:"The version the supervisor saw."`
}

type InternshipReadings struct {
	Items []InternshipEntryMark `json:"items" minItems:"1" maxItems:"500" nullable:"false"`
}

type VisitForm struct {
	Way  string `json:"way" enum:"visit,call,online"`
	Note string `json:"note" minLength:"1" maxLength:"1000" pattern:"^[^\\x00]*$" doc:"The pupil and the guardian read it."`
}

type PlacementVisit struct {
	Day value.Date `json:"day" format:"date" maxLength:"10"`
	VisitForm
}

type InternshipGoal struct {
	Text        string `json:"text" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What the pupil had to learn at the partner."`
	Score       int32  `json:"score" minimum:"0" maximum:"100"`
	Description string `json:"description" maxLength:"500" pattern:"^[^\\x00]*$" doc:"What the pupil masters, and what needs work."`
}

type InternshipAssessmentForm struct {
	Goals       []InternshipGoal `json:"goals" minItems:"1" maxItems:"8" nullable:"false"`
	Absent      int32            `json:"absent" minimum:"0" maximum:"400" doc:"Days away without a word. The journal holds the days sick or excused."`
	Mentor      string           `json:"mentor" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Who assessed the pupil at the partner."`
	On          value.Date       `json:"on" format:"date" maxLength:"10"`
	Note        string           `json:"note" maxLength:"1000" pattern:"^[^\\x00]*$"`
	Certificate string           `json:"certificate" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Number of the partner's certificate. Empty without one."`
}

type InternshipAssessment struct {
	InternshipAssessmentForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type VocationalPlacementPage struct {
	VocationalPlacement
	Address    string                `json:"address" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Contact    string                `json:"contact" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Mine       bool                  `json:"mine" doc:"The caller supervises it, or is the office or the principal."`
	Journal    []InternshipEntry     `json:"journal" maxItems:"1000" nullable:"false" doc:"Newest first."`
	Followed   []PlacementVisit      `json:"followed" maxItems:"1000" nullable:"false" doc:"Visits and calls, newest first."`
	Assessment *InternshipAssessment `json:"assessment,omitempty" nullable:"false"`
	Goals      []string              `json:"goals" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" maxItems:"8" nullable:"false" doc:"What the mentor assesses: the goals last used at this partner, or those of the ministry's mark sheet."`
	NISN       string                `json:"nisn" maxLength:"10" pattern:"^[0-9]*$" doc:"Empty when the school does not know it."`
	Class      string                `json:"class" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"On the last day. Empty outside a class."`
	Today      value.Date            `json:"today" format:"date" maxLength:"10"`
}

type VocationalReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00]*$"`
}

type TestPlan struct {
	Scheme   string     `json:"scheme" minLength:"1" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$" doc:"What the pupils are tested on."`
	Pattern  string     `json:"pattern" enum:"lsp,industry" doc:"A certification body, or the world of work."`
	Body     string     `json:"body" minLength:"1" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$" doc:"The body or company that tests."`
	Examiner string     `json:"examiner" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Place    string     `json:"place" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	On       value.Date `json:"on" format:"date" maxLength:"10"`
}

type CompetencyTestForm struct {
	TestPlan
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"100" nullable:"false"`
}

type CompetencyTestRef struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
}

type CompetencyTest struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	TestPlan
	Students     int32   `json:"students" minimum:"0" maximum:"100"`
	Competent    int32   `json:"competent" minimum:"0" maximum:"100"`
	Judged       bool    `json:"judged" doc:"The results are in."`
	CancelReason *string `json:"cancelReason,omitempty" maxLength:"300" pattern:"^[^\\x00]*$" nullable:"false" doc:"Present when it was cancelled."`
	Version      int32   `json:"version" minimum:"1" maximum:"2147483647"`
}

type CompetencyTests struct {
	Items []CompetencyTest `json:"items" maxItems:"1000" nullable:"false" doc:"Newest first."`
	Today value.Date       `json:"today" format:"date" maxLength:"10"`
}

type CompetencyMark struct {
	Outcome     string `json:"outcome" enum:"competent,not_yet,absent"`
	Score       *int32 `json:"score,omitempty" minimum:"0" maximum:"100" nullable:"false" doc:"80 and above is competent."`
	Certificate string `json:"certificate" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Its number. Only for a competent pupil."`
}

type CompetencyResultForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	CompetencyMark
}

type CompetencyResults struct {
	Items []CompetencyResultForm `json:"items" minItems:"1" maxItems:"100" nullable:"false" doc:"Everybody in the test."`
}

type CompetencySitter struct {
	StudentID value.ID        `json:"studentId" format:"uuid" maxLength:"36"`
	Name      string          `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Result    *CompetencyMark `json:"result,omitempty" nullable:"false" doc:"Absent until the office records it."`
}

type CompetencyTestPage struct {
	CompetencyTest
	Sitters []CompetencySitter `json:"sitters" maxItems:"100" nullable:"false" doc:"By name."`
	Today   value.Date         `json:"today" format:"date" maxLength:"10"`
}

type ChildInternship struct {
	ID         value.ID              `json:"id" format:"uuid" maxLength:"36"`
	Partner    string                `json:"partner" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Address    string                `json:"address" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Contact    string                `json:"contact" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Mentor     string                `json:"mentor" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Supervisor string                `json:"supervisor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Starts     value.Date            `json:"starts" format:"date" maxLength:"10"`
	Ends       value.Date            `json:"ends" format:"date" maxLength:"10"`
	Mode       string                `json:"mode" enum:"onsite,online,both"`
	Journal    []InternshipEntry     `json:"journal" maxItems:"1000" nullable:"false" doc:"Newest first."`
	Writable   []value.Date          `json:"writable" format:"date" maxLength:"10" maxItems:"8" nullable:"false" doc:"Days the pupil can still write or change, newest first. Empty for a guardian."`
	Followed   []PlacementVisit      `json:"followed" maxItems:"1000" nullable:"false"`
	Assessment *InternshipAssessment `json:"assessment,omitempty" nullable:"false"`
}

type ChildCompetencyTest struct {
	ID      value.ID        `json:"id" format:"uuid" maxLength:"36"`
	Scheme  string          `json:"scheme" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Pattern string          `json:"pattern" enum:"lsp,industry"`
	Body    string          `json:"body" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Place   string          `json:"place" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	On      value.Date      `json:"on" format:"date" maxLength:"10"`
	Result  *CompetencyMark `json:"result,omitempty" nullable:"false"`
}

type ChildVacancy struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	VacancyText
	Partner string `json:"partner" maxLength:"160" pattern:"^[^\\x00-\\x1f]*$"`
	Address string `json:"address" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
}

type ChildVocational struct {
	Internships []ChildInternship     `json:"internships" maxItems:"100" nullable:"false" doc:"Newest first."`
	Tests       []ChildCompetencyTest `json:"tests" maxItems:"1000" nullable:"false" doc:"Newest first."`
	Vacancies   []ChildVacancy        `json:"vacancies" maxItems:"500" nullable:"false" doc:"Those still open."`
	Today       value.Date            `json:"today" format:"date" maxLength:"10"`
}
