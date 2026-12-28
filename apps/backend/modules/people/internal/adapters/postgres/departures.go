package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

type snapshot struct {
	Student domain.Student
	Links   []transferLink
}
type transferLink struct {
	Guardian     value.ID
	Relationship string
	Primary      bool
}

func (w *writer) createOffer(ctx context.Context, student domain.Student, destination, entry value.ID, origin string, now time.Time) error {
	var version int16
	var ciphertext []byte
	err := w.tx.QueryRow(ctx, "SELECT coalesce(nik_key_version,0),nik_ciphertext FROM people.student WHERE id=$1 FOR UPDATE", student.ID).Scan(&version, &ciphertext)
	if err != nil {
		return peopleError("create offer", err)
	}
	if len(ciphertext) > 0 {
		student.NIK, err = w.store.Vault.open(version, ciphertext, nikPurpose(w.unit, student.ID))
		if err != nil {
			return err
		}
	}
	student.Admission = domain.Admission{Kind: domain.AdmissionTransferIn, OriginSchoolName: origin}
	student.NIS = ""
	data := snapshot{Student: student}
	current, err := links(ctx, w.tx, &student.ID, nil, false, value.DayOf(now))
	if err != nil {
		return err
	}
	for _, l := range current {
		data.Links = append(data.Links, transferLink{l.Guardian, l.Relationship, l.Primary})
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return peopleError("create offer", err)
	}
	id := value.NewID()
	sealed, err := w.store.Vault.encrypt(raw, []byte("transfer:"+id.String()))
	if err != nil {
		return err
	}
	_, err = w.tx.Exec(ctx, `INSERT INTO people.transfer_offer(id,destination_unit_id,source_student_id,departure_id,effective_on,snapshot,created_at,expires_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, destination, student.ID, entry, student.StatusSince, sealed, now, now.Add(30*24*time.Hour))
	return peopleError("create offer", err)
}

func (w *writer) reverse(ctx context.Context, student domain.Student, now time.Time) (value.ID, error) {
	var entry value.ID
	if student.Status == domain.StudentActive {
		return entry, application.ErrReinstate
	}
	err := w.tx.QueryRow(ctx, `SELECT id FROM people.student_status_entry WHERE student_id=$1 AND to_status=$2 ORDER BY created_at DESC,id DESC LIMIT 1`, student.ID, student.Status).Scan(&entry)
	if err != nil {
		return entry, peopleError("reverse", err)
	}
	if student.Status == domain.StudentTransferredOut {
		_, err = w.tx.Exec(ctx, `UPDATE people.transfer_offer SET status='cancelled',decided_at=$2,snapshot=NULL,version=version+1 WHERE departure_id=$1 AND status='pending'`, entry, now)
		if err != nil {
			return entry, peopleError("reverse", err)
		}
		var accepted bool
		err = w.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM people.transfer_offer WHERE departure_id=$1 AND status='accepted')", entry).Scan(&accepted)
		if err != nil {
			return entry, peopleError("reverse", err)
		}
		if accepted {
			return entry, application.ErrAccepted
		}
	}
	return entry, w.Admit(ctx, 1, value.DayOf(now))
}

func (s *StudentStore) ChangeEnrollment(ctx context.Context, in application.Departure, now time.Time) (student domain.Student, err error) {
	err = s.write(ctx, func(w *writer) error {
		current, e := w.Get(ctx, in.Student)
		if e != nil {
			return e
		}
		if current.Version != in.Version {
			return domain.ErrVersionMismatch
		}
		student = current
		var reversed *value.ID
		var origin string
		action, event := "people.student.transfer", "transferred_out"
		if in.Reinstate {
			id, e := w.reverse(ctx, current, now)
			if e != nil {
				return e
			}
			reversed = &id
			action, event = "people.student.reinstate", "reinstated"
			student.Status, student.StatusSince = domain.StudentActive, value.DayOf(now)
		} else {
			if _, e := student.TransferOut(in.On); e != nil {
				return e
			}
			if in.Destination != nil {
				if origin, in.School, e = s.Destination(ctx, *in.Destination); e != nil {
					return e
				}
			}
		}
		student.Version = current.Version + 1
		_, e = w.tx.Exec(ctx, `UPDATE people.student SET status=$2,status_since=$3,version=$4 WHERE id=$1`, student.ID, student.Status, student.StatusSince, student.Version)
		if e != nil {
			return peopleError("change enrollment", e)
		}
		entry := value.NewID()
		_, e = w.tx.Exec(ctx, `INSERT INTO people.student_status_entry(id,student_id,event,from_status,to_status,effective_on,destination_unit_id,destination_school_name,destination_npsn,note,reverses_entry_id,recorded_by)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, entry, student.ID, event, current.Status, student.Status, student.StatusSince, in.Destination, text(in.School), text(in.NPSN), text(in.Note), reversed, w.subject)
		if e != nil {
			return peopleError("change enrollment", e)
		}
		if in.Destination != nil {
			if e := w.createOffer(ctx, student, *in.Destination, entry, origin, now); e != nil {
				return e
			}
		}
		if e := w.q.RefreshStudentTotal(ctx); e != nil {
			return e
		}
		if e := w.Audit(ctx, application.AuditEntry{Permission: action, TargetID: student.ID}); e != nil {
			return e
		}
		if in.Reinstate {
			return publishPeople(ctx, w.tx, w.unit, now, "student_status_changed", map[string]any{"studentId": student.ID, "unitId": w.unit, "event": event, "fromStatus": current.Status, "toStatus": student.Status, "effectiveOn": student.StatusSince, "statusEntryId": entry, "reversesEntryId": reversed})
		}
		return w.transferred(ctx, student, entry, "out", in.Destination, nil, now)
	})
	return student, err
}

func (w *writer) transferred(ctx context.Context, student domain.Student, entry value.ID, direction string, unit, other *value.ID, now time.Time) error {
	f, err := w.store.foundations.FoundationOf(ctx, w.unit)
	if err != nil {
		return err
	}
	payload := map[string]any{"studentId": student.ID, "unitId": w.unit, "foundationId": f, "direction": direction, "effectiveOn": student.StatusSince, "statusEntryId": entry}
	if unit != nil {
		payload["counterpartUnitId"] = unit
	}
	if other != nil {
		payload["counterpartStudentId"] = other
	}
	return publishPeople(ctx, w.tx, w.unit, now, "student_transferred", payload)
}
