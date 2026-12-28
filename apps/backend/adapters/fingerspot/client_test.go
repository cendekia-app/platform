package fingerspot

import (
	"strings"
	"testing"
	"time"
)

func TestCardEntry(t *testing.T) {
	t.Parallel()
	const valid = `{"type":"attlog","cloud_id":"desk","data":{"pin":"0000000042","scan":"2026-12-26 06:58","verify":"3","status_scan":"0"}}`
	zone := time.FixedZone("WITA", 8*3600)
	pin, stamp, ok := (Reader{}).CardEntry([]byte(valid), "desk", zone)
	if !ok || pin != "0000000042" || stamp.UTC().Format(time.RFC3339) != "2026-12-25T22:58:00Z" {
		t.Fatal("lost leading zeros or local minute")
	}
	for _, change := range [][2]string{{"desk", "other"}, {"attlog", "user"}, {"0000000042", "42"}, {"06:58", "24:01"}, {`"0"`, `"1"`}, {`"pin"`, `"template":"x","pin"`}, {`"3"`, `"1"`}, {`"3"`, `"2"`}, {`"3"`, `"4"`}, {`"3"`, `"6"`}, {`"3"`, `"9"`}, {valid, valid + valid}, {valid, "{"}} {
		if _, _, ok := (Reader{}).CardEntry([]byte(strings.Replace(valid, change[0], change[1], 1)), "desk", zone); ok {
			t.Error("accepted unsupported machine input")
		}
	}
}
