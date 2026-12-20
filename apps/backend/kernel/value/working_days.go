package value

import "time"

// National holidays and joint leave, indexed by month*100+day.
// https://www.setneg.go.id/baca/index/inilah_skb_3_menteri_libur_nasional_dan_cuti_bersama_2026
// https://setneg.go.id/baca/index/inilah_skb_3_menteri_libur_nasional_dan_cuti_bersama_2027
var holidays = map[int]map[int]bool{
	2026: {101: true, 116: true, 216: true, 217: true, 318: true, 319: true, 320: true, 321: true, 322: true, 323: true, 324: true, 403: true, 405: true, 501: true, 514: true, 515: true, 527: true, 528: true, 531: true, 601: true, 616: true, 817: true, 825: true, 1224: true, 1225: true},
	2027: {101: true, 105: true, 205: true, 206: true, 308: true, 309: true, 310: true, 311: true, 312: true, 315: true, 325: true, 326: true, 328: true, 501: true, 506: true, 517: true, 518: true, 519: true, 520: true, 601: true, 606: true, 815: true, 817: true, 1224: true, 1225: true, 1226: true},
}

// IsWorkingDay counts only weekdays covered by a published calendar.
func IsWorkingDay(d Date) bool {
	days, ok := holidays[d.year]
	return ok && d.Weekday() != time.Saturday && d.Weekday() != time.Sunday && !days[int(d.month)*100+d.day]
}

// WorkingDaysBetween counts [from,to). A negative result rejects reversed
// intervals and missing calendars instead of assuming a year has no holidays.
func WorkingDaysBetween(from, to Date) int32 {
	if from.After(to) || holidays[to.year] == nil {
		return -1
	}
	var count int32
	for d := from; d.Before(to); d = d.AddDays(1) {
		if holidays[d.year] == nil {
			return -1
		}
		if IsWorkingDay(d) {
			count++
		}
	}
	return count
}

// WorkingMinutesBetween sums the overlap with daily WIB office hours before
// rounding down to minutes. Invalid intervals and unknown years return -1.
func WorkingMinutesBetween(from, to time.Time, open, closeAt time.Duration) int32 {
	if from.After(to) || open < 0 || open >= closeAt || closeAt > 24*time.Hour {
		return -1
	}
	var total time.Duration
	last := DayOf(to)
	for d := DayOf(from); ; d = d.AddDays(1) {
		if holidays[d.year] == nil {
			return -1
		}
		if IsWorkingDay(d) {
			midnight := time.Date(d.year, d.month, d.day, 0, 0, 0, 0, jakartaLoc)
			start, end := midnight.Add(open), midnight.Add(closeAt)
			if from.After(start) {
				start = from
			}
			if to.Before(end) {
				end = to
			}
			if end.After(start) {
				total += end.Sub(start)
			}
		}
		if d == last {
			break
		}
	}
	return int32(total / time.Minute)
}
