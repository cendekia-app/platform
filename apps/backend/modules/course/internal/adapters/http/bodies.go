package http

import (
	"fmt"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

const hourMinutes = 60

// minutesOf reads "13:30", which the contract already checked.
func minutesOf(clock string) int32 {
	var hour, minute int32
	_, _ = fmt.Sscanf(clock, "%d:%d", &hour, &minute)
	return hour*hourMinutes + minute
}

func clockOf(minutes int32) string {
	return fmt.Sprintf("%02d:%02d", minutes/hourMinutes, minutes%hourMinutes)
}

// dayText is a day as people write it, 05-02-2027.
func dayText(d value.Date) string { return d.MidnightUTC().Format("02-01-2006") }

func (f CourseProgrammeForm) programme(id value.ID, version int32) domain.Programme {
	out := domain.Programme{ID: id, Name: f.Name, Kind: f.Kind, Pass: f.Pass, Share: f.Share, Credits: f.Credits, Archived: f.Archived, Version: version, Materials: make([]domain.Material, len(f.Materials))}
	for i, m := range f.Materials {
		out.Materials[i].Name = m.Name
		if m.ID != nil {
			out.Materials[i].ID = *m.ID
		}
	}
	return out
}

func programmeBody(p domain.Programme) CourseProgramme {
	out := CourseProgramme{ID: p.ID, CourseRules: CourseRules{Name: p.Name, Kind: p.Kind, Pass: p.Pass, Share: p.Share, Credits: p.Credits}, Archived: p.Archived, Materials: make([]CourseMaterial, len(p.Materials)), Version: p.Version}
	for i, m := range p.Materials {
		out.Materials[i] = CourseMaterial(m)
	}
	return out
}

func cohortBody(c domain.Cohort) CourseCohort {
	return CourseCohort{ID: c.ID, ProgrammeID: c.Programme, CourseCohortDays: CourseCohortDays{Name: c.Name, Starts: c.Starts, Ends: c.Ends, Places: c.Places}, Version: c.Version}
}

func pageBody(p application.CohortPage) CourseCohortPage {
	out := CourseCohortPage{Cohort: cohortBody(p.Cohort), Programme: programmeBody(p.Programme), Learners: make([]CourseLearner, len(p.Learners)), Sessions: make([]CourseSession, len(p.Sessions)), Today: p.Today}
	for i, l := range p.Learners {
		out.Learners[i] = learnerBody(l, p.Programme)
	}
	for i, x := range p.Sessions {
		out.Sessions[i] = sessionBody(x.Session, x.Tutor, x.Unmarked)
	}
	return out
}

func learnerBody(l application.LearnerRow, p domain.Programme) CourseLearner {
	out := CourseLearner{ID: l.ID, StudentID: l.Student, Name: l.Name, Joined: l.Joined, Left: l.Left, LeaveReason: some(l.Reason), Version: l.Version, Progress: progressBody(l.Progress, p),
		Scores: []CourseScore{}, AttendedAll: l.Attended, PassedAll: l.Passed, Certificates: make([]CourseCertificate, len(l.Certificates))}
	for _, m := range p.Materials {
		if score, ok := l.Scores[m.ID]; ok {
			out.Scores = append(out.Scores, CourseScore{MaterialID: m.ID, Score: score})
		}
	}
	for i, c := range l.Certificates {
		out.Certificates[i] = certificateBody(c)
	}
	return out
}

func progressBody(r domain.Progress, p domain.Programme) CourseProgress {
	out := CourseProgress{Held: r.Held, Attended: r.Attended}
	if p.Equivalency() {
		out.Load = &CourseLoad{HourTenths: r.HourTenths, CreditTenths: r.CreditTenths(), Credits: p.Credits}
	}
	return out
}

func meetingBody(s domain.Session) CourseMeeting {
	return CourseMeeting{ID: s.ID, Day: s.Day, Begins: clockOf(s.Begins), Minutes: s.Minutes, Mode: s.Mode, Topic: s.Topic, Place: s.Place}
}

func sessionBody(s domain.Session, tutor string, unmarked bool) CourseSession {
	return CourseSession{CourseMeeting: meetingBody(s), TutorName: tutor, NeedsAttendance: unmarked, Recorded: s.Version > 0, CancelReason: some(s.Reason)}
}

func lessonBody(p application.LessonPage) CourseSessionPage {
	out := CourseSessionPage{CohortID: p.Session.Cohort, CohortName: p.Cohort, ProgrammeName: p.Programme, Version: p.Session.Version, Begun: p.Begun, Mine: p.Mine, Learners: make([]CourseComer, len(p.Comers))}
	unmarked := false
	for i, c := range p.Comers {
		out.Learners[i] = CourseComer{LearnerID: c.Learner, Name: c.Name, Status: some(c.Status)}
		unmarked = unmarked || c.Status == ""
	}
	out.CourseSession = sessionBody(p.Session, p.Tutor, p.Begun && !p.Session.Cancelled && unmarked)
	return out
}

func certificateBody(c domain.Certificate) CourseCertificate {
	x := c.Content
	out := CourseCertificate{ID: c.ID, Number: c.Number, Kind: c.Kind, IssuedOn: c.On, School: x.School, SchoolNumber: x.SchoolNumber, Address: x.Address, SignedAt: x.SignedAt, Principal: x.Principal, PrincipalNumber: x.PrincipalNumber,
		Accreditation: x.Accreditation, Learner: x.Learner, BirthPlace: x.BirthPlace, BornOn: x.BornOn, Programme: x.Programme, ProgrammeKind: x.ProgrammeKind, Joined: x.Joined, Held: x.Held, Attended: x.Attended,
		Materials: make([]CourseMaterialScore, len(x.Materials)), CancelReason: some(c.Reason)}
	for i, m := range x.Materials {
		out.Materials[i] = CourseMaterialScore(m)
	}
	return out
}

func childBody(c application.ChildCourse) ChildCourse {
	p := c.Programme
	out := ChildCourse{ID: c.Learner.ID, CohortName: c.Cohort.Name, ProgrammeName: p.Name, Kind: p.Kind, Pass: p.Pass, Share: p.Share, Joined: c.Learner.Joined, Left: c.Learner.Left, Ends: c.Cohort.Ends,
		Progress: progressBody(c.Progress, p), Materials: make([]ChildCourseMaterial, len(p.Materials)), Sessions: make([]ChildCourseSession, len(c.Sessions))}
	for i, m := range p.Materials {
		out.Materials[i].Name = m.Name
		if score, ok := c.Scores[m.ID]; ok {
			out.Materials[i].Score = &score
		}
	}
	for i, s := range c.Sessions {
		out.Sessions[i] = ChildCourseSession{CourseMeeting: meetingBody(s), Status: some(c.Marks[s.ID])}
	}
	if c.Certificate != nil {
		body := certificateBody(*c.Certificate)
		out.Certificate = &body
	}
	return out
}

// some leaves an empty text out of the answer.
func some(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}
