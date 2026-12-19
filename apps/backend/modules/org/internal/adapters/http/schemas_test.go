package http

import (
	"encoding/json"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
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
		r := CreateUnitRequest{NPSN: server.PatchValue[string]{Value: tc.npsn}, NSM: server.PatchValue[string]{Value: tc.nsm}}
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

// A clearable property keeps omitted, null and a value apart, so a PATCH that
// omits phone never clears it.
func TestClearableKeepsThreeStates(t *testing.T) {
	for _, tc := range []struct {
		body             string
		set, cleared     bool
		value, roundTrip string
	}{
		{`{"email":"a@example.test"}`, false, false, "", `{"email":"a@example.test"}`},
		{`{"phone":null}`, true, true, "", `{"phone":null}`},
		{`{"phone":"+628111111111"}`, true, false, "+628111111111", `{"phone":"+628111111111"}`},
	} {
		var change UpdateUnitProfileRequest
		if err := json.Unmarshal([]byte(tc.body), &change); err != nil {
			t.Fatal(err)
		}
		p := change.Phone
		if p.Set != tc.set || p.Cleared() != tc.cleared || (tc.value != "" && (p.Value == nil || *p.Value != tc.value)) {
			t.Errorf("%s: phone = %+v, want set=%t cleared=%t value=%q", tc.body, p, tc.set, tc.cleared, tc.value)
		}
		got, err := json.Marshal(change)
		if err != nil || string(got) != tc.roundTrip {
			t.Errorf("round trip %s: %s, %v", tc.body, got, err)
		}
	}
}
