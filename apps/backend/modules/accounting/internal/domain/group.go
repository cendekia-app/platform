package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Together adds up the statements of units of one foundation. Income from each other and the matching expense leave the total, so
// that money which only changed hands inside the foundation counts once. unmatched is what was sent and not received (positive), or
// received and not sent (negative); it stays in the total.
func Together(parts []Statement) (total Statement, unmatched value.Rupiah) {
	total = Statement{Position: map[Line]value.Rupiah{}, Activities: map[Line]Columns{}, Flows: map[Flow]value.Rupiah{}, Accounts: map[value.ID]Balance{}}
	for i, p := range parts {
		if i == 0 || p.From.Before(total.From) {
			total.From = p.From
		}
		if p.To.After(total.To) {
			total.To = p.To
		}
		for line, amount := range p.Position {
			total.Position[line] += amount
		}
		for line, c := range p.Activities {
			total.Activities[line] = total.Activities[line].plus(c)
		}
		for flow, amount := range p.Flows {
			total.Flows[flow] += amount
		}
		total.Start, total.End, total.Adjusted = total.Start.plus(p.Start), total.End.plus(p.End), total.Adjusted.plus(p.Adjusted)
		total.Released += p.Released
		total.CashStart += p.CashStart
		total.CashEnd += p.CashEnd
	}
	return total, total.eliminate()
}

func (s *Statement) eliminate() value.Rupiah {
	in, out := s.Activities[FromUnits], s.Activities[ToUnits].Free
	matched := max(0, min(in.Free+in.Restricted, out))
	free := min(matched, max(0, in.Free))
	restricted := matched - free
	s.Activities[FromUnits] = Columns{Free: in.Free - free, Restricted: in.Restricted - restricted}
	s.Activities[ToUnits] = Columns{Free: out - matched}
	// The sender gave free money and the receiver holds it for one purpose. Inside the foundation that is a restriction, not a gift.
	s.Released -= restricted
	return out - in.Free - in.Restricted
}
