package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// Messages keeps conversations for both sides. The scope decides the database role, and its policies decide the rows.
type Messages struct {
	Pool  *pgxpool.Pool
	Audit audit.Service
}

// unit is the unit of a teacher's request or of a guardian's.
const unit = "coalesce(tenancy.current_unit(),tenancy.family_unit())"

func (s Messages) within(ctx context.Context, fn func(pgx.Tx) error) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	return failed("messages transaction", pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx)
	}))
}

func (s Messages) Threads(ctx context.Context, teacher value.ID, classes []value.ID, at time.Time) ([]a.Thread, error) {
	var out []a.Thread
	err := s.within(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT t.student_id,t.guardian_id,t.teacher_id,t.class_group_id,max(m.reaches_at),
 coalesce(bool_or(m.author='guardian' AND (t.teacher_seen_at IS NULL OR m.reaches_at>t.teacher_seen_at)),false)
 FROM communication.guardian_thread t JOIN communication.guardian_message m ON m.unit_id=t.unit_id AND m.thread_id=t.id AND m.reaches_at<=$3
 WHERE t.unit_id=`+unit+` AND t.teacher_id=$1 AND t.class_group_id=ANY($2::uuid[]) GROUP BY t.id ORDER BY 5 DESC,t.id LIMIT 200`, teacher, classes, at)
		if err != nil {
			return failed("list conversations", err)
		}
		out, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (a.Thread, error) {
			var x a.Thread
			err := row.Scan(&x.Student, &x.Guardian, &x.Teacher, &x.Class, &x.LastAt, &x.New)
			return x, failed("scan conversation", err)
		})
		return failed("list conversations", err)
	})
	return out, err
}

const ofConversation = `t.unit_id=` + unit + ` AND t.student_id=$1 AND t.guardian_id=$2 AND t.teacher_id=$3 AND t.class_group_id=$4`

const messageColumns = "m.id,m.author,m.body,m.sent_at,m.reaches_at"

func scanMessage(row pgx.CollectableRow) (d.Message, error) {
	var x d.Message
	err := row.Scan(&x.ID, &x.Author, &x.Body, &x.SentAt, &x.ReachesAt)
	return x, failed("scan message", err)
}

func (s Messages) Messages(ctx context.Context, c d.Conversation, reader string, at time.Time, after *a.Position, limit int) (out []d.Message, unread bool, err error) {
	if reader == d.ByTeacher {
		if err = s.recordRead(ctx, c.Student); err != nil {
			return nil, false, err
		}
	}
	err = s.within(ctx, func(tx pgx.Tx) error {
		var from, id any
		if after != nil {
			from, id = after.At, after.ID
		}
		rows, err := tx.Query(ctx, `SELECT `+messageColumns+` FROM communication.guardian_thread t JOIN communication.guardian_message m ON m.unit_id=t.unit_id AND m.thread_id=t.id
 WHERE `+ofConversation+` AND (m.author=$5 OR m.reaches_at<=$6) AND ($7::timestamptz IS NULL OR (m.reaches_at,m.id)<($7,$8::uuid))
 ORDER BY m.reaches_at DESC,m.id DESC LIMIT $9`, c.Student, c.Guardian, c.Teacher, c.Class, reader, at, from, id, limit)
		if err != nil {
			return failed("read messages", err)
		}
		if out, err = pgx.CollectRows(rows, scanMessage); err != nil {
			return failed("read messages", err)
		}
		if reader == d.ByTeacher {
			return nil
		}
		return failed("find new messages", tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM communication.guardian_thread t JOIN communication.guardian_message m ON m.unit_id=t.unit_id AND m.thread_id=t.id
 WHERE `+ofConversation+` AND m.author='teacher' AND (t.guardian_seen_at IS NULL OR m.reaches_at>t.guardian_seen_at))`, c.Student, c.Guardian, c.Teacher, c.Class).Scan(&unread))
	})
	return out, unread, err
}

// recordRead uses its own connection, so it runs before the transaction that reads.
func (s Messages) recordRead(ctx context.Context, student value.ID) error {
	if s.Audit == nil {
		return d.ErrUnavailable
	}
	return failed("audit reading", s.Audit.RecordRead(ctx, audit.Read{Operation: "listGuardianMessages", Purpose: "view", TargetType: "people.student", TargetIDs: []value.ID{student}, TargetCount: 1}))
}

func (s Messages) Send(ctx context.Context, c d.Conversation, m d.Message, request d.Submission) (saved d.Message, again bool, err error) {
	err = s.within(ctx, func(tx pgx.Tx) error {
		saved, again, err = reserveMessage(ctx, tx, c, m, request)
		if err != nil || again {
			return err
		}
		if m.Author == d.ByGuardian && request.Conversation != c.Token() {
			return d.ErrNoConversation
		}
		thread, err := s.thread(ctx, tx, c, m.SentAt)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO communication.guardian_message(id,unit_id,thread_id,author,body,sent_at,reaches_at)
 VALUES($1,`+unit+`,$2,$3,$4,$5,$6)`, m.ID, thread, m.Author, m.Body, m.SentAt, m.ReachesAt)
		if err != nil {
			return failed("write message", err)
		}
		return s.record(ctx, tx, m)
	})
	return saved, again, err
}

// reserveMessage serializes attempts before a thread is opened. A retry returns the sender's own
// text with the original receipt, without reading a conversation they may no longer have.
func reserveMessage(ctx context.Context, tx pgx.Tx, c d.Conversation, m d.Message, request d.Submission) (d.Message, bool, error) {
	author, target := c.Teacher, c.Student.String()+c.Guardian.String()
	var child *value.ID
	if m.Author == d.ByGuardian {
		author, child, target = c.Guardian, &c.Student, request.Conversation
	}
	digest := sha256.Sum256([]byte(target + request.Text))
	tag, err := tx.Exec(ctx, `INSERT INTO communication.message_submission AS prior
 (unit_id,author,author_id,child_id,submission_key,request_hash,message_id,sent_at,reaches_at)
 VALUES(`+unit+`,$1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT (unit_id,author,author_id,child_id,submission_key) DO UPDATE SET
 request_hash=excluded.request_hash,message_id=excluded.message_id,sent_at=excluded.sent_at,reaches_at=excluded.reaches_at
 WHERE prior.sent_at<=excluded.sent_at-interval '7 days'`, m.Author, author, child, request.Key, digest[:], m.ID, m.SentAt, m.ReachesAt)
	if err != nil {
		return d.Message{}, false, failed("reserve message key", err)
	}
	if tag.RowsAffected() == 1 {
		return m, false, nil
	}
	var old []byte
	err = tx.QueryRow(ctx, `SELECT request_hash,message_id,sent_at,reaches_at FROM communication.message_submission
 WHERE unit_id=`+unit+` AND author=$1 AND author_id=$2 AND child_id IS NOT DISTINCT FROM $3::uuid AND submission_key=$4`,
		m.Author, author, child, request.Key).Scan(&old, &m.ID, &m.SentAt, &m.ReachesAt)
	if err != nil {
		return d.Message{}, false, failed("read message receipt", err)
	}
	if !bytes.Equal(old, digest[:]) {
		return d.Message{}, false, d.ErrKeyReused
	}
	return m, true, nil
}

// thread returns the conversation's ID and starts it when nobody wrote yet.
func (s Messages) thread(ctx context.Context, tx pgx.Tx, c d.Conversation, at time.Time) (id value.ID, err error) {
	if _, err = tx.Exec(ctx, `INSERT INTO communication.guardian_thread(id,unit_id,student_id,guardian_id,teacher_id,class_group_id,created_at)
 VALUES($1,`+unit+`,$2,$3,$4,$5,$6) ON CONFLICT (unit_id,student_id,guardian_id,teacher_id,class_group_id) DO NOTHING`, value.NewID(), c.Student, c.Guardian, c.Teacher, c.Class, at); err != nil {
		return id, failed("start conversation", err)
	}
	err = tx.QueryRow(ctx, `SELECT t.id FROM communication.guardian_thread t WHERE `+ofConversation, c.Student, c.Guardian, c.Teacher, c.Class).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return id, d.ErrNoConversation
	}
	return id, failed("find conversation", err)
}

func (s Messages) record(ctx context.Context, tx pgx.Tx, m d.Message) error {
	author, err := json.Marshal(m.Author)
	if err != nil {
		return fmt.Errorf("audit message: %w", err)
	}
	return failed("audit message", s.Audit.Record(ctx, tx, audit.Entry{Action: "communication.message.create", TargetType: "communication.guardian_message", TargetID: m.ID,
		Changes: []audit.Change{{Field: "author", New: author}}}))
}

func (s Messages) Seen(ctx context.Context, c d.Conversation, reader string, until, at time.Time) error {
	column := "teacher_seen_at"
	if reader == d.ByGuardian {
		column = "guardian_seen_at"
	}
	return s.within(ctx, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE communication.guardian_thread t SET `+column+`=greatest(`+column+`,least($5::timestamptz,$6::timestamptz)) WHERE `+ofConversation, c.Student, c.Guardian, c.Teacher, c.Class, until, at)
		return failed("mark messages seen", err)
	})
}
