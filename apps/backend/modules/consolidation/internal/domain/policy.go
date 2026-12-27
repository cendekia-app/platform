package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

type PolicyState string

const (
	PolicyDraft     PolicyState = "draft"
	PolicyIssued    PolicyState = "issued"
	PolicyWithdrawn PolicyState = "withdrawn"
)

// PolicyText is a rule of the foundation in its own words.
type PolicyText struct {
	Title, Number, Body string
	StartsOn            value.Date
}

// Receipt is one unit that a policy went to. ConfirmedOn is nil until its principal has read it.
type Receipt struct {
	School      value.ID
	ConfirmedOn *value.Date
}

// Policy is a rule that the office writes and the schools it names follow.
type Policy struct {
	ID, Office value.ID
	PolicyText
	State    PolicyState
	IssuedOn *value.Date
	Reason   string // why it was withdrawn
	Receipts []Receipt
	Version  int32
}

// Clean trims and checks the text.
func (t PolicyText) Clean() (PolicyText, error) {
	t.Number = trimmed(t.Number)
	if err := required(&t.Title, "title", "Isi judul"); err != nil {
		return t, err
	}
	if err := required(&t.Body, "body", "Isi kebijakan"); err != nil {
		return t, err
	}
	if t.StartsOn.IsZero() {
		return t, &FieldError{"body.startsOn", "Pilih tanggal"}
	}
	return t, nil
}

// Change replaces the text of a draft.
func (p *Policy) Change(t PolicyText) error {
	if p.State != PolicyDraft {
		return ErrPolicyIssued
	}
	t, err := t.Clean()
	if err != nil {
		return err
	}
	p.PolicyText = t
	p.Version++
	return nil
}

// Issue sends the policy to schools and fixes its text.
func (p *Policy) Issue(schools []value.ID, today value.Date) error {
	if p.State != PolicyDraft {
		return ErrPolicyIssued
	}
	seen := map[value.ID]bool{}
	for _, id := range schools {
		if !seen[id] {
			seen[id] = true
			p.Receipts = append(p.Receipts, Receipt{School: id})
		}
	}
	if len(p.Receipts) == 0 {
		return &FieldError{"body.schoolIds", "Pilih sekolah"}
	}
	p.State, p.IssuedOn = PolicyIssued, &today
	p.Version++
	return nil
}

// Withdraw ends a policy, or drops a draft.
func (p *Policy) Withdraw(reason string) error {
	if p.State == PolicyWithdrawn {
		return ErrPolicyClosed
	}
	if err := required(&reason, "reason", "Isi alasan"); err != nil {
		return err
	}
	p.State, p.Reason = PolicyWithdrawn, reason
	p.Version++
	return nil
}

// Confirm records once that a school has read the policy. It tells whether this call did it.
func (p *Policy) Confirm(school value.ID, today value.Date) (bool, error) {
	for i, r := range p.Receipts {
		if r.School != school {
			continue
		}
		if r.ConfirmedOn != nil {
			return false, nil
		}
		if p.State != PolicyIssued {
			return false, ErrPolicyClosed
		}
		p.Receipts[i].ConfirmedOn = &today
		return true, nil
	}
	return false, ErrNotFound
}
