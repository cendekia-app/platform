package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

func (s *StudentStore) openOffer(id value.ID, raw []byte) (snapshot, error) {
	var data snapshot
	plain, err := s.Vault.open(1, raw, "transfer:"+id.String())
	if err != nil {
		return data, peopleError("open offer", err)
	}
	err = json.Unmarshal([]byte(plain), &data)
	return data, peopleError("open offer", err)
}
func (s *StudentStore) Incoming(ctx context.Context, id *value.ID, status, after string, limit int32, now time.Time) (out []application.Offer, next string, err error) {
	c, err := readCursor(after)
	if err != nil {
		return nil, "", err
	}
	var before *time.Time
	if after != "" {
		t, e := time.Parse(time.RFC3339Nano, c.Key)
		if e != nil {
			return nil, "", domain.ErrNotFound
		}
		before = &t
	}
	err = s.inTx(ctx, func(tx pgx.Tx, _ value.ID) error {
		rows, e := tx.Query(ctx, `SELECT id,unit_id,status,effective_on,accepted_student_id,expires_at,created_at,version,snapshot
 FROM people.transfer_offer WHERE destination_unit_id=ANY(tenancy.readable_units()) AND ($1::uuid IS NULL OR id=$1)
 AND ($2='' OR status=$2) AND ($3::timestamptz IS NULL OR (created_at,id)<($3,$4)) ORDER BY created_at DESC,id DESC LIMIT $5`, id, status, before, c.ID, limit+1)
		if e != nil {
			return peopleError("incoming", e)
		}
		defer rows.Close()
		for rows.Next() {
			if len(out) == int(limit) {
				last := out[len(out)-1]
				next = writeCursor(cursor{Key: last.Created.Format(time.RFC3339Nano), ID: last.ID})
				break
			}
			var o application.Offer
			var raw []byte
			if e := rows.Scan(&o.ID, &o.Source, &o.Status, &o.On, &o.Accepted, &o.Expires, &o.Created, &o.Version, &raw); e != nil {
				return peopleError("incoming", e)
			}
			if o.Status == "pending" && now.Before(o.Expires) {
				data, e := s.openOffer(o.ID, raw)
				if e != nil {
					return e
				}
				var count int32
				for range data.Links {
					count++
				}
				o.Name, o.NISN, o.Birth, o.Guardians = data.Student.FullName, data.Student.NISN, data.Student.BirthDate.String(), &count
			}
			out = append(out, o)
		}
		if e := rows.Err(); e != nil {
			return peopleError("incoming", e)
		}
		if id != nil && len(out) == 0 {
			return domain.ErrNotFound
		}
		return nil
	})
	return out, next, err
}
func (s *StudentStore) Decide(ctx context.Context, in application.Decision, now time.Time) (o application.Offer, student domain.Student, err error) {
	err = s.write(ctx, func(w *writer) error {
		request, e := json.Marshal(in)
		if e != nil {
			return peopleError("decide", e)
		}
		if in.Key != "" {
			prior, found, e := w.Replay(ctx, in.Key, request)
			if e != nil || found {
				student = prior
				return e
			}
		}
		raw, e := w.lockOffer(ctx, in.ID, &o, now)
		if e != nil {
			return e
		}
		action := "people.transfer.decline"
		o.Status = "declined"
		if in.Key != "" {
			data, e := s.openOffer(o.ID, raw)
			if e != nil {
				return e
			}
			student, e = w.arrive(ctx, data, o, in, now)
			if e != nil {
				return e
			}
			o.Accepted = &student.ID
			o.Status = "accepted"
			action = "people.transfer.accept"
			if e := w.Remember(ctx, in.Key, request, student); e != nil {
				return e
			}
		} else if in.Version != o.Version {
			return domain.ErrVersionMismatch
		}
		o.Version++
		_, e = w.tx.Exec(ctx, `UPDATE people.transfer_offer SET status=$2,accepted_student_id=$3,decline_reason=$4,version=$5,decided_at=$6,snapshot=NULL WHERE id=$1 AND destination_unit_id=tenancy.current_unit()`, o.ID, o.Status, o.Accepted, text(in.Reason), o.Version, now)
		if e != nil {
			return peopleError("decide", e)
		}
		return w.Audit(ctx, application.AuditEntry{Permission: action, TargetID: o.ID})
	})
	return o, student, err
}

func (w *writer) arrive(ctx context.Context, data snapshot, o application.Offer, in application.Decision, now time.Time) (domain.Student, error) {
	st := data.Student
	source := st.ID
	if in.On.Before(o.On) {
		return domain.Student{}, &domain.ValidationError{Fields: []*domain.FieldError{{Location: "body.effectiveOn", Message: "Tanggal masuk tidak boleh sebelum tanggal pindah"}}}
	}
	if err := w.Admit(ctx, 1, value.DayOf(now)); err != nil {
		return domain.Student{}, err
	}
	st.ID, st.SourceUnit, st.Version, st.CreatedAt = value.NewID(), &o.Source, 1, now
	st.NIS, st.Status, st.StatusSince = in.NIS, domain.StudentActive, in.On
	if st.NIS == "" {
		nis, _, err := w.NextNIS(ctx)
		if err != nil {
			return domain.Student{}, err
		}
		st.NIS = nis
	}
	var nik *application.SealedNIK
	if st.NIK != "" {
		sealed, err := w.store.Vault.Seal(ctx, st.ID, st.NIK)
		if err != nil {
			return domain.Student{}, err
		}
		nik = &sealed
		st.NIK = domain.MaskNIK(st.NIK)
	}
	entry, err := w.Insert(ctx, st, nik, domain.StatusEntry{Event: domain.EventTransferredIn, To: st.Status, EffectiveOn: in.On})
	if err != nil {
		return domain.Student{}, peopleError("arrive", err)
	}
	_, err = w.tx.Exec(ctx, "UPDATE people.student SET source_student_id=$2,source_unit_id=$3 WHERE id=$1", st.ID, source, o.Source)
	if err != nil {
		return domain.Student{}, peopleError("arrive", err)
	}
	for _, l := range data.Links {
		if _, err := editLink(ctx, w.tx, w.unit, application.LinkEdit{Student: st.ID, Guardian: l.Guardian, Primary: &l.Primary, Relationship: l.Relationship}, now, true); err != nil {
			return domain.Student{}, err
		}
	}
	f, err := w.store.foundations.FoundationOf(ctx, w.unit)
	if err != nil {
		return domain.Student{}, err
	}
	if err := publishPeople(ctx, w.tx, w.unit, now, "student_created", map[string]any{"studentId": st.ID, "unitId": w.unit, "foundationId": f, "admission": "transfer_within_foundation", "sourceStudentId": source, "occurredOn": in.On}); err != nil {
		return domain.Student{}, err
	}
	return st, w.transferred(ctx, st, entry, "in", &o.Source, &source, now)
}

func (w *writer) lockOffer(ctx context.Context, id value.ID, o *application.Offer, now time.Time) ([]byte, error) {
	var raw []byte
	e := w.tx.QueryRow(ctx, `SELECT id,unit_id,effective_on,expires_at,created_at,version,snapshot FROM people.transfer_offer
 WHERE destination_unit_id=tenancy.current_unit() AND id=$1 AND status='pending' FOR UPDATE`, id).Scan(&o.ID, &o.Source, &o.On, &o.Expires, &o.Created, &o.Version, &raw)
	if errors.Is(e, pgx.ErrNoRows) {
		var exists bool
		if e := w.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM people.transfer_offer WHERE destination_unit_id=tenancy.current_unit() AND id=$1)", id).Scan(&exists); e != nil {
			return nil, peopleError("decide", e)
		}
		if !exists {
			return nil, domain.ErrNotFound
		}
		return nil, application.ErrPending
	}
	if e != nil {
		return nil, peopleError("decide", e)
	}
	if !now.Before(o.Expires) {
		return nil, application.ErrPending
	}
	return raw, nil
}
