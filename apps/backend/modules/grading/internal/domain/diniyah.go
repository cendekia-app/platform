package domain

import "strings"

// Diniyah reports whether a unit level writes the report book of a madrasah diniyah takmiliyah (0062).
func Diniyah(level string) bool { return strings.HasPrefix(level, "mdt_") }

// Manners are the three words an MDT homeroom teacher gives a pupil: A, B, C or K for kurang.
type Manners struct {
	Conduct     string `json:"conduct,omitempty" enum:"A,B,C,K" maxLength:"1" doc:"Kelakuan. Only in an MDT."`
	Diligence   string `json:"diligence,omitempty" enum:"A,B,C,K" maxLength:"1" doc:"Kerajinan. Only in an MDT."`
	Cleanliness string `json:"cleanliness,omitempty" enum:"A,B,C,K" maxLength:"1" doc:"Kebersihan. Only in an MDT."`
}

// Given reports whether the homeroom teacher filled in all three.
func (m Manners) Given() bool {
	return m.Conduct != "" && m.Diligence != "" && m.Cleanliness != ""
}

// guideLimits are the highest scores for C and for B by passing score, from the report book of SK Dirjen Pendis 3633/2023.
var guideLimits = map[int32][2]int32{80: {86, 93}, 75: {83, 92}, 70: {79, 89}, 65: {76, 88}}

// Letter grades a score against the score to reach (0062 BR-001). A passing score the guide does not list divides what
// remains up to 100 in three equal parts.
func Letter(score, passing int32) string {
	limits, ok := guideLimits[passing]
	if !ok {
		limits = [2]int32{passing + (100-passing)/3, passing + 2*(100-passing)/3}
	}
	switch {
	case score < passing:
		return "D"
	case score <= limits[0]:
		return "C"
	case score <= limits[1]:
		return "B"
	}
	return "A"
}

// averageOf is the fewest scores an average may stand for: with fewer, a family could work out another child's score.
const averageOf = 5

// ClassAverage is the mean of the final scores, rounded half up, or nil when too few pupils have one (0062 BR-002).
func ClassAverage(finals []*int32) *int32 {
	var sum, n int32
	for _, f := range finals {
		if f != nil {
			sum, n = sum+*f, n+1
		}
	}
	if n < averageOf {
		return nil
	}
	return new((2*sum + n) / (2 * n))
}
