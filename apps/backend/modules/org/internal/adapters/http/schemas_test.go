package http

import (
	"encoding/json"
	"testing"
)

func TestSchoolNumbers(t *testing.T) {
	t.Parallel()
	npsn, nsm := "00123456", "001234567890"
	for _, tc := range []struct {
		npsn, nsm *string
		valid     bool
	}{
		{nil, nil, false}, {&npsn, nil, true}, {nil, &nsm, true}, {&npsn, &nsm, true},
	} {
		r := CreateUnitRequest{NPSN: tc.npsn, NSM: tc.nsm}
		if (len(r.Resolve(nil)) == 0) != tc.valid {
			t.Errorf("NPSN present=%t, NSM present=%t, want valid=%t", tc.npsn != nil, tc.nsm != nil, tc.valid)
		}
	}
}

func TestPatchValueWireFormat(t *testing.T) {
	for _, body := range []string{`{"npsn":"AB012345"}`, `{"name":"Mawar"}`} {
		var change UpdateUnitIdentityRequest
		if err := json.Unmarshal([]byte(body), &change); err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(change)
		if err != nil || string(got) != body {
			t.Fatalf("round trip %s: %s, %v", body, got, err)
		}
	}
}
