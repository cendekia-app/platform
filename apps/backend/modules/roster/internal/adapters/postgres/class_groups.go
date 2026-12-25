package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type GroupStore struct {
	pool  *pgxpool.Pool
	clock value.Clock
	trail audit.Service
}

func NewGroupStore(pool *pgxpool.Pool, clock value.Clock, trail audit.Service) *GroupStore {
	return &GroupStore{pool, clock, trail}
}

func (s *GroupStore) Read(ctx context.Context) (application.GroupState, error) {
	var state application.GroupState
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		var err error
		state, err = s.readGroups(ctx, q, unit)
		return err
	})
	return state, err
}

func (s *GroupStore) readGroups(ctx context.Context, q *Queries, unit value.ID) (application.GroupState, error) {
	var state application.GroupState
	years, err := readYears(ctx, q, unit)
	if err != nil {
		return state, err
	}
	state.Years = years
	groups, err := q.Groups(ctx, unit)
	if err != nil {
		return state, fmt.Errorf("read groups: %w", err)
	}
	rows, err := q.Assignments(ctx, unit)
	if err != nil {
		return state, fmt.Errorf("read assignments: %w", err)
	}
	history := make(map[value.ID][]domain.HomeroomAssignment)
	for _, r := range rows {
		h := domain.HomeroomAssignment{ID: r.ID, EffectiveFrom: value.DateFromUTC(r.EffectiveFrom.Time), CreatedAt: r.CreatedAt.Time}
		if r.StaffID.Valid {
			h.StaffID = new(value.ID(r.StaffID.Bytes))
		}
		history[r.ClassGroupID] = append(history[r.ClassGroupID], h)
	}
	counts, err := enrolledCounts(ctx, q, unit, value.Today(s.clock))
	if err != nil {
		return state, err
	}
	for _, r := range groups {
		g := domain.ClassGroup{ID: r.ID, EnrolledCount: counts[r.ID], SchoolYearID: r.SchoolYearID, GradeLevelID: r.GradeLevelID, Name: r.Name, Archived: r.ArchivedAt.Valid, Version: r.Version, History: history[r.ID]}
		if r.Capacity.Valid {
			g.Capacity = new(int32(r.Capacity.Int16))
		}
		state.Groups = append(state.Groups, g)
	}
	return state, nil
}

// Take both existing locks in a fixed order to serialize with year closure and grade archival.
func lockGroups(ctx context.Context, q *Queries, unit value.ID) error {
	if err := q.LockSchoolYears(ctx, "roster.school_year:"+unit.String()); err != nil {
		return fmt.Errorf("lock years: %w", err)
	}
	if err := q.LockGradeLevels(ctx, "roster.grade_level:"+unit.String()); err != nil {
		return fmt.Errorf("lock grades: %w", err)
	}
	return nil
}

func (s *GroupStore) WriteGroup(ctx context.Context, c application.GroupChange, apply func(application.GroupState) (domain.ClassGroup, error)) (domain.ClassGroup, error) {
	var g domain.ClassGroup
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		if err := lockGroups(ctx, q, unit); err != nil {
			return err
		}
		request, err := json.Marshal(c)
		if err != nil {
			return fmt.Errorf("encode change: %w", err)
		}
		hash := sha256.Sum256(request)
		if found, err := replayGroup(ctx, q, c.Key, hash[:], &g); err != nil || found {
			return err
		}
		state, err := s.readGroups(ctx, q, unit)
		if err != nil {
			return err
		}
		state.Grades, err = readGrades(ctx, q, unit, true)
		if err != nil {
			return err
		}
		if c.Archive {
			state.Occupied, err = occupied(ctx, q, c.ID, value.Today(s.clock))
			if err != nil {
				return err
			}
		}
		g, err = apply(state)
		if err != nil {
			return err
		}
		scope, _ := tenancy.From(ctx)
		previous, _ := state.Get(c.ID)
		if err := s.saveAndAudit(ctx, q, previous, g, scope.Subject, c.ID == (value.ID{}) || !c.From.IsZero()); err != nil {
			return err
		}
		return rememberGroup(ctx, q, c, g, hash[:])
	})
	if err != nil {
		return domain.ClassGroup{}, fmt.Errorf("write group: %w", err)
	}
	return g, nil
}

func (s *GroupStore) saveAndAudit(ctx context.Context, q *Queries, previous, g domain.ClassGroup, subject string, appendHistory bool) error {
	if err := s.save(ctx, q, g, subject, appendHistory); err != nil {
		return err
	}
	return s.auditGroup(ctx, q, previous, g)
}

func (s *GroupStore) save(ctx context.Context, q *Queries, g domain.ClassGroup, subject string, appendHistory bool) error {
	var capacity pgtype.Int2
	if g.Capacity != nil {
		if *g.Capacity < 1 || *g.Capacity > 100 {
			return errors.New("invalid class capacity")
		}
		capacity = pgtype.Int2{Int16: int16(*g.Capacity), Valid: true}
	}
	if g.Version == 1 {
		err := q.InsertGroup(ctx, InsertGroupParams{ID: g.ID, SchoolYearID: g.SchoolYearID, GradeLevelID: g.GradeLevelID, Name: g.Name, Capacity: capacity})
		if err != nil {
			return fmt.Errorf("insert group: %w", err)
		}
	} else {
		n, err := q.ChangeGroup(ctx, ChangeGroupParams{ID: g.ID, GradeLevelID: g.GradeLevelID, Name: g.Name, Capacity: capacity, Archived: g.Archived, Previous: g.Version - 1})
		if err != nil {
			return fmt.Errorf("update group: %w", err)
		}
		if n == 0 {
			return domain.ErrVersionMismatch
		}
	}
	if !appendHistory {
		return nil
	}
	return s.appendAssignment(ctx, q, g, subject)
}

func (s *GroupStore) appendAssignment(ctx context.Context, q *Queries, g domain.ClassGroup, subject string) error {
	h := &g.History[len(g.History)-1]
	p := AppendAssignmentParams{ID: h.ID, ClassGroupID: g.ID, RecordedBy: subject, Reason: "staff_left", EffectiveFrom: pgtype.Date{Time: h.EffectiveFrom.MidnightUTC(), Valid: true}}
	if h.StaffID != nil {
		p.Reason = "assigned"
		p.StaffID = pgtype.UUID{Bytes: *h.StaffID, Valid: true}
	}
	created, err := q.AppendAssignment(ctx, p)
	if err != nil {
		return fmt.Errorf("append homeroom: %w", err)
	}
	h.CreatedAt = created.Time
	if g.Version == 1 {
		return nil
	}
	g.History = g.History[:len(g.History)-1]
	previous, _ := g.Homeroom(h.EffectiveFrom)
	scope, _ := tenancy.From(ctx)
	payload := map[string]any{"classGroupId": g.ID, "unitId": scope.Unit, "effectiveFrom": h.EffectiveFrom}
	if h.StaffID != nil {
		payload["staffId"] = *h.StaffID
	}
	if previous.StaffID != nil {
		payload["previousStaffId"] = *previous.StaffID
	}
	e, err := event.New("roster.homeroom_assigned", scope.Unit, s.clock.Now(), payload)
	if err != nil {
		return fmt.Errorf("homeroom event: %w", err)
	}
	tx, ok := q.db.(pgx.Tx)
	if !ok {
		return errors.New("homeroom write requires a transaction")
	}
	return event.Publish(ctx, tx, "roster", e)
}

func (s *GroupStore) StaffEnded(ctx context.Context, e event.Event) error {
	var ended people.StaffAssignmentEndedV1
	if err := json.Unmarshal(e.Payload, &ended); err != nil {
		return fmt.Errorf("decode staff departure: %w", err)
	}
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) {
		return tenancy.ErrForbidden
	}
	if scope.Unit != e.UnitID || scope.Unit != ended.UnitID {
		// Record the rejection in the trusted relay scope without touching either roster.
		return event.Once(ctx, s.pool, "roster.staff_ended.unit_mismatch", e, func(context.Context, pgx.Tx) error { return nil })
	}
	if ended.EndsOn.IsZero() || ended.StaffID == (value.ID{}) {
		return errors.New("invalid staff departure")
	}
	if ended.ActiveAssignmentsLeft != 0 {
		return nil
	}
	ctx = tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: event.RelaySubject})
	return event.Once(ctx, s.pool, "roster.staff_ended", e, func(ctx context.Context, tx pgx.Tx) error {
		q := New(tx)
		if err := lockGroups(ctx, q, scope.Unit); err != nil {
			return err
		}
		state, err := s.readGroups(ctx, q, scope.Unit)
		if err != nil {
			return err
		}
		return s.clearHomeroom(ctx, q, state, ended)
	})
}

// clearHomeroom takes a departed teacher off every class of a year that is still open.
func (s *GroupStore) clearHomeroom(ctx context.Context, q *Queries, state application.GroupState, ended people.StaffAssignmentEndedV1) error {
	for _, g := range state.Groups {
		if state.Closed(g) {
			continue
		}
		cleared, _ := g.ClearHomeroom(ended.StaffID, ended.EndsOn)
		for _, h := range cleared.History[len(g.History):] {
			previous := g
			g.History = append(g.History, h)
			g.Version++
			if err := s.saveAndAudit(ctx, q, previous, g, "roster.staff_ended", true); err != nil {
				return err
			}
		}
	}
	return nil
}

func rememberGroup(ctx context.Context, q *Queries, c application.GroupChange, g domain.ClassGroup, hash []byte) error {
	if c.Key == "" {
		return nil
	}
	response, err := json.Marshal(g)
	if err != nil {
		return fmt.Errorf("encode group: %w", err)
	}
	status := int16(200)
	if c.ID == (value.ID{}) {
		status = 201
	}
	n, err := q.SaveKey(ctx, SaveKeyParams{Key: c.Key, RequestHash: hash, StatusCode: status, Response: response})
	if err != nil {
		return fmt.Errorf("remember group: %w", err)
	}
	if n == 0 {
		return domain.ErrIdempotencyKeyReused
	}
	return nil
}

func replayGroup(ctx context.Context, q *Queries, key string, hash []byte, g *domain.ClassGroup) (bool, error) {
	if key == "" {
		return false, nil
	}
	row, err := q.FindKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("group replay: %w", err)
	}
	if !bytes.Equal(row.RequestHash, hash) {
		return false, domain.ErrIdempotencyKeyReused
	}
	if err := json.Unmarshal(row.Response, g); err != nil {
		return false, fmt.Errorf("decode group: %w", err)
	}
	return true, nil
}

// LockDailyRoster shares the mutation guard with group, placement and semester writers.
func LockDailyRoster(ctx context.Context, tx pgx.Tx) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write {
		return tenancy.ErrForbidden
	}
	return lockGroups(ctx, New(tx), scope.Unit)
}
