package domain

import (
	"maps"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// What a product is. The last two stay closed until a lawyer clears them (BR-008).
const (
	General  = "general"
	Uniform  = "uniform"
	Textbook = "textbook"
)

type (
	// Product is something the shop sells, in one or more sizes.
	Product struct {
		ID                value.ID
		Name, Kind, About string
		Archived          bool
		Version           int32
		Variants          []Variant
	}
	// Variant is one size. A product without sizes has one with an empty label.
	Variant struct {
		ID       value.ID
		Label    string
		Price    value.Rupiah
		Archived bool
		Shelf
	}
	// Shelf is how many pieces lie there and what they were bought for.
	Shelf struct {
		Quantity int32
		Worth    value.Rupiah
	}
	// Pick is what somebody buys, brings back or counts.
	Pick struct {
		Variant  value.ID
		Quantity int32
	}
	// Order is what a guardian wants for their child, at the prices of that moment.
	Order struct {
		ID, Student value.ID
		State       string
		Reason      string
		At          time.Time
		Lines       []OrderLine
	}
	OrderLine struct {
		Variant  value.ID
		Name     string
		Price    value.Rupiah
		Quantity int32
	}
)

// Where an order stands.
const (
	Placed    = "placed"
	Ready     = "ready"
	Collected = "collected"
	Cancelled = "cancelled"
)

// ForSchool reports whether the product is for the school's own dress or lessons.
func (p Product) ForSchool() bool { return p.Kind != General }

// Called is how records name a size.
func (p Product) Called(v Variant) string { return strings.TrimSpace(p.Name + " " + v.Label) }

// Take is what so many pieces cost, at the average of what lies there. The last piece takes what is left (BR-003).
func (s Shelf) Take(n int32) (value.Rupiah, error) {
	if n > s.Quantity {
		return 0, ErrStockShort
	}
	if n == s.Quantity {
		return s.Worth, nil
	}
	return proportion(s.Worth, int64(n), int64(s.Quantity)), nil
}

// Counted is the line that brings the shelf to what somebody counted. Pieces nobody knew of come in at the average, and at no
// cost onto an empty shelf.
func (s Shelf) Counted(n int32) (quantity int32, cost value.Rupiah) {
	if n <= s.Quantity {
		lost, _ := s.Take(s.Quantity - n)
		return n - s.Quantity, -lost
	}
	if s.Quantity == 0 {
		return n, 0
	}
	return n - s.Quantity, proportion(s.Worth, int64(n-s.Quantity), int64(s.Quantity))
}

// CheckVariants refuses a list of sizes with a name twice.
func CheckVariants(vs []Variant) error {
	seen := map[string]bool{}
	for _, v := range vs {
		name := strings.ToLower(v.Label)
		if seen[name] {
			return &FieldError{Field: "body.variants", Message: "Ukuran yang sama tertulis dua kali"}
		}
		if name == "" && len(vs) > 1 {
			return &FieldError{Field: "body.variants", Message: "Tulis nama setiap ukuran"}
		}
		seen[name] = true
	}
	return nil
}

// SamePicks tells whether two requests ask for the same pieces, in any order.
func SamePicks(a, b []Pick) bool { return len(a) == len(b) && maps.Equal(pieces(a), pieces(b)) }

func pieces(picks []Pick) map[value.ID]int32 {
	out := make(map[value.ID]int32, len(picks))
	for _, p := range picks {
		out[p.Variant] += p.Quantity
	}
	return out
}
