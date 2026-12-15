package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

type fakeConsoleRepo struct {
	foundations  map[value.ID]domain.Foundation
	institutions map[value.ID]domain.Institution
	units        map[value.ID]domain.Unit
}

func newFakeConsoleRepo() *fakeConsoleRepo {
	return &fakeConsoleRepo{
		foundations:  make(map[value.ID]domain.Foundation),
		institutions: make(map[value.ID]domain.Institution),
		units:        make(map[value.ID]domain.Unit),
	}
}

func (f *fakeConsoleRepo) EnsureFoundation(_ context.Context, in domain.Foundation) (domain.Foundation, bool, error) {
	if got, ok := f.foundations[in.ID]; ok {
		return got, false, nil
	}
	f.foundations[in.ID] = in
	return in, true, nil
}

func (f *fakeConsoleRepo) EnsureInstitution(_ context.Context, in domain.Institution) (domain.Institution, bool, error) {
	if _, ok := f.foundations[in.FoundationID]; !ok {
		return domain.Institution{}, false, errors.New("missing foundation")
	}
	if got, ok := f.institutions[in.ID]; ok {
		return got, false, nil
	}
	f.institutions[in.ID] = in
	return in, true, nil
}

func (f *fakeConsoleRepo) EnsureUnit(_ context.Context, in domain.Unit) (domain.Unit, bool, error) {
	if _, ok := f.institutions[in.InstitutionID]; !ok {
		return domain.Unit{}, false, errors.New("missing institution")
	}
	if got, ok := f.units[in.ID]; ok {
		return got, false, nil
	}
	f.units[in.ID] = in
	return in, true, nil
}

func TestEnsureTreeIdempotentAndValidated(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	repo := newFakeConsoleRepo()
	c := application.NewConsole(repo)

	fID, iID, uID := value.NewID(), value.NewID(), value.NewID()

	if _, _, err := c.EnsureFoundation(ctx, uuid.Nil, "Yayasan"); !errors.Is(err, domain.ErrInvalidID) {
		t.Fatalf("nil foundation id: got %v, want ErrInvalidID", err)
	}
	if _, _, err := c.EnsureFoundation(ctx, fID, "   "); !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("blank foundation name: got %v, want ErrInvalidName", err)
	}
	if _, _, err := c.EnsureUnit(ctx, domain.Unit{ID: uID, InstitutionID: iID, Name: "SD", Level: "invalid"}); !errors.Is(err, domain.ErrInvalidLevel) {
		t.Fatalf("invalid unit level: got %v, want ErrInvalidLevel", err)
	}
	if _, _, err := c.EnsureUnit(ctx, domain.Unit{ID: uID, InstitutionID: iID, Name: "SD", Level: "sd", NPSN: "bad"}); !errors.Is(err, domain.ErrInvalidNPSN) {
		t.Fatalf("invalid unit NPSN: got %v, want ErrInvalidNPSN", err)
	}

	gotF, created, err := c.EnsureFoundation(ctx, fID, "Yayasan Bina Bangsa")
	if err != nil || !created || gotF.Name != "Yayasan Bina Bangsa" {
		t.Fatalf("first EnsureFoundation: (%+v, %t, %v)", gotF, created, err)
	}
	_, created, err = c.EnsureFoundation(ctx, fID, "Yayasan Bina Bangsa")
	if err != nil || created {
		t.Fatalf("second EnsureFoundation: created=%t err=%v, want false/nil", created, err)
	}

	if _, created, err := c.EnsureInstitution(ctx, iID, fID, "Yayasan Bina Bangsa"); err != nil || !created {
		t.Fatalf("first EnsureInstitution: created=%t err=%v", created, err)
	}
	if _, created, err := c.EnsureInstitution(ctx, iID, fID, "Yayasan Bina Bangsa"); err != nil || created {
		t.Fatalf("second EnsureInstitution: created=%t err=%v", created, err)
	}

	uIn := domain.Unit{ID: uID, InstitutionID: iID, Name: "SD Bina Bangsa", Level: "sd"}
	if _, created, err := c.EnsureUnit(ctx, uIn); err != nil || !created {
		t.Fatalf("first EnsureUnit: created=%t err=%v", created, err)
	}
	if _, created, err := c.EnsureUnit(ctx, uIn); err != nil || created {
		t.Fatalf("second EnsureUnit: created=%t err=%v", created, err)
	}
}
