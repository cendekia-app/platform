package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
)

type credentialSchool struct {
	School
	me Person
}

func (s credentialSchool) Caller(context.Context, string) (Person, error) { return s.me, nil }

func (credentialSchool) Seen(context.Context, string, string, []value.ID) error {
	return d.ErrUnavailable
}

type credentialStore struct {
	Store
	row d.Credential
}

type credentialFiles struct {
	Files
	row d.Credential
}

func (s credentialStore) Files(_ context.Context, _ bool, fn func(Files) error) error {
	return fn(credentialFiles{row: s.row})
}

func (f credentialFiles) Credentials(context.Context, value.ID, value.ID) ([]d.Credential, error) {
	return []d.Credential{f.row}, nil
}

type unopenedVault struct{ Vault }

func TestNumberRequiresReadAudit(t *testing.T) {
	t.Parallel()
	var me Person
	me.Staff = value.NewID()
	row := d.Credential{ID: value.NewID(), Staff: me.Staff, Kind: "health"}
	s := Service{School: credentialSchool{me: me}, Store: credentialStore{row: row}, Vault: unopenedVault{}}
	if n, err := s.Number(t.Context(), row.ID); n != "" || !errors.Is(err, d.ErrUnavailable) {
		t.Error("a failed read audit must prevent opening the number")
	}
}
