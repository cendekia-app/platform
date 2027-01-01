//go:build e2e

package live

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func attendanceFixture(api http.Handler, earlier seeder, school school, day value.Date) http.Handler {
	unit, class := school.units[0], school.classes["4A"]
	type past struct {
		Unit, Class value.ID
		Day, Basis  string
		Pupils      []value.ID
	}
	post := func(role, path, body string, status int) (map[string]any, error) {
		_, rec := earlier.request(http.MethodPost, school.accounts[role], unit, path, body)
		if rec.Code != status {
			return nil, fmt.Errorf("historical %s: status %d", role, rec.Code)
		}
		var out map[string]any
		err := json.Unmarshal(rec.Body.Bytes(), &out)
		return out, err
	}
	policy := func(key, setting string, from value.Date) error {
		body := fmt.Sprintf(`{"key":"attendance.%s","value":%s,"effectiveFrom":%q,"reason":"Kalender sekolah"}`, key, setting, from)
		change, err := post("operator", "/setting/policy-changes", body, http.StatusCreated)
		if err != nil {
			return err
		}
		_, err = post("principal", "/setting/policy-changes/"+fmt.Sprint(change["id"])+"/approve", `{}`, http.StatusOK)
		return err
	}
	handle := func(run func(past) error) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var in past
			err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in)
			if err != nil || in.Day != day.String() || in.Unit != unit || in.Class != class {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if err := run(in); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/", api)
	mux.HandleFunc("POST /api/_live/attendance/open-day", handle(func(past) error {
		if err := policy("calendar_confirmed", `{"boolean":true}`, day); err != nil {
			return err
		}
		if err := policy("correction_school_days", `{"integer":1}`, day); err != nil {
			return err
		}
		return policy("correction_school_days", `{"integer":3}`, day.AddDays(1))
	}))
	mux.HandleFunc("POST /api/_live/attendance/withdraw-day", handle(func(past) error {
		return policy("calendar_confirmed", `{"boolean":false}`, day)
	}))
	mux.HandleFunc("POST /api/_live/attendance/register", handle(func(in past) error {
		marks := make([]map[string]any, len(in.Pupils))
		for i, id := range in.Pupils {
			marks[i] = map[string]any{"studentId": id, "status": "hadir", "late": false}
		}
		body, err := json.Marshal(map[string]any{"day": day, "classGroupId": class, "basis": in.Basis, "marks": marks})
		if err != nil {
			return err
		}
		_, err = post("homeroom_teacher", "/attendance/registers", string(body), http.StatusCreated)
		return err
	}))
	return mux
}
