package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// GradeLevelStore is the PostgreSQL application.GradeLevelStore.
type GradeLevelStore struct {
	pool  *pgxpool.Pool
	trail audit.Service
}

var _ application.GradeLevelStore = (*GradeLevelStore)(nil)

// NewGradeLevelStore returns a GradeLevelStore backed by roster's pool.
// Writes fail without a trail.
func NewGradeLevelStore(pool *pgxpool.Pool, trail audit.Service) *GradeLevelStore {
	return &GradeLevelStore{pool: pool, trail: trail}
}

// GradeLevels implements application.GradeLevelStore.
func (s *GradeLevelStore) GradeLevels(ctx context.Context, includeArchived bool) ([]domain.GradeLevel, error) {
	var grades []domain.GradeLevel
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		var err error
		grades, err = readGrades(ctx, q, unit, includeArchived)
		return err
	})
	return grades, err
}

// Write implements application.GradeLevelStore: one transaction holding the
// unit's grade-level advisory lock.
func (s *GradeLevelStore) Write(ctx context.Context, fn func(application.GradeLevelWriter) error) error {
	return inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		if err := q.LockGradeLevels(ctx, "roster.grade_level:"+unit.String()); err != nil {
			return fmt.Errorf("lock grade levels: %w", err)
		}
		return fn(&gradeWriter{q: q, unit: unit, trail: s.trail})
	})
}

// gradeWriter is application.GradeLevelWriter inside one locked transaction.
type gradeWriter struct {
	q     *Queries
	unit  value.ID
	trail audit.Service
}

func (w *gradeWriter) GradeLevels(ctx context.Context) ([]domain.GradeLevel, error) {
	return readGrades(ctx, w.q, w.unit, true)
}

func (w *gradeWriter) Insert(ctx context.Context, grades []domain.GradeLevel) error {
	for _, g := range grades {
		err := w.q.InsertGradeLevel(ctx, InsertGradeLevelParams{
			ID: g.ID, Code: g.Code, Name: g.Name,
			Position: int16(g.Position), //nolint:gosec // 1–99, checked by the domain
			Version:  g.Version,
		})
		if err != nil {
			return fmt.Errorf("insert grade level: %w", mapError(err))
		}
		if err := recordSetup(ctx, w.trail, w.q, "roster.grade_level", "create", g.ID, nil, gradeFields(g)); err != nil {
			return err
		}
	}
	return nil
}

func (w *gradeWriter) Update(ctx context.Context, g domain.GradeLevel, previous int32) error {
	grades, err := w.GradeLevels(ctx)
	if err != nil {
		return err
	}
	n, err := w.q.UpdateGradeLevel(ctx, UpdateGradeLevelParams{
		ID: g.ID, Name: g.Name,
		Position: int16(g.Position), //nolint:gosec // 1–99, checked by the domain
		Version:  g.Version, Archived: g.Archived, Previous: previous,
	})
	if err != nil {
		return fmt.Errorf("update grade level: %w", mapError(err))
	}
	i := slices.IndexFunc(grades, func(old domain.GradeLevel) bool { return old.ID == g.ID })
	if n == 0 || i < 0 {
		return domain.ErrVersionMismatch
	}
	op := "update"
	if g.Archived {
		op = "archive"
	}
	return recordSetup(ctx, w.trail, w.q, "roster.grade_level", op, g.ID, gradeFields(grades[i]), gradeFields(g))
}

func (w *gradeWriter) InUse(ctx context.Context, id value.ID) (bool, error) {
	inUse, err := w.q.GradeLevelInUse(ctx, GradeLevelInUseParams{UnitID: w.unit, GradeLevelID: id})
	if err != nil {
		return false, fmt.Errorf("grade level in use: %w", err)
	}
	return inUse, nil
}

// gradeJSON is a grade level as a seed or create request returned it, kept
// so a replay answers the same even after the grade level has changed.
type gradeJSON struct {
	ID       value.ID `json:"id"`
	Code     string   `json:"code"`
	Name     string   `json:"name"`
	Position int32    `json:"position"`
	Archived bool     `json:"archived"`
	Version  int32    `json:"version"`
}

func (w *gradeWriter) Replay(ctx context.Context, key string, request []byte) ([]domain.GradeLevel, bool, error) {
	row, err := w.q.FindKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("find idempotency key: %w", err)
	}
	hash := sha256.Sum256(request)
	if !bytes.Equal(row.RequestHash, hash[:]) {
		return nil, false, domain.ErrIdempotencyKeyReused
	}
	var stored []gradeJSON
	if err := json.Unmarshal(row.Response, &stored); err != nil {
		return nil, false, fmt.Errorf("read idempotency response: %w", err)
	}
	grades := make([]domain.GradeLevel, len(stored))
	for i, g := range stored {
		grades[i] = domain.GradeLevel{
			ID: g.ID, Code: g.Code, Name: g.Name, Position: g.Position, Archived: g.Archived, Version: g.Version,
		}
	}
	return grades, true, nil
}

func (w *gradeWriter) Remember(ctx context.Context, key string, request []byte, grades []domain.GradeLevel) error {
	stored := make([]gradeJSON, len(grades))
	for i, g := range grades {
		stored[i] = gradeJSON{
			ID: g.ID, Code: g.Code, Name: g.Name, Position: g.Position, Archived: g.Archived, Version: g.Version,
		}
	}
	response, err := json.Marshal(stored)
	if err != nil {
		return fmt.Errorf("idempotency response: %w", err)
	}
	hash := sha256.Sum256(request)
	n, err := w.q.SaveKey(ctx, SaveKeyParams{Key: key, RequestHash: hash[:], StatusCode: 201, Response: response})
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	if n == 0 {
		// Replay found no live row under the same lock, so a live one here
		// means another writer got past the lock.
		return errors.New("save idempotency key: key is still live")
	}
	return nil
}

// readGrades reads the unit's grade levels by position, then id.
func readGrades(ctx context.Context, q *Queries, unit value.ID, includeArchived bool) ([]domain.GradeLevel, error) {
	rows, err := q.GradeLevels(ctx, GradeLevelsParams{UnitID: unit, IncludeArchived: includeArchived})
	if err != nil {
		return nil, fmt.Errorf("read grade levels: %w", err)
	}
	grades := make([]domain.GradeLevel, len(rows))
	for i, r := range rows {
		grades[i] = domain.GradeLevel{
			ID: r.ID, Code: r.Code, Name: r.Name, Position: int32(r.Position), Archived: r.Archived, Version: r.Version,
		}
	}
	return grades, nil
}
