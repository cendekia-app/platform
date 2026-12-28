package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	a "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

// CreateOnce keeps the original response in the same transaction as the document and its audit entry.
// The document can change or disappear without changing what its creation returned.
func (s session) CreateOnce(ctx context.Context, req a.Creation, form, response any, create func() error) (bool, error) {
	raw, err := json.Marshal(form)
	if err != nil {
		return false, db.Doing("encode school office request", err)
	}
	hash := sha256.Sum256(raw)
	if err := s.holdCreation(ctx, req.By, req.Target, req.Key); err != nil {
		return false, err
	}
	if _, err := s.tx.Run(ctx, "expire school office receipts", `DELETE FROM administration.idempotency
 WHERE unit_id=tenancy.current_unit() AND created_at<=now()-interval '7 days'`); err != nil {
		return false, err
	}
	var stored, body []byte
	err = s.tx.QueryRow(ctx, `SELECT request_hash,response FROM administration.idempotency
 WHERE unit_id=tenancy.current_unit() AND created_by=$1 AND target=$2 AND submission_key=$3`, req.By, req.Target, req.Key).Scan(&stored, &body)
	if err == nil {
		if !bytes.Equal(stored, hash[:]) {
			return false, d.ErrKeyReused
		}
		return true, db.Doing("decode school office response", json.Unmarshal(body, response))
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, db.Doing("find school office request", err)
	}
	if err := create(); err != nil {
		return false, err
	}
	_, err = s.tx.Run(ctx, "save school office response", `INSERT INTO administration.idempotency
 (created_by,target,submission_key,request_hash,response) VALUES ($1,$2,$3,$4,$5)`, req.By, req.Target, req.Key, hash[:], response)
	return false, err
}
