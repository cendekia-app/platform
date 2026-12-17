package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrInvalidMonth is returned when a usage month query is not a valid YYYY-MM calendar month (FR-023).
var ErrInvalidMonth = errors.New("billing: invalid month")

// AllFeatures lists the prepaid credit services in canonical API order.
var AllFeatures = [3]Feature{FeatureAI, FeatureWhatsApp, FeatureSMS}

var monthPattern = regexp.MustCompile(`^([0-9]{4})-(0[1-9]|1[0-2])$`)

// ParseMonth parses a YYYY-MM calendar month and returns its half-open date
// interval [from, to) in calendar dates (start of month to start of next month).
func ParseMonth(raw string) (from, to value.Date, err error) {
	m := monthPattern.FindStringSubmatch(raw)
	if m == nil {
		return value.Date{}, value.Date{}, ErrInvalidMonth
	}
	year, err := strconv.Atoi(m[1])
	if err != nil || year < 1 {
		return value.Date{}, value.Date{}, ErrInvalidMonth
	}
	mon, err := strconv.Atoi(m[2])
	if err != nil || mon < 1 || mon > 12 {
		return value.Date{}, value.Date{}, ErrInvalidMonth
	}
	from, err = value.ParseDate(fmt.Sprintf("%04d-%02d-01", year, mon))
	if err != nil {
		return value.Date{}, value.Date{}, ErrInvalidMonth
	}
	nextYear, nextMon := year, mon+1
	if nextMon == 13 {
		nextYear, nextMon = year+1, 1
	}
	to, err = value.ParseDate(fmt.Sprintf("%04d-%02d-01", nextYear, nextMon))
	if err != nil {
		return value.Date{}, value.Date{}, ErrInvalidMonth
	}
	return from, to, nil
}

// ServiceTariff pairs one service's current tariff with its next scheduled tariff (FR-024).
type ServiceTariff struct {
	Feature Feature
	Current *CreditTariff
	Next    *CreditTariff
}

// UsageRow is one (feature, unit) aggregate of consumed credits for a month.
type UsageRow struct {
	Feature  Feature
	UnitID   value.ID
	Quantity int64
	Amount   value.Rupiah
}

// UnitUsage is one unit's consumption of a service in a month (FR-023).
type UnitUsage struct {
	UnitID   value.ID
	Quantity int64
	Amount   value.Rupiah
}

// ServiceUsage is one service's total and per-unit consumption in a month (FR-023).
type ServiceUsage struct {
	Feature  Feature
	Quantity int64
	Amount   value.Rupiah
	Units    []UnitUsage
}

// CreditUsage is a month's credit consumption per service and readable unit (FR-023).
type CreditUsage struct {
	Month    string
	Services []ServiceUsage
}

// AggregateUsage groups per-unit consumption rows into CreditUsage with all
// services in canonical order (ai, whatsapp, sms).
func AggregateUsage(month string, rows []UsageRow) CreditUsage {
	byFeature := make(map[Feature]*ServiceUsage, len(AllFeatures))
	services := make([]ServiceUsage, len(AllFeatures))
	for i, f := range AllFeatures {
		services[i] = ServiceUsage{Feature: f, Units: []UnitUsage{}}
		byFeature[f] = &services[i]
	}
	for _, r := range rows {
		svc, ok := byFeature[r.Feature]
		if !ok {
			continue
		}
		svc.Quantity += r.Quantity
		svc.Amount += r.Amount
		svc.Units = append(svc.Units, UnitUsage{
			UnitID:   r.UnitID,
			Quantity: r.Quantity,
			Amount:   r.Amount,
		})
	}
	return CreditUsage{Month: month, Services: services}
}

// AssembleServiceTariffs orders current and next tariffs across all services in canonical order (FR-024).
func AssembleServiceTariffs(current, next map[Feature]CreditTariff) []ServiceTariff {
	out := make([]ServiceTariff, 0, len(AllFeatures))
	for _, f := range AllFeatures {
		st := ServiceTariff{Feature: f}
		if cur, ok := current[f]; ok {
			c := cur
			st.Current = &c
		}
		if nxt, ok := next[f]; ok {
			n := nxt
			st.Next = &n
		}
		out = append(out, st)
	}
	return out
}
