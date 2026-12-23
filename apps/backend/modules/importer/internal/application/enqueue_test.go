package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/job"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type queueFailure struct {
	job.Queue
	Repository
	failed value.ID
}

func (*queueFailure) Enqueue(context.Context, string, any) error  { return errors.New("unavailable") }
func (q *queueFailure) Fail(_ context.Context, id value.ID) error { q.failed = id; return nil }
func TestEnqueueReleasesSlot(t *testing.T) {
	for _, status := range []string{"committing", "validating"} {
		q := &queueFailure{}
		v := Validation{Repository: q, Queue: q}
		id := value.NewID()
		_, err := v.enqueue(t.Context(), Import{Submission: Submission{JobID: id}, Status: status})
		if err == nil || q.failed != id {
			t.Error("slot retained", status)
		}
	}
}
