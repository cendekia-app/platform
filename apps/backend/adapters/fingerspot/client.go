// Package fingerspot recognises card entries in spontaneous attendance callbacks.
package fingerspot

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"time"
)

type Reader struct{}

var chip = regexp.MustCompile("^[0-9]{10}$")

// CardEntry only accepts machines configured with the chip as the user PIN.
// Unknown fields (including any template) invalidate the callback.
func (Reader) CardEntry(raw []byte, cloud string, zone *time.Location) (string, time.Time, bool) {
	var event struct {
		Type  string `json:"type"`
		Cloud string `json:"cloud_id"`
		Data  struct {
			PIN    string `json:"pin"`
			Scan   string `json:"scan"`
			Verify string `json:"verify"`
			Status string `json:"status_scan"`
		} `json:"data"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&event) != nil || decoder.Decode(new(any)) != io.EOF || event.Type != "attlog" || cloud == "" || event.Cloud != cloud ||
		event.Data.Verify != "3" || event.Data.Status != "0" || !chip.MatchString(event.Data.PIN) {
		return "", time.Time{}, false
	}
	at, err := time.ParseInLocation("2006-01-02 15:04", event.Data.Scan, zone)
	if err != nil {
		return "", time.Time{}, false
	}
	return event.Data.PIN, at, true
}
