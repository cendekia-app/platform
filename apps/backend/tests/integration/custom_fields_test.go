//go:build integration

package integration

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const uniformSize = `{"entity":"student","key":"ukuran_seragam","label":"Ukuran seragam","type":"choice","required":true,"options":[{"value":"s","label":"S"},{"value":"m","label":"M"},{"value":"l","label":"L"}]}`

func (w biodataWorld) addField(body string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(w.operator, "POST", "/setting/custom-fields", body, "Idempotency-Key", value.NewID().String())
}

// copyOf reads one table of the school's own copy as the application would write it.
func (w biodataWorld) copyOf(name string) (out [][]any) {
	w.t.Helper()
	ctx := tenancy.With(w.t.Context(), tenancy.Scope{Unit: w.unit, Subject: "principal", Write: true})
	for _, set := range newCopyParts(w.t, w.db.AppURL).Datasets {
		if set.Name != name {
			continue
		}
		pool, err := pgxpool.New(ctx, w.db.AppURL)
		if err != nil {
			w.t.Fatal(err)
		}
		defer pool.Close()
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if err := db.ScopeTx(ctx, tx); err != nil {
				return err
			}
			return set.Read(ctx, tx, func([]string) error { return nil }, func(row []any) error {
				out = append(out, slices.Clone(row))
				return nil
			})
		}); err != nil {
			w.t.Fatal(err)
		}
	}
	return out
}

func customAnswers(pairs ...string) string {
	return strings.Replace(answers(pairs...), `"answers"`, `"customFields"`, 1)
}

// AC-012 to AC-014 of 0010: a field appears, checks its answers, changes without breaking them, and leaves the form with its values kept.
func TestCustomFieldsOnAStudent(t *testing.T) {
	t.Parallel()
	w := newBiodataWorld(t)
	path := biodataPath(w.students["a1"], "/custom-fields")
	if got := w.must(w.call(w.operator, "GET", path, ""), 200); len(rows(got, "fields")) != 0 || number(got, "version") != 1 {
		t.Fatalf("a school without added fields sees %v", got)
	}
	key := value.NewID().String()
	size := w.must(w.call(w.operator, "POST", "/setting/custom-fields", uniformSize, "Idempotency-Key", key), 201)
	if again := w.must(w.call(w.operator, "POST", "/setting/custom-fields", uniformSize, "Idempotency-Key", key), 201); again["id"] != size["id"] {
		t.Errorf("a retry made another field: %v", again)
	}
	w.refused(w.addField(uniformSize), 409, "field-key-taken")
	w.must(w.addField(`{"entity":"student","key":"nomor_loker","label":"Nomor loker","type":"text","maxLength":10,"position":1}`), 201)

	for name, body := range map[string]string{"required": customAnswers("nomor_loker", "12"), "choice": customAnswers("ukuran_seragam", "xl"), "unknown": customAnswers("ukuran_seragam", "m", "nope", "1"), "length": customAnswers("ukuran_seragam", "m", "nomor_loker", "12345678901")} {
		if rec := w.save(w.operator, path, body, "1"); rec.Code != 422 || !strings.Contains(rec.Body.String(), "body.customFields") {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	saved := w.must(w.save(w.operator, path, customAnswers("ukuran_seragam", "m", "nomor_loker", "Biru 7"), "1"), 200)
	if number(saved, "version") != 2 || answerOf(saved, "nomor_loker") != "Biru 7" || lineOf(rows(saved, "fields"), "key", "ukuran_seragam")["required"] != true {
		t.Errorf("saved %v", saved)
	}
	w.refused(w.save(w.operator, path, customAnswers("ukuran_seragam", "s"), "1"), 412, "version-conflict")

	field := fmt.Sprintf("/setting/custom-fields/%v", size["id"])
	edit := func(body, version string) *httptest.ResponseRecorder {
		return w.call(w.operator, "PATCH", field, body, "If-Match", `"`+version+`"`)
	}
	w.refused(edit(`{"options":[{"value":"s","label":"S"},{"value":"l","label":"L"}]}`, "1"), 422, "field-change-not-allowed")
	for _, body := range []string{`{"type":"text"}`, `{"key":"ukuran"}`} {
		if rec := edit(body, "1"); rec.Code != 422 {
			t.Errorf("%s: %d", body, rec.Code)
		}
	}
	changed := w.must(edit(`{"label":"Seragam","options":[{"value":"s","label":"S"},{"value":"m","label":"Sedang"},{"value":"l","label":"L"},{"value":"xl","label":"XL"}]}`, "1"), 200)
	if number(changed, "version") != 2 || changed["label"] != "Seragam" {
		t.Errorf("changed %v", changed)
	}
	w.refused(edit(`{"label":"Lain"}`, "1"), 412, "version-mismatch")

	w.must(w.call(w.operator, "POST", field+"/archive", ""), 200)
	w.refused(w.call(w.operator, "POST", field+"/archive", ""), 409, "already-archived")
	w.refused(w.addField(uniformSize), 409, "field-key-taken")
	left := w.must(w.call(w.operator, "GET", path, ""), 200)
	if lineOf(rows(left, "fields"), "key", "nomor_loker") == nil || len(rows(left, "fields")) != 1 || strings.Contains(fmt.Sprint(left), "ukuran_seragam") {
		t.Errorf("an archived field is still in the form: %v", left)
	}
	w.must(w.save(w.operator, path, customAnswers("nomor_loker", "Merah 1"), "2"), 200)
	if text := fmt.Sprint(w.copyOf("isi-kolom-tambahan")); !strings.Contains(text, "Seragam: Sedang") || !strings.Contains(text, "Nomor loker: Merah 1") {
		t.Errorf("the school's own copy lost an archived answer: %s", text)
	}

	// The homeroom teacher reads their own class and changes nothing; no trace names an answer.
	homeroom := w.subjects["homeroom_a"]
	w.must(w.call(homeroom, "GET", path, ""), 200)
	w.refused(w.save(homeroom, path, customAnswers("nomor_loker", "9"), "3"), 403, "forbidden")
	w.refused(w.call(homeroom, "POST", "/setting/custom-fields", uniformSize, "Idempotency-Key", key), 403, "forbidden")
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE changes::text ~ 'Biru 7|Merah 1'`); n != 0 {
		t.Error("the audit names an answer")
	}
	if n := w.count(`SELECT count(*) FROM audit.entry WHERE unit_id=$1 AND action IN ('setting.custom_field.create','setting.custom_field.update')`, w.unit); n != 4 {
		t.Errorf("%d audit entries about fields, want 4", n)
	}
	w.exec(`UPDATE people.student SET status='withdrawn' WHERE id=$1`, w.students["a1"])
	w.refused(w.save(w.operator, path, customAnswers("nomor_loker", "2"), "3"), 409, "student-read-only")
}

// AC-012 of 0010: at most 30 fields in use. BR-006: each kind of record has keys of its own.
func TestCustomFieldLimit(t *testing.T) {
	t.Parallel()
	w := newBiodataWorld(t)
	var last map[string]any
	for n := range 30 {
		last = w.must(w.addField(fmt.Sprintf(`{"entity":"staff","key":"kolom_%d","label":"Kolom %d","type":"boolean","position":%d}`, n, n, n)), 201)
	}
	one := `{"entity":"staff","key":"lebih","label":"Lebih","type":"date"}`
	w.refused(w.addField(one), 422, "field-limit-reached")
	w.must(w.addField(strings.Replace(one, "staff", "guardian", 1)), 201)
	w.must(w.call(w.operator, "POST", fmt.Sprintf("/setting/custom-fields/%v/archive", last["id"]), ""), 200)
	w.must(w.addField(one), 201)

	seen, cursor := 0, ""
	for {
		page := w.must(w.call(w.operator, "GET", "/setting/custom-fields?entity=staff&active=true&limit=20"+cursor, ""), 200)
		seen += len(rows(page, "items"))
		next, more := page["nextCursor"].(string)
		if !more {
			break
		}
		cursor = "&cursor=" + next
	}
	if seen != 30 {
		t.Errorf("pages hold %d fields, want 30", seen)
	}
}

// Another unit knows neither the fields nor the answers, whatever ID it has.
func TestCustomFieldsStayInTheirUnit(t *testing.T) {
	t.Parallel()
	w := newBiodataWorld(t)
	path := biodataPath(w.students["a1"], "/custom-fields")
	field := w.must(w.addField(uniformSize), 201)
	w.must(w.save(w.operator, path, customAnswers("ukuran_seragam", "m"), "1"), 200)
	other := w.otherUnit()
	at := func(method, path, body string, headers ...string) *httptest.ResponseRecorder {
		return w.call(w.operator, method, path, body, append(headers, tenancy.Header, other.String())...)
	}
	w.refused(at("GET", path, ""), 404, "not-found")
	w.refused(at("PUT", path, `{"customFields":[]}`, "If-Match", `"2"`), 404, "not-found")
	id := fmt.Sprintf("/setting/custom-fields/%v", field["id"])
	w.refused(at("PATCH", id, `{"label":"Lain"}`, "If-Match", `"1"`), 404, "not-found")
	w.refused(at("POST", id+"/archive", ""), 404, "not-found")
	if got := w.must(at("GET", "/setting/custom-fields?entity=student", ""), 200); len(rows(got, "items")) != 0 {
		t.Errorf("another unit reads %v", got)
	}
}
