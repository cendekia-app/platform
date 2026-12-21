package domain

import "strings"

func ValidPIN(pin string) bool {
	if len(pin) != 6 {
		return false
	}
	for i := range len(pin) {
		if pin[i] < '0' || pin[i] > '9' {
			return false
		}
	}
	ascending, descending := "0123456789", "9876543210"
	return pin != strings.Repeat(pin[:1], 6) && !strings.Contains(ascending, pin) && !strings.Contains(descending, pin)
}
