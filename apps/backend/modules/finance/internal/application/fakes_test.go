package application_test

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

// memStore is an in-memory application.SavingsRepository for unit tests.
type memStore struct {
	accounts map[value.ID]*domain.Account
	keys     map[string]value.ID
}

func newMemStore(accounts ...domain.Account) *memStore {
	s := &memStore{accounts: map[value.ID]*domain.Account{}, keys: map[string]value.ID{}}
	for i := range accounts {
		s.accounts[accounts[i].ID] = &accounts[i]
	}
	return s
}

func (s *memStore) Account(_ context.Context, id value.ID) (domain.Account, error) {
	a, ok := s.accounts[id]
	if !ok {
		return domain.Account{}, domain.ErrAccountNotFound
	}
	return *a, nil
}

func (s *memStore) EnsureAccounts(_ context.Context, accounts []domain.Account) (int, error) {
	created := 0
	for _, a := range accounts {
		if _, ok := s.accounts[a.ID]; ok {
			continue
		}
		dup := false
		for _, existing := range s.accounts {
			if existing.StudentID == a.StudentID {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		copyAcc := a
		s.accounts[a.ID] = &copyAcc
		created++
	}
	return created, nil
}

func (s *memStore) RecordDeposit(_ context.Context, d domain.CollectiveDeposit) (value.ID, bool, error) {
	if b, ok := s.keys[d.Key]; ok {
		return b, true, nil
	}
	for _, l := range d.Lines {
		if _, ok := s.accounts[l.AccountID]; !ok {
			return value.ID{}, false, domain.ErrAccountNotFound
		}
	}
	for _, l := range d.Lines {
		s.accounts[l.AccountID].Balance += l.Amount
	}
	b := value.NewID()
	s.keys[d.Key] = b
	return b, false, nil
}
