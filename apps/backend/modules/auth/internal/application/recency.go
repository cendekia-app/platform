package application

import (
	"context"
	"time"
)

// recentProof is how long a proof of identity counts for an action that hands over a whole school's data.
const recentProof = 10 * time.Minute

type proofKey struct{}

// WithProofAge keeps how long ago the caller proved who they are, by the strongest factor the account has.
// Clerk writes the ages in whole minutes: the first factor, then the second, and -1 for one never used.
func WithProofAge(ctx context.Context, first, second int64) context.Context {
	minutes := first
	if second >= 0 {
		minutes = second
	}
	if minutes < 0 {
		return ctx
	}
	return context.WithValue(ctx, proofKey{}, time.Duration(minutes)*time.Minute)
}

// JustVerified reports a proof of identity within the last ten minutes. Without a session it is false.
func JustVerified(ctx context.Context) bool {
	age, ok := ctx.Value(proofKey{}).(time.Duration)
	return ok && age <= recentProof
}
