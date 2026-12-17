package audit

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ChainBroken is published when the nightly verification records a break (FR-008).
const ChainBroken = "audit.chain_broken"

// ChainBrokenV1 is the payload of ChainBroken. UnitID is the nil UUID for the platform chain.
type ChainBrokenV1 struct {
	UnitID     value.ID  `json:"unit_id"`
	BreakID    value.ID  `json:"break_id"`
	Kind       string    `json:"kind" enum:"hash_mismatch,sequence_gap,digest_missing,digest_mismatch"`
	Seq        int64     `json:"seq,omitempty"`
	DetectedAt time.Time `json:"detected_at"`
}
