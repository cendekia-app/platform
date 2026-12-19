package server_test

import (
	"encoding/json"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func TestPatchFields(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		body string
		null bool
		set  bool
	}{
		{"{}", false, false},
		{`{"fixed":null,"clear":null}`, true, true},
		{`{"fixed":false,"clear":false}`, false, true},
	} {
		var fields struct {
			Fixed server.PatchValue[bool] `json:"fixed,omitzero"`
			Clear server.Clearable[bool]  `json:"clear,omitzero"`
		}
		if err := json.Unmarshal([]byte(tc.body), &fields); err != nil {
			t.Fatal(err)
		}
		errs := fields.Fixed.Resolve(nil, huma.NewPathBuffer(nil, 0))
		if (len(errs) != 0) != tc.null || fields.Clear.Cleared() != tc.null || fields.Clear.Set != tc.set {
			t.Errorf("unexpected field state for %s: %+v, %v", tc.body, fields, errs)
		}
		got, err := json.Marshal(fields)
		if err != nil || string(got) != tc.body {
			t.Errorf("round trip %s: got %s, %v", tc.body, got, err)
		}
	}
}
