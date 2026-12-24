package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// savedResponse reads the response kept for key into out. found is false for a
// new key; ErrIdempotencyKeyReused means another request used it.
func savedResponse(ctx context.Context, q *Queries, key string, request []byte, out any) (found bool, err error) {
	row, err := q.FindKey(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find idempotency key: %w", err)
	}
	hash := sha256.Sum256(request)
	if !bytes.Equal(row.RequestHash, hash[:]) {
		return false, domain.ErrIdempotencyKeyReused
	}
	if err := json.Unmarshal(row.Response, out); err != nil {
		return false, fmt.Errorf("read idempotency response: %w", err)
	}
	return true, nil
}

// saveResponse keeps a create request's response for key. The caller holds the
// lock under which savedResponse found the key new.
func saveResponse(ctx context.Context, q *Queries, key string, request []byte, created any) error {
	response, err := json.Marshal(created)
	if err != nil {
		return fmt.Errorf("idempotency response: %w", err)
	}
	hash := sha256.Sum256(request)
	n, err := q.SaveKey(ctx, SaveKeyParams{Key: key, RequestHash: hash[:], StatusCode: 201, Response: response})
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	if n == 0 {
		// The key was new under the same lock, so a live row here means
		// another writer got past the lock.
		return errors.New("save idempotency key: key is still live")
	}
	return nil
}
