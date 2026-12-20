package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// memory is an in-memory StudentStore. Write works on a copy and keeps it only
// when fn succeeds, like a rolled-back transaction.
type memory struct {
	mu   sync.Mutex
	data state
	// nisOn turns on the people.nis_auto_number setting; nextNIS is the next number.
	nisOn   bool
	nextNIS int
}

type state struct {
	students map[value.ID]domain.Student
	niks     map[value.ID]*SealedNIK
	entries  map[value.ID][]domain.StatusEntry
	keys     map[string]idem
	events   []event.Event
	audit    []AuditEntry
}

type idem struct {
	request []byte
	created value.ID
}

func newMemory() *memory {
	return &memory{data: state{
		students: map[value.ID]domain.Student{}, niks: map[value.ID]*SealedNIK{},
		entries: map[value.ID][]domain.StatusEntry{}, keys: map[string]idem{},
	}}
}

func (s state) clone() state {
	c := s
	c.students, c.niks, c.keys = maps.Clone(s.students), maps.Clone(s.niks), maps.Clone(s.keys)
	c.entries = map[value.ID][]domain.StatusEntry{}
	for k, v := range s.entries {
		c.entries[k] = slices.Clone(v)
	}
	c.events, c.audit = slices.Clone(s.events), slices.Clone(s.audit)
	return c
}

func (m *memory) Get(_ context.Context, id value.ID) (domain.Student, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.data.get(id)
}

func (s state) get(id value.ID) (domain.Student, error) {
	st, ok := s.students[id]
	if !ok {
		return domain.Student{}, domain.ErrNotFound
	}
	if st.NIK != "" {
		st.NIK = domain.MaskNIK(st.NIK) // the real store reads it masked
	}
	return st, nil
}

func (m *memory) Search(_ context.Context, q, _ string, limit int32) ([]domain.Student, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Student
	for _, s := range m.data.students {
		if strings.Contains(s.NameKey, q) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b domain.Student) int { return strings.Compare(a.NameKey, b.NameKey) })
	return out[:min(len(out), int(limit))], "", nil
}

func (m *memory) Write(_ context.Context, fn func(StudentWriter) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := &writer{m: m, s: m.data.clone()}
	if err := fn(w); err != nil {
		return err
	}
	m.data = w.s
	return nil
}

type writer struct {
	m *memory
	s state
}

func (w *writer) Get(_ context.Context, id value.ID) (domain.Student, error) { return w.s.get(id) }

func (w *writer) NIKDigest(_ context.Context, id value.ID) ([]byte, error) {
	if nik := w.s.niks[id]; nik != nil {
		return nik.Digest, nil
	}
	return nil, nil
}

func (w *writer) DuplicateCandidates(_ context.Context, key string, birth domain.Day) ([]value.ID, error) {
	var out []value.ID
	for id, s := range w.s.students {
		if s.NameKey == key && s.BirthDate == birth {
			out = append(out, id)
		}
	}
	return out, nil
}

func (w *writer) NextNIS(context.Context) (string, bool, error) {
	if !w.m.nisOn {
		return "", false, nil
	}
	w.m.nextNIS++
	return fmt.Sprintf("2027-%04d", w.m.nextNIS), true, nil
}

func (w *writer) taken(s domain.Student) error {
	for id, o := range w.s.students {
		switch {
		case id == s.ID:
		case s.NISN != "" && o.NISN == s.NISN:
			return domain.ErrDuplicateNISN
		case s.NIS != "" && o.NIS == s.NIS:
			return domain.ErrDuplicateNIS
		}
	}
	return nil
}

func (w *writer) Insert(_ context.Context, s domain.Student, nik *SealedNIK, first domain.StatusEntry) (value.ID, error) {
	if err := w.taken(s); err != nil {
		return value.ID{}, err
	}
	w.s.students[s.ID], w.s.niks[s.ID] = s, nik
	w.s.entries[s.ID] = append(w.s.entries[s.ID], first)
	return value.NewID(), nil
}

func (w *writer) Update(_ context.Context, s domain.Student, previous int32, nik NIKChange) error {
	stored, err := w.s.get(s.ID)
	if err != nil {
		return err
	}
	if stored.Version != previous {
		return domain.ErrVersionMismatch
	}
	if err := w.taken(s); err != nil {
		return err
	}
	w.s.students[s.ID] = s
	if nik.Changed {
		w.s.niks[s.ID] = nik.New
	}
	return nil
}

func (w *writer) AppendStatus(_ context.Context, id value.ID, e domain.StatusEntry) (value.ID, error) {
	w.s.entries[id] = append(w.s.entries[id], e)
	return value.NewID(), nil
}

func (w *writer) Audit(_ context.Context, a AuditEntry) error {
	w.s.audit = append(w.s.audit, a)
	return nil
}

func (w *writer) Publish(_ context.Context, e event.Event) error {
	w.s.events = append(w.s.events, e)
	return nil
}

func (w *writer) Replay(_ context.Context, key string, request []byte) (domain.Student, bool, error) {
	k, ok := w.s.keys[key]
	switch {
	case !ok:
		return domain.Student{}, false, nil
	case string(k.request) != string(request):
		return domain.Student{}, false, domain.ErrIdempotencyKeyReused
	}
	s, err := w.s.get(k.created)
	return s, true, err
}

func (w *writer) Remember(_ context.Context, key string, request []byte, s domain.Student) error {
	w.s.keys[key] = idem{request: request, created: s.ID}
	return nil
}

// fakeSealer marks a NIK as sealed without real cryptography.
type fakeSealer struct{}

func (fakeSealer) Seal(_ context.Context, _ value.ID, nik string) (SealedNIK, error) {
	return SealedNIK{Ciphertext: []byte("sealed"), KeyVersion: 1, Digest: []byte("digest:" + nik), LastFour: nik[12:]}, nil
}

func (fakeSealer) Digest(nik string) ([]byte, error) { return []byte("digest:" + nik), nil }

// quota admits up to cap active students.
type quota struct{ active, cap int32 }

func (q *quota) Admit(_ context.Context, adding int32, _ domain.Day) error {
	if q.active+adding > q.cap {
		return domain.ErrStudentQuotaExceeded
	}
	q.active += adding
	return nil
}

// events builds outbox events with the domain values as their payload.
type events struct{}

func (events) StudentCreated(_ context.Context, s domain.Student, admission string, at time.Time) (event.Event, error) {
	return event.New("people.student_created", value.ID{}, at, map[string]string{"studentId": s.ID.String(), "admission": admission})
}

func (events) StudentStatusChanged(_ context.Context, s domain.Student, e domain.StatusEntry, entryID value.ID, at time.Time) (event.Event, error) {
	return event.New("people.student_status_changed", value.ID{}, at, map[string]string{
		"studentId": s.ID.String(), "event": string(e.Event), "statusEntryId": entryID.String(),
	})
}

func payload(e event.Event) map[string]string {
	var p map[string]string
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		panic(err)
	}
	return p
}

var errBoom = errors.New("boom")
