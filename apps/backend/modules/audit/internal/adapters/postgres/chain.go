// Package postgres stores the audit trail.
package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

// Chain appends entries through audit.append_entry, the only way into audit.entry.
type Chain struct{ tx pgx.Tx }

// NewChain returns the chain store bound to tx.
func NewChain(tx pgx.Tx) *Chain { return &Chain{tx: tx} }

// Append adds a to its chain in the bound transaction; a rollback removes it and its sequence number.
func (c *Chain) Append(ctx context.Context, a application.Append) error {
	changes, err := json.Marshal(a.Changes)
	if err != nil {
		return fmt.Errorf("audit: encode changes: %w", err)
	}
	var ip any
	if a.Actor.IP.IsValid() {
		ip = a.Actor.IP.Unmap().String()
	}
	if scope, ok := tenancy.From(ctx); ok && scope.Family() {
		// The function takes the unit and the actor kind from the family scope.
		if _, err := c.tx.Exec(ctx, `SELECT audit.append_family_entry($1, $2::inet, $3, $4, $5, $6, $7::jsonb)`,
			a.Actor.Subject, ip, empty(a.Actor.UserAgent), a.Action, a.TargetType, a.TargetID, string(changes)); err != nil {
			return fmt.Errorf("audit: append family entry: %w", err)
		}
		return nil
	}
	if _, err := c.tx.Exec(ctx, `SELECT audit.append_entry($1, $2, $3, $4, $5::inet, $6, $7, $8, $9, $10::jsonb, $11)`,
		a.Unit, a.Actor.Kind, empty(a.Actor.Subject), empty(a.Actor.Role), ip, empty(a.Actor.UserAgent),
		a.Action, a.TargetType, a.TargetID, string(changes), empty(a.Note)); err != nil {
		return fmt.Errorf("audit: append: %w", err)
	}
	return nil
}

// empty turns "" into SQL NULL so an absent field stays absent.
func empty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
