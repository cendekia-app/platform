package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// AuditText is the plan of an audit: what is checked at which school, over which period, when and by whom.
type AuditText struct {
	School                 value.ID
	Subject                string
	CheckedFrom, CheckedTo value.Date
	StartsOn, EndsOn       value.Date
	Lead                   string
}

// Audit is one check of a school by the office.
type Audit struct {
	ID, Office value.ID
	AuditText
	ClosedOn   *value.Date
	Conclusion string
	Version    int32
}

// Clean trims and checks the plan.
func (t AuditText) Clean() (AuditText, error) {
	if err := required(&t.Subject, "subject", "Isi yang diperiksa"); err != nil {
		return t, err
	}
	if err := required(&t.Lead, "lead", "Isi ketua pemeriksa"); err != nil {
		return t, err
	}
	switch {
	case t.CheckedFrom.IsZero() || t.CheckedTo.Before(t.CheckedFrom):
		return t, &FieldError{"body.checkedTo", "Periode berakhir sebelum dimulai"}
	case t.StartsOn.IsZero() || t.EndsOn.Before(t.StartsOn):
		return t, &FieldError{"body.endsOn", "Pemeriksaan selesai sebelum dimulai"}
	}
	return t, nil
}

// Change replaces the plan. The school stays, because findings may stand on it.
func (a *Audit) Change(t AuditText) error {
	if a.ClosedOn != nil {
		return ErrAuditClosed
	}
	t.School = a.School
	t, err := t.Clean()
	if err != nil {
		return err
	}
	a.AuditText = t
	a.Version++
	return nil
}

// Close ends an audit once every finding is done.
func (a *Audit) Close(findings []Finding, conclusion string, today value.Date) error {
	if a.ClosedOn != nil {
		return ErrAuditClosed
	}
	for _, f := range findings {
		if f.Open() {
			return ErrFindingsOpen
		}
	}
	if err := required(&conclusion, "conclusion", "Isi kesimpulan"); err != nil {
		return err
	}
	a.ClosedOn, a.Conclusion = &today, conclusion
	a.Version++
	return nil
}

// KnownToSchool tells whether the school may see the audit: from its first day, or once something was sent.
func (a Audit) KnownToSchool(sent []Finding, today value.Date) bool {
	return len(sent) > 0 || a.ClosedOn != nil || !today.Before(a.StartsOn)
}
