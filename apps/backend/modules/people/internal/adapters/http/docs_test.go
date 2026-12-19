package http

import (
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

// validator checks a value against one documented response schema.
func validator(t *testing.T, id, status, media string) func(v any) bool {
	t.Helper()
	_, api := humatest.New(t)
	RegisterContracts(app.Contracts{Global: api, Unit: api})
	doc := api.OpenAPI()
	op := operation(doc, id)
	if op == nil {
		t.Fatalf("%s is not registered", id)
	}
	schema := op.Responses[status].Content[media].Schema
	return func(v any) bool {
		res := &huma.ValidateResult{}
		huma.Validate(doc.Components.Schemas, schema, huma.NewPathBuffer([]byte{}, 0), huma.ModeReadFromServer, v, res)
		return len(res.Errors) == 0
	}
}

// TestPossibleDuplicateNeedsCandidates: createStudent's 422 accepts a possible
// duplicate only with its candidate IDs, and still accepts other problems.
func TestPossibleDuplicateNeedsCandidates(t *testing.T) {
	t.Parallel()
	valid := validator(t, "createStudent", "422", "application/problem+json")
	duplicate := map[string]any{"type": possibleDuplicate, "title": "Mungkin data ganda", "status": 422}
	if valid(duplicate) {
		t.Error("a possible duplicate without candidateIds must not validate")
	}
	duplicate["candidateIds"] = []any{"0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a71"}
	if !valid(duplicate) {
		t.Error("a possible duplicate with one candidate must validate")
	}
	for _, typ := range []string{"about:blank", "https://cendekia.app/problems/student-quota-exceeded"} {
		if !valid(map[string]any{"type": typ, "title": "Data belum sesuai", "status": 422}) {
			t.Errorf("a %s problem must validate", typ)
		}
	}
}

// TestTransferListHidesBirthDate: only the offer itself shows the birth date.
func TestTransferListHidesBirthDate(t *testing.T) {
	t.Parallel()
	offer := func(birthDate bool) map[string]any {
		o := map[string]any{
			"id": "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a72", "sourceUnitId": "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a73",
			"status": "pending", "effectiveOn": "2027-07-12", "studentName": "Siswa Contoh",
			"expiresAt": "2027-07-19T00:00:00Z", "createdAt": "2027-07-12T00:00:00Z", "version": 1,
		}
		if birthDate {
			o["studentBirthDate"] = "2015-03-02"
		}
		return o
	}
	page := validator(t, "listIncomingTransfers", "200", "application/json")
	if !page(map[string]any{"items": []any{offer(false)}}) {
		t.Error("a list item without the birth date must validate")
	}
	if page(map[string]any{"items": []any{offer(true)}}) {
		t.Error("a list item with the birth date must not validate")
	}
	if detail := validator(t, "getIncomingTransfer", "200", "application/json"); !detail(offer(true)) {
		t.Error("the offer itself must show the birth date")
	}
}

// TestOriginSchoolName: the decoder and the published pattern share one rule,
// so blank names fail both and ordinary names pass both.
func TestOriginSchoolName(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]bool{
		"SD Contoh":     true,
		"MI Al-Ma’arif": true,
		"　SD Contoh":    true,
		"":              false,
		"   ":           false,
		"\u0085":        false,
		" ":             false,
		"　":             false,
		"   ":           false,
		"SD\x01":        false,
	} {
		a := Admission{Kind: "transfer_in", OriginSchoolName: server.PatchValue[string]{Value: &name}}
		if got := len(a.Resolve(nil, huma.NewPathBuffer([]byte("body.admission"), 0))) == 0; got != want {
			t.Errorf("Resolve(%q) accepts %v, want %v", name, got, want)
		}
		if got := schoolName.MatchString(name); got != want {
			t.Errorf("pattern on %q accepts %v, want %v", name, got, want)
		}
	}
	fresh := Admission{Kind: "new"}
	if errs := fresh.Resolve(nil, huma.NewPathBuffer([]byte("body.admission"), 0)); len(errs) != 0 {
		t.Errorf("a new admission needs no origin school: %v", errs)
	}
}
