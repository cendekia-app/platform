package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

type AffairsClass struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Open bool     `json:"open" doc:"The caller may open the records of its pupils."`
}

type AffairsPupil struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the pupil's record is gone."`
	NIS  string   `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the school gave none."`
}

type AffairsPupils struct {
	Classes []AffairsClass `json:"classes" maxItems:"500" doc:"The classes of this school year."`
	Pupils  []AffairsPupil `json:"pupils" maxItems:"500" doc:"Active pupils of the class asked for, by name."`
}

type ConductRule struct {
	ID     value.ID `json:"id" format:"uuid" maxLength:"36"`
	Title  string   `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Points int32    `json:"points" minimum:"0" maximum:"100"`
}

type ConductRuleForm struct {
	ID     *value.ID `json:"id,omitempty" format:"uuid" maxLength:"36" doc:"Absent for a new rule."`
	Title  string    `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Points int32     `json:"points" minimum:"0" maximum:"100"`
}

type ConductStep struct {
	Points int32  `json:"points" minimum:"1" maximum:"10000" doc:"From this many points on."`
	Action string `json:"action" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What the school does."`
}

type ConductPolicyForm struct {
	Rules []ConductRuleForm `json:"rules" maxItems:"200"`
	Steps []ConductStep     `json:"steps" maxItems:"20"`
}

type ConductPolicy struct {
	Rules   []ConductRule `json:"rules" maxItems:"200"`
	Steps   []ConductStep `json:"steps" maxItems:"20" doc:"By points."`
	Version int32         `json:"version" minimum:"1" maximum:"2147483647"`
}

type ConductReportForm struct {
	StudentID  value.ID   `json:"studentId" format:"uuid" maxLength:"36"`
	RuleID     value.ID   `json:"ruleId" format:"uuid" maxLength:"36"`
	HappenedOn value.Date `json:"happenedOn" format:"date" maxLength:"10"`
	Note       string     `json:"note" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What happened."`
}

type ConductConclusion struct {
	Outcome  string `json:"outcome" enum:"confirmed,unfounded,referred" doc:"Only a principal refers a breach of the law to the local working group."`
	Guidance string `json:"guidance" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What was agreed with the pupil. Required when confirmed."`
}

type ConductReport struct {
	ID              value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Pupil           AffairsPupil `json:"pupil"`
	ClassID         value.ID     `json:"classId" format:"uuid" maxLength:"36"`
	ClassName       string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"The class on that day."`
	HappenedOn      value.Date   `json:"happenedOn" format:"date" maxLength:"10"`
	Rule            ConductRule  `json:"rule" doc:"As it was when reported."`
	Note            string       `json:"note" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	RecordedAt      time.Time    `json:"recordedAt" format:"date-time" maxLength:"35"`
	RecordedByName  *string      `json:"recordedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Outcome         *string      `json:"outcome,omitempty" enum:"confirmed,unfounded,referred" doc:"Absent until somebody concludes the report. Until then it counts for nothing."`
	Guidance        string       `json:"guidance" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	ConcludedAt     *time.Time   `json:"concludedAt,omitempty" format:"date-time" maxLength:"35"`
	ConcludedByName *string      `json:"concludedByName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	CanEdit         bool         `json:"canEdit" doc:"The caller wrote it and nobody has concluded it."`
	CanConclude     bool         `json:"canConclude"`
	CanRefer        bool         `json:"canRefer"`
	Version         int32        `json:"version" minimum:"1" maximum:"2147483647"`
}

type ConductReportPage struct {
	Items      []ConductReport `json:"items" maxItems:"100"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type PupilRecord struct {
	Pupil        AffairsPupil    `json:"pupil"`
	ClassName    string          `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty without a class today."`
	Points       int32           `json:"points" minimum:"0" maximum:"100000" doc:"Confirmed breaches of this school year."`
	Step         *ConductStep    `json:"step,omitempty" doc:"The step these points reach."`
	Reports      []ConductReport `json:"reports" maxItems:"200" doc:"Newest first, without unfounded ones."`
	Achievements []Achievement   `json:"achievements" maxItems:"200" doc:"Newest first."`
}

type AchievementForm struct {
	Title      string     `json:"title" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Organiser  string     `json:"organiser" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Level      string     `json:"level" enum:"school,subdistrict,district,province,national,international"`
	Field      string     `json:"field" enum:"academic,sport,art,religion,other"`
	AchievedOn value.Date `json:"achievedOn" format:"date" maxLength:"10"`
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"100" uniqueItems:"true"`
}

type Achiever struct {
	Pupil     AffairsPupil `json:"pupil"`
	ClassName string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"The class on that day; empty without one."`
}

type Achievement struct {
	ID         value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Title      string     `json:"title" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Organiser  string     `json:"organiser" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Level      string     `json:"level" enum:"school,subdistrict,district,province,national,international"`
	Field      string     `json:"field" enum:"academic,sport,art,religion,other"`
	AchievedOn value.Date `json:"achievedOn" format:"date" maxLength:"10"`
	Pupils     []Achiever `json:"pupils" maxItems:"100" doc:"In a pupil's record only that pupil."`
	CanEdit    bool       `json:"canEdit"`
	Version    int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

type AchievementPage struct {
	Items      []Achievement `json:"items" maxItems:"100"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type ClubForm struct {
	Name     string   `json:"name" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	CoachID  value.ID `json:"coachId" format:"uuid" maxLength:"36"`
	Weekday  int32    `json:"weekday" minimum:"1" maximum:"7" doc:"1 is Monday."`
	StartsAt string   `json:"startsAt" minLength:"5" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	EndsAt   string   `json:"endsAt" minLength:"5" maxLength:"5" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$"`
	Place    string   `json:"place" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
}

type ClubUpdate struct {
	ClubForm
	Archived bool `json:"archived"`
}

type ClubLine struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	ClubUpdate
	CoachName *string `json:"coachName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Members   int32   `json:"members" minimum:"0" maximum:"100000"`
}

type ClubList struct {
	Items     []ClubLine `json:"items" maxItems:"200" doc:"By name, archived ones last."`
	CanManage bool       `json:"canManage" doc:"The caller may set up clubs."`
}

type ClubMember struct {
	Pupil     AffairsPupil `json:"pupil"`
	ClassName string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Present   int32        `json:"present" minimum:"0" maximum:"1000" doc:"Meetings this semester."`
	Excused   int32        `json:"excused" minimum:"0" maximum:"1000"`
	Absent    int32        `json:"absent" minimum:"0" maximum:"1000"`
}

type ClubMeetingLine struct {
	Day      value.Date `json:"day" format:"date" maxLength:"10"`
	Activity string     `json:"activity" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Present  int32      `json:"present" minimum:"0" maximum:"500"`
	Total    int32      `json:"total" minimum:"0" maximum:"500"`
}

type Club struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	ClubUpdate
	CoachName *string           `json:"coachName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Members   []ClubMember      `json:"members" maxItems:"500" doc:"Active pupils by name."`
	Meetings  []ClubMeetingLine `json:"meetings" maxItems:"200" doc:"Of this semester, newest first."`
	CanEdit   bool              `json:"canEdit" doc:"The caller may change members and meetings."`
	CanManage bool              `json:"canManage" doc:"The caller may change the club itself."`
	Version   int32             `json:"version" minimum:"1" maximum:"2147483647"`
}

type ClubMembersForm struct {
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" maxItems:"500" uniqueItems:"true"`
}

type ClubMarkForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	State     string   `json:"state" enum:"present,excused,absent"`
}

type ClubMeetingForm struct {
	Activity string         `json:"activity" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What was done."`
	Marks    []ClubMarkForm `json:"marks" maxItems:"500" doc:"Empty to take the meeting back."`
}

type ClubMark struct {
	Pupil AffairsPupil `json:"pupil"`
	State string       `json:"state" enum:"present,excused,absent"`
}

type ClubMeeting struct {
	Day      value.Date `json:"day" format:"date" maxLength:"10"`
	Activity string     `json:"activity" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
	Marks    []ClubMark `json:"marks" maxItems:"500" doc:"By name."`
}

type CounsellingText struct {
	HeldOn     value.Date  `json:"heldOn" format:"date" maxLength:"10"`
	Field      string      `json:"field" enum:"personal,social,learning,career"`
	Note       string      `json:"note" minLength:"1" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	FollowUp   string      `json:"followUp" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	FollowUpOn *value.Date `json:"followUpOn,omitempty" format:"date" maxLength:"10"`
}

type CounsellingForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	CounsellingText
}

type CounsellingNote struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	CounsellingText
	CounsellorName *string `json:"counsellorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Mine           bool    `json:"mine" doc:"The caller wrote it and may change it."`
	Version        int32   `json:"version" minimum:"1" maximum:"2147483647"`
}

type CounsellingFile struct {
	Pupil     AffairsPupil      `json:"pupil"`
	ClassName string            `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Notes     []CounsellingNote `json:"notes" maxItems:"200" doc:"Newest meeting first."`
}

type CounselledPupil struct {
	NoteID     value.ID     `json:"noteId" format:"uuid" maxLength:"36" doc:"The latest note. Opens the pupil's file."`
	Pupil      AffairsPupil `json:"pupil"`
	ClassName  string       `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	HeldOn     value.Date   `json:"heldOn" format:"date" maxLength:"10" doc:"Latest meeting."`
	Field      string       `json:"field" enum:"personal,social,learning,career"`
	FollowUpOn *value.Date  `json:"followUpOn,omitempty" format:"date" maxLength:"10"`
	Notes      int32        `json:"notes" minimum:"1" maximum:"100000"`
}

type CounselledPupils struct {
	Items []CounselledPupil `json:"items" maxItems:"500" doc:"Latest meeting first."`
}

type names map[value.ID]string

func (n names) of(id value.ID) *string {
	if name, ok := n[id]; ok {
		return &name
	}
	return nil
}

func each[A, B any](rows []A, show func(A) B) []B {
	out := make([]B, len(rows))
	for i, r := range rows {
		out[i] = show(r)
	}
	return out
}

func pupilBody(id value.ID, p application.Pupil) AffairsPupil {
	return AffairsPupil{ID: id, Name: p.Name, NIS: p.NIS}
}

func activeBody(p application.Pupil) AffairsPupil { return pupilBody(p.ID, p) }

func directoryBody(d application.Directory) AffairsPupils {
	return AffairsPupils{Classes: each(d.Classes, func(c application.Class) AffairsClass {
		return AffairsClass{ID: c.ID, Name: c.Name, Open: d.OpensRecords(c.ID)}
	}), Pupils: each(d.Pupils, activeBody)}
}

func ruleBody(r domain.Rule) ConductRule { return ConductRule(r) }
func stepBody(s domain.Step) ConductStep { return ConductStep(s) }

func policyBody(p domain.Policy) ConductPolicy {
	return ConductPolicy{Rules: each(p.Rules, ruleBody), Steps: each(p.Steps, stepBody), Version: p.Version}
}

func policy(f ConductPolicyForm) domain.Policy {
	return domain.Policy{
		Rules: each(f.Rules, func(r ConductRuleForm) domain.Rule {
			out := domain.Rule{Title: r.Title, Points: r.Points}
			if r.ID != nil {
				out.ID = *r.ID
			}
			return out
		}),
		Steps: each(f.Steps, func(s ConductStep) domain.Step { return domain.Step(s) }),
	}
}

func incident(f ConductReportForm) application.IncidentForm {
	return application.IncidentForm{Student: f.StudentID, Rule: f.RuleID, HappenedOn: f.HappenedOn, Note: f.Note}
}

func incidentBody(r application.Report, by names) ConductReport {
	out := ConductReport{
		ID: r.ID, Pupil: pupilBody(r.Student, r.Pupil), ClassID: r.Class, ClassName: r.ClassName, HappenedOn: r.HappenedOn, Rule: ruleBody(r.Rule), Note: r.Note,
		RecordedAt: r.CreatedAt, RecordedByName: by.of(r.RecordedBy), Guidance: r.Guidance, ConcludedAt: r.ConcludedAt, CanEdit: r.CanEdit, CanConclude: r.CanConclude, CanRefer: r.CanRefer, Version: r.Version,
	}
	if !r.Open() {
		out.Outcome = &r.Outcome
	}
	if r.ConcludedBy != nil {
		out.ConcludedByName = by.of(*r.ConcludedBy)
	}
	return out
}

func reportStaff(rows []application.Report) []value.ID {
	out := make([]value.ID, 0, 2*len(rows))
	for _, r := range rows {
		out = append(out, r.RecordedBy)
		if r.ConcludedBy != nil {
			out = append(out, *r.ConcludedBy)
		}
	}
	return out
}

func achievement(f AchievementForm) domain.Achievement {
	return domain.Achievement{Title: f.Title, Organiser: f.Organiser, Level: f.Level, Field: f.Field, AchievedOn: f.AchievedOn}
}

func wonBody(w application.Won) Achievement {
	return Achievement{
		ID: w.ID, Title: w.Title, Organiser: w.Organiser, Level: w.Level, Field: w.Field, AchievedOn: w.AchievedOn, CanEdit: w.CanEdit, Version: w.Version,
		Pupils: each(w.Pupils, func(p domain.Achiever) Achiever {
			return Achiever{Pupil: pupilBody(p.Student, w.Names[p.Student]), ClassName: p.ClassName}
		}),
	}
}

// recordBody shows a team's achievement without the rest of the team.
func recordBody(r application.Record, by names) PupilRecord {
	out := PupilRecord{Pupil: activeBody(r.Pupil), ClassName: r.Class.Name, Points: r.Points, Reports: each(r.Reports, func(i application.Report) ConductReport { return incidentBody(i, by) })}
	if r.Step != nil {
		out.Step = new(stepBody(*r.Step))
	}
	out.Achievements = each(r.Achievements, func(a domain.Achievement) Achievement {
		only := a.Pupils[:0:0]
		for _, p := range a.Pupils {
			if p.Student == r.Pupil.ID {
				only = append(only, p)
			}
		}
		a.Pupils = only
		return wonBody(application.Won{Achievement: a, Names: map[value.ID]application.Pupil{r.Pupil.ID: r.Pupil}})
	})
	return out
}

func club(f ClubForm) domain.Club {
	return domain.Club{Name: f.Name, Coach: f.CoachID, Weekday: f.Weekday, StartsAt: f.StartsAt, EndsAt: f.EndsAt, Place: f.Place}
}

func clubFields(c domain.Club) ClubUpdate {
	return ClubUpdate{ClubForm: ClubForm{Name: c.Name, CoachID: c.Coach, Weekday: c.Weekday, StartsAt: c.StartsAt, EndsAt: c.EndsAt, Place: c.Place}, Archived: c.Archived}
}

func clubBody(c application.ClubDetail, by names) Club {
	return Club{
		ID: c.ID, ClubUpdate: clubFields(c.Club), CoachName: by.of(c.Coach), CanEdit: c.CanEdit, CanManage: c.CanManage, Version: c.Version,
		Members: each(c.Members, func(m application.Member) ClubMember {
			return ClubMember{Pupil: activeBody(m.Pupil), ClassName: m.Class.Name, Present: m.Tally.Present, Excused: m.Tally.Excused, Absent: m.Tally.Absent}
		}),
		Meetings: each(c.Meetings, func(m application.MeetingCount) ClubMeetingLine {
			return ClubMeetingLine{Day: m.HeldOn, Activity: m.Activity, Present: m.Present, Total: m.Total}
		}),
	}
}

func meetingBody(m application.MeetingDetail) ClubMeeting {
	return ClubMeeting{Day: m.HeldOn, Activity: m.Activity, Marks: each(m.Marks, func(k application.Mark) ClubMark { return ClubMark{Pupil: activeBody(k.Pupil), State: k.State} })}
}

func note(f CounsellingText) domain.Note {
	return domain.Note{HeldOn: f.HeldOn, Field: f.Field, Text: f.Note, FollowUp: f.FollowUp, FollowUpOn: f.FollowUpOn}
}

func fileBody(f application.File, by names) CounsellingFile {
	return CounsellingFile{Pupil: pupilBody(f.Notes[0].Student, f.Pupil), ClassName: f.Class.Name, Notes: each(f.Notes, func(n domain.Note) CounsellingNote {
		return CounsellingNote{
			ID: n.ID, CounsellingText: CounsellingText{HeldOn: n.HeldOn, Field: n.Field, Note: n.Text, FollowUp: n.FollowUp, FollowUpOn: n.FollowUpOn},
			CounsellorName: by.of(n.Counsellor), Mine: n.Counsellor == f.Me, Version: n.Version,
		}
	})}
}

func counselledBody(rows []application.Talk) CounselledPupils {
	return CounselledPupils{Items: each(rows, func(t application.Talk) CounselledPupil {
		n := t.Latest
		return CounselledPupil{NoteID: n.ID, Pupil: pupilBody(n.Student, t.Pupil), ClassName: t.Class.Name, HeldOn: n.HeldOn, Field: n.Field, FollowUpOn: n.FollowUpOn, Notes: t.Notes}
	})}
}
