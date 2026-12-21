package people

import (
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestPINAttemptLimit(t *testing.T) {
	var l pinLimits
	now := time.Unix(1, 0)
	id := value.NewID()
	for range 10 {
		if !l.allow(id, now) {
			t.Fatal("early denial")
		}
	}
	if l.allow(id, now) || !l.allow(value.NewID(), now) || !l.allow(id, now.Add(time.Minute)) {
		t.Fatal("attempt window or isolation")
	}
}
