package domain

// Grade is one step of a foreign scale with the lowest score that earns it (0067).
type Grade struct {
	Name string
	From int32
}

// GradeOf is the best grade the score reaches; grades run from the best down to one that starts at 0.
func GradeOf(grades []Grade, score int32) string {
	for _, g := range grades {
		if score >= g.From {
			return g.Name
		}
	}
	return ""
}
