package application

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// Person is somebody with a name to show.
type Person struct {
	ID   value.ID
	Name string
}

// Thread is a conversation in the teacher's list.
type Thread struct {
	d.Conversation
	LastAt time.Time
	New    bool // the teacher has not opened the newest message yet
}

// MessageStore keeps conversations. The tenant scope of ctx decides which side reads and writes, and the store answers
// nothing about a conversation outside it.
type MessageStore interface {
	// Threads lists the conversations of teacher in classes that have something to read at that time, newest first.
	Threads(ctx context.Context, teacher value.ID, classes []value.ID, at time.Time) ([]Thread, error)
	// Messages lists what has reached reader at that time, and what reader wrote, newest first. The bool tells whether
	// something is new to reader.
	Messages(ctx context.Context, c d.Conversation, reader string, at time.Time, after *Position, limit int) ([]d.Message, bool, error)
	// Send starts the conversation when needed. The bool tells that an earlier attempt with the same key already wrote it.
	Send(ctx context.Context, c d.Conversation, m d.Message, key string) (d.Message, bool, error)
	// Seen marks what reached reader up to until as read. It never moves back, nor past at.
	Seen(ctx context.Context, c d.Conversation, reader string, until, at time.Time) error
}

func messagePage(rows []d.Message, limit int) ([]d.Message, *Position) {
	if len(rows) <= limit {
		return rows, nil
	}
	rows = rows[:limit]
	last := rows[limit-1]
	return rows, &Position{At: last.ReachesAt, ID: last.ID}
}

// send writes m, or returns what the same key wrote before.
func send(ctx context.Context, store MessageStore, c d.Conversation, m d.Message, key string) (d.Message, bool, error) {
	saved, again, err := store.Send(ctx, c, m, key)
	if err == nil && again && saved.Body != m.Body {
		return d.Message{}, false, d.ErrKeyReused
	}
	return saved, again, err
}
