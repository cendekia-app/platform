package application

import (
	"context"
	"errors"
	"regexp"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

const readStaffFile = "hr.credential.read"

type Vault interface {
	SealText(context.Context, string, value.ID, string) ([]byte, int16, error)
	OpenText(context.Context, string, value.ID, []byte, int16) (string, error)
}

type ChartRow struct {
	Colleague
	SuperiorID value.ID
}

func (s *Service) Chart(ctx context.Context, on value.Date) ([]ChartRow, error) {
	if _, err := s.School.Caller(ctx, readEmployees); err != nil {
		return nil, err
	}
	staff, err := s.School.Colleagues(ctx, on)
	if err != nil {
		return nil, err
	}
	active := map[value.ID]bool{}
	ids := make([]value.ID, len(staff))
	for i, p := range staff {
		active[p.ID] = true
		ids[i] = p.ID
	}
	reports := map[value.ID]value.ID{}
	err = s.Store.Files(ctx, false, func(tx Files) error {
		rows, e := tx.Credentials(ctx, value.ID{}, value.ID{})
		for _, r := range rows {
			if r.Active(on) && active[r.SuperiorID] {
				reports[r.Staff] = r.SuperiorID
			}
		}
		return e
	})
	if err != nil {
		return nil, err
	}
	out := make([]ChartRow, len(staff))
	for i, p := range staff {
		out[i] = ChartRow{p, reports[p.ID]}
	}
	return out, s.School.Seen(ctx, "getStaffChart", "hr.credential", ids)
}

type CredentialFile struct {
	Employment d.Employment
	Items      []d.Credential
	Names      map[value.ID]string
}

func (s *Service) Credentials(ctx context.Context, staff value.ID) (CredentialFile, error) {
	var out CredentialFile
	me, err := s.School.Caller(ctx, readStaffFile)
	if err != nil {
		return out, err
	}
	if staff == (value.ID{}) {
		staff = me.Staff
	}
	if staff == (value.ID{}) {
		return out, d.ErrNoStaff
	}
	if !me.All && staff != me.Staff {
		return out, d.ErrNotFound
	}
	if _, err = s.colleague(ctx, me, staff); err != nil {
		return out, err
	}
	err = s.Store.Files(ctx, false, func(tx Files) error {
		e, err := employmentOf(ctx, tx, staff)
		if err != nil {
			return err
		}
		out.Employment = e
		out.Items, err = tx.Credentials(ctx, staff, value.ID{})
		return err
	})
	if err != nil {
		return out, err
	}
	var ids []value.ID
	for _, r := range out.Items {
		if r.Kind == d.Superior {
			ids = append(ids, r.SuperiorID)
		}
	}
	if len(ids) > 0 {
		out.Names, err = s.School.StaffNames(ctx, ids)
		if err != nil {
			return out, err
		}
	}
	return out, s.School.Seen(ctx, "getStaffCredentials", "hr.credential", []value.ID{staff})
}

func (s *Service) Number(ctx context.Context, id value.ID) (string, error) {
	me, err := s.School.Caller(ctx, readStaffFile)
	if err != nil {
		return "", err
	}
	if id == (value.ID{}) {
		return "", d.ErrNotFound
	}
	var r d.Credential
	err = s.Store.Files(ctx, false, func(tx Files) error {
		rows, err := tx.Credentials(ctx, value.ID{}, id)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0].Kind == d.Superior || (!me.All && rows[0].Staff != me.Staff) {
			return d.ErrNotFound
		}
		r = rows[0]
		return nil
	})
	if err != nil {
		return "", err
	}
	if s.Vault == nil {
		return "", d.ErrUnavailable
	}
	if err = s.School.Seen(ctx, "readStaffNumber", "hr.credential", []value.ID{id}); err != nil {
		return "", err
	}
	return s.Vault.OpenText(ctx, "hr.bpjs."+r.Kind, id, r.Sealed, r.KeyVersion)
}

var membership = regexp.MustCompile("^[A-Za-z0-9]{5,32}$")

func (s *Service) SaveCredential(ctx context.Context, c d.Credential, number string) (d.Credential, error) {
	me, err := s.School.Caller(ctx, writeEmployees)
	if err != nil {
		return c, err
	}
	if _, err = s.colleague(ctx, me, c.Staff); err != nil {
		return c, err
	}
	gone, err := s.superiorLeft(ctx, me, c, number)
	if err != nil {
		return c, err
	}
	err = s.Store.Files(ctx, true, func(tx Files) error {
		// All reporting lines in the school must serialize, even for different staff.
		lock := c.Staff
		if c.Kind == d.Superior {
			lock = value.ID{}
		}
		if err := tx.Hold(ctx, lock); err != nil {
			return err
		}
		rows, err := tx.Credentials(ctx, lock, value.ID{})
		if err != nil {
			return err
		}
		if gone && !slices.ContainsFunc(rows, c.SameLine) {
			return d.ErrNotFound
		}
		if err := s.prepareCredential(ctx, &c, rows, number); err != nil {
			return err
		}
		c.Version++
		if err := tx.SaveCredential(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "hr.credential.update", Target: "hr.credential", ID: c.ID, Fields: map[string]any{"kind": c.Kind}})
	})
	return c, err
}

// superiorLeft checks what the record holds and reports whether its superior no longer works here,
// which only an existing line may keep.
func (s *Service) superiorLeft(ctx context.Context, me Person, c d.Credential, number string) (bool, error) {
	if c.Kind != d.Superior {
		if c.SuperiorID != (value.ID{}) || (c.Kind != "health" && c.Kind != "employment") {
			return false, &d.FieldError{Field: "kind", Message: "Pilih jenis kepesertaan tanpa atasan"}
		}
		return false, nil
	}
	if number != "" || c.SuperiorID == (value.ID{}) {
		return false, &d.FieldError{Field: "superiorId", Message: "Pilih atasan tanpa nomor BPJS"}
	}
	_, err := s.colleague(ctx, me, c.SuperiorID)
	if errors.Is(err, d.ErrNotFound) {
		return true, nil
	}
	return false, err
}

func (s *Service) prepareCredential(ctx context.Context, c *d.Credential, rows []d.Credential, number string) error {
	version := int32(1)
	c.ID = value.NewID()
	for _, old := range rows {
		if old.Staff == c.Staff && old.Kind == c.Kind && old.StartsOn == c.StartsOn {
			c.ID, version = old.ID, old.Version
			c.Sealed, c.KeyVersion, c.LastFour = old.Sealed, old.KeyVersion, old.LastFour
		}
	}
	if err := atVersion(version, c.Version); err != nil {
		return err
	}
	if err := c.Check(rows); err != nil {
		return err
	}
	if c.Kind != d.Superior && (number != "" || len(c.Sealed) == 0) {
		if !membership.MatchString(number) {
			return &d.FieldError{Field: "number", Message: "Masukkan 5 sampai 32 huruf atau angka"}
		}
		if s.Vault == nil {
			return d.ErrUnavailable
		}
		var err error
		c.Sealed, c.KeyVersion, err = s.Vault.SealText(ctx, "hr.bpjs."+c.Kind, c.ID, number)
		if err != nil {
			return err
		}
		c.LastFour = number[len(number)-4:]
	}
	return nil
}
