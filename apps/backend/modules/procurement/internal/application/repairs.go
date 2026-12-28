package application

import (
	"bytes"
	"context"
	"errors"
	"image/jpeg"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

func (c Command) repair(ctx context.Context, tx Session, by Caller, r Record) (Record, error) {
	switch x := c.Body.(type) {
	case d.RepairReport:
		j, err := d.Report(x.Place, x.Issue, by.Staff, by.Today)
		if err != nil {
			return r, err
		}
		j.Danger = x.Danger
		j.HasPhoto = len(x.Photo) > 0
		r.Job = j
		if j.HasPhoto {
			r.Photo, err = sanitizePhoto(x.Photo)
		}
		return r, err
	case d.MaintenancePlan:
		j, err := d.Report(x.Place, x.Issue, by.Staff, by.Today)
		if err != nil {
			return r, err
		}
		j.Planned = true
		r.Job = j
		return r, j.Assign(d.RepairAssignment{WorkerID: x.WorkerID, Due: x.Due}, by.Today)
	case d.RepairAssignment:
		return r, r.Job.Assign(x, by.Today)
	case d.RepairCompletion:
		if err := r.Job.Finish(x, by.Today); err != nil {
			return r, err
		}
		photo, err := sanitizePhoto(x.Photo)
		r.Photo = photo
		return r, err
	case d.PurchaseRequest:
		return r, requestParts(ctx, tx, r.Job, by, x)
	}
	return r, d.ErrInvalid
}

func requestParts(ctx context.Context, tx Session, j *d.RepairJob, by Caller, x d.PurchaseRequest) error {
	if j.Closed != nil || j.PurchaseID != nil {
		return d.ErrState
	}
	p, err := (Command{Action: RequestPurchase, Body: x}).apply(ctx, tx, by)
	if err != nil {
		return err
	}
	j.PurchaseID = &p.ID
	// The parent command owns retries. The nested purchase has no independently replayable request.
	if err = tx.Append(ctx, Revision{Record: p, Kind: Purchase, By: by, Action: RequestPurchase, Key: "parts:" + p.ID.String(), Digest: p.ID[:]}); err != nil {
		return err
	}
	return tx.Audit(ctx, RequestPurchase, Purchase, p.ProcurementSaved)
}

func sanitizePhoto(data []byte) ([]byte, error) {
	const limit = 512 << 10
	if len(data) > limit {
		return nil, d.ErrPhoto
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 1600 || cfg.Height > 1600 || cfg.Width == 0 || cfg.Height == 0 {
		return nil, d.ErrPhoto
	}
	im, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, d.ErrPhoto
	}
	var out bytes.Buffer
	if jpeg.Encode(&out, im, nil) != nil || out.Len() > limit {
		return nil, d.ErrPhoto
	}
	return out.Bytes(), nil
}

func (s Service) Repairs(ctx context.Context, cursor *value.ID) (d.RepairRegister, error) {
	var out d.RepairRegister
	by, err := s.School.Caller(ctx, ListRepairs, false)
	if err != nil {
		return out, err
	}
	out.Today = by.Today
	staff, err := s.School.Staff(ctx, by.Today)
	if err != nil {
		return out, err
	}
	names := map[value.ID]string{}
	for _, person := range staff {
		names[person.ID] = person.Name
	}
	out.Staff = []d.ProcurementStaff{}
	var owner *value.ID
	if !by.All {
		owner = &by.Staff
	} else if _, err = s.School.Caller(ctx, AssignRepair, false); err == nil {
		out.Staff = staff
	} else if !errors.Is(err, d.ErrForbidden) {
		return out, err
	}
	var ids []value.ID
	err = s.Store.Within(ctx, false, func(tx Session) error {
		rows, err := tx.Jobs(ctx, cursor, owner)
		if err != nil {
			return err
		}
		out.Items = []d.RepairJob{}
		for _, j := range rows {
			if len(out.Items) == 50 {
				out.NextCursor = &out.Items[49].ID
				break
			}
			j.Reporter.Name = names[j.Reporter.ID]
			if j.Assignment != nil {
				j.Worker = names[j.Assignment.WorkerID]
			}
			out.Items = append(out.Items, j)
			ids = append(ids, j.ID)
		}
		return nil
	})
	if err == nil {
		err = s.School.Seen(ctx, "listRepairs", Repair, ids)
	}
	return out, err
}

func (s Service) Photos(ctx context.Context, id value.ID) (d.RepairPhotos, error) {
	var out d.RepairPhotos
	by, err := s.School.Caller(ctx, RepairPhotos, false)
	if err != nil {
		return out, err
	}
	var owner *value.ID
	if !by.All {
		owner = &by.Staff
	}
	err = s.Store.Within(ctx, false, func(tx Session) error {
		photos, err := tx.Photos(ctx, id, owner)
		out = photos
		return err
	})
	if err == nil {
		err = s.School.Seen(ctx, "repairPhotos", Repair, []value.ID{id})
	}
	return out, err
}
