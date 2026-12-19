package access

import (
	"testing"
	"time"
)

func TestMembershipCacheTTL(t *testing.T) {
	t.Parallel()
	if scopeTTL <= 0 || scopeTTL > 60*time.Second {
		t.Fatalf("invalid membership TTL %v", scopeTTL)
	}
}
