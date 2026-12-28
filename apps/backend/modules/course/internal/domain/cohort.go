package domain

import (
	"sort"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Cohort is a group that follows one programme. Without Ends it takes learners until the office closes it.
type Cohort struct {
	ID, Programme value.ID
	Name          string
	Starts        value.Date
	Ends          *value.Date
	Places        *int32
	Version       int32
}

// Open tells whether the group runs on that day.
func (c Cohort) Open(on value.Date) bool {
	return !on.Before(c.Starts) && (c.Ends == nil || !on.After(*c.Ends))
}

// Clean checks a group against the learners and sessions it already has.
func (c Cohort) Clean(learners []Learner, sessions []Session) (Cohort, error) {
	if c.Name = oneLine(c.Name); c.Name == "" {
		return c, &FieldError{"body.name", "Isi nama kelompok"}
	}
	if c.Ends != nil && c.Ends.Before(c.Starts) {
		return c, &FieldError{"body.ends", "Hari terakhir harus setelah hari pertama"}
	}
	var now int32
	for _, l := range learners {
		if !c.Open(l.Joined) {
			return c, &FieldError{"body.starts", "Ada peserta yang masuk di luar masa kelompok ini"}
		}
		if l.Left == nil {
			now++
		}
	}
	for _, s := range sessions {
		if !s.Cancelled && !c.Open(s.Day) {
			return c, &FieldError{"body.ends", "Ada sesi di luar masa kelompok ini"}
		}
	}
	if c.Places != nil && *c.Places < now {
		return c, &FieldError{"body.places", "Peserta sekarang lebih banyak dari jumlah tempat"}
	}
	return c, nil
}

// Learner is somebody's time in a group: from Joined up to, but not on, Left.
type Learner struct {
	ID, Cohort, Student value.ID
	Joined              value.Date
	Left                *value.Date
	Reason              string
	Version             int32
}

// In tells whether the learner was in the group on that day (BR-001).
func (l Learner) In(on value.Date) bool {
	return !on.Before(l.Joined) && (l.Left == nil || on.Before(*l.Left))
}

// Admit decides whether somebody can join on that day (FR-004). learners are those of the group.
func (c Cohort) Admit(learners []Learner, student value.ID, on value.Date) error {
	if !c.Open(on) {
		return ErrClosed
	}
	for _, l := range learners {
		if l.Student == student && (l.Left == nil || on.Before(*l.Left)) {
			return ErrLearning
		}
	}
	if c.Places != nil && peakFrom(learners, on) >= *c.Places {
		return ErrFull
	}
	return nil
}

// A new learner takes a place from on until the end of the group. Combine arrivals and
// departures on each day because a place is available again on the day somebody leaves.
func peakFrom(learners []Learner, on value.Date) int32 {
	changes := make(map[value.Date]int32)
	for _, l := range learners {
		if l.Left != nil {
			if !on.Before(*l.Left) {
				continue
			}
			changes[*l.Left]--
		}
		start := l.Joined
		if start.Before(on) {
			start = on
		}
		changes[start]++
	}
	days := make([]value.Date, 0, len(changes))
	for day := range changes {
		days = append(days, day)
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
	var present, peak int32
	for _, day := range days {
		present += changes[day]
		peak = max(peak, present)
	}
	return peak
}

const (
	FaceToFace  = "face_to_face"
	Tutorial    = "tutorial"
	Independent = "independent"
)

const (
	Present = "present"
	Excused = "excused"
	Absent  = "absent"
)

const dayMinutes = 24 * 60

// Session is one meeting. Begins counts minutes from midnight. Version is that of its attendance: 0 before anybody recorded it.
type Session struct {
	ID, Cohort      value.ID
	Day             value.Date
	Begins, Minutes int32
	Mode            string
	Tutor           value.ID
	Topic, Place    string
	Version         int32
	Cancelled       bool
	Reason          string
}

// schoolOffset is WIB, the zone of value.Date.
const schoolOffset = 7 * time.Hour

func (s Session) Begun(at time.Time) bool {
	return !at.Before(s.Day.MidnightUTC().Add(time.Duration(s.Begins)*time.Minute - schoolOffset))
}

func (s Session) held() bool { return s.Version > 0 && !s.Cancelled }

// Clashes tells whether one tutor would teach both at the same time. Touching times do not clash.
func (s Session) Clashes(o Session) bool {
	return !s.Cancelled && !o.Cancelled && s.Tutor == o.Tutor && s.Day == o.Day && s.Begins < o.Begins+o.Minutes && o.Begins < s.Begins+s.Minutes
}

// Weekly repeats a session on the same weekday and refuses a week outside the group.
func (c Cohort) Weekly(first Session, weeks int) ([]Session, error) {
	first.Topic, first.Place = oneLine(first.Topic), oneLine(first.Place)
	if first.Begins+first.Minutes > dayMinutes {
		return nil, &FieldError{"body.minutes", "Sesi harus selesai sebelum tengah malam"}
	}
	out := make([]Session, weeks)
	for i := range out {
		s := first
		s.ID, s.Cohort, s.Day = value.NewID(), c.ID, first.Day.AddDays(7*i)
		if !c.Open(s.Day) {
			return nil, &FieldError{"body.day", "Kelompok ini tidak berjalan pada " + s.Day.String()}
		}
		out[i] = s
	}
	return out, nil
}
