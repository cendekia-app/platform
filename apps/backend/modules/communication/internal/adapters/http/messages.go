package http

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// GuardianMessage is one message between a guardian and a homeroom teacher.
type GuardianMessage struct {
	ID        value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Author    string    `json:"author" enum:"guardian,teacher" maxLength:"8"`
	Body      string    `json:"body" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"Plain text with line breaks."`
	SentAt    time.Time `json:"sentAt" maxLength:"40"`
	ReachesAt time.Time `json:"reachesAt" maxLength:"40" doc:"When the other side sees it: at once, or at the next service hour."`
}

func (GuardianMessage) SchemaDescription() string {
	return "One message between a guardian and a homeroom teacher."
}

// GuardianMessagePage is one page of a conversation for the teacher.
type GuardianMessagePage struct {
	Items      []GuardianMessage `json:"items" maxItems:"50" nullable:"false"`
	NextCursor *string           `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]*$" nullable:"false"`
}

func (GuardianMessagePage) SchemaDescription() string {
	return "One conversation, the newest message first."
}

// ServiceHours are the hours at which messages reach a teacher.
type ServiceHours struct {
	Days     []int32 `json:"days" maxItems:"7" minimum:"1" maximum:"7" nullable:"false" doc:"ISO weekdays, Monday is 1."`
	OpensAt  string  `json:"opensAt" maxLength:"5" pattern:"^[0-2][0-9]:[0-5][0-9]$"`
	ClosesAt string  `json:"closesAt" maxLength:"5" pattern:"^[0-2][0-9]:[0-5][0-9]$"`
	TimeZone string  `json:"timeZone" maxLength:"40" pattern:"^[A-Za-z_/]+$" doc:"IANA name of the unit's time zone."`
}

func (ServiceHours) SchemaDescription() string {
	return "The hours at which messages reach a teacher."
}

// TeacherInbox is the conversation as its guardian reads it.
type TeacherInbox struct {
	GuardianMessagePage
	Conversation string        `json:"conversation,omitempty" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]{64}$" doc:"The destination for a message drafted in this conversation."`
	TeacherName  *string       `json:"teacherName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent while nobody leads the child's class. There is nobody to write to then."`
	ServiceHours *ServiceHours `json:"serviceHours,omitempty"`
	New          bool          `json:"new" doc:"The teacher wrote something the guardian has not opened."`
}

func (TeacherInbox) SchemaDescription() string {
	return "The conversation with the child's homeroom teacher, the newest message first."
}

// GuardianThread is a conversation in the teacher's list.
type GuardianThread struct {
	StudentID      value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName    string    `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	GuardianID     value.ID  `json:"guardianId" format:"uuid" maxLength:"36"`
	GuardianName   string    `json:"guardianName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	ClassGroupName string    `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	LastAt         time.Time `json:"lastAt" maxLength:"40"`
	New            bool      `json:"new" doc:"The guardian wrote something the teacher has not opened."`
}

func (GuardianThread) SchemaDescription() string { return "A conversation with one guardian." }

// GuardianThreadList holds every conversation of a homeroom teacher.
type GuardianThreadList struct {
	Items []GuardianThread `json:"items" maxItems:"200" nullable:"false"`
}

func (GuardianThreadList) SchemaDescription() string {
	return "The caller's conversations, the newest first."
}

// GuardianContact is a guardian the teacher may write to.
type GuardianContact struct {
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	Name       string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

func (GuardianContact) SchemaDescription() string {
	return "A guardian who can use the portal for the child."
}

// GuardianContactList holds the guardians of one child.
type GuardianContactList struct {
	Items []GuardianContact `json:"items" maxItems:"20" nullable:"false"`
}

func (GuardianContactList) SchemaDescription() string {
	return "The guardians the teacher may write to about one child."
}

// MessageText is what somebody typed.
type MessageText struct {
	Body string `json:"body" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"Plain text with line breaks."`
}

func (MessageText) SchemaDescription() string { return "A message to send." }

// MessageToTeacher includes the conversation the guardian had open.
type MessageToTeacher struct {
	MessageText
	Conversation string `json:"conversation" minLength:"64" maxLength:"64" pattern:"^[a-f0-9]{64}$" doc:"The conversation from the inbox where the message was written."`
}

func (MessageToTeacher) SchemaDescription() string {
	return "A message to the teacher shown in the inbox."
}

// MessageToGuardian names the conversation by child and guardian.
type MessageToGuardian struct {
	StudentID  value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	MessageText
}

func (MessageToGuardian) SchemaDescription() string {
	return "A message to one guardian about one child."
}

// ShownMessages says how far somebody read.
type ShownMessages struct {
	Until time.Time `json:"until" maxLength:"40" doc:"reachesAt of the newest message from the other side that was shown."`
}

func (ShownMessages) SchemaDescription() string { return "How far the caller read." }

// ShownGuardianMessages says how far the teacher read one conversation.
type ShownGuardianMessages struct {
	StudentID  value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	GuardianID value.ID `json:"guardianId" format:"uuid" maxLength:"36"`
	ShownMessages
}

func (ShownGuardianMessages) SchemaDescription() string {
	return "How far the teacher read one conversation."
}

type (
	contactsInput struct {
		StudentID value.ID `query:"studentId" required:"true" format:"uuid" maxLength:"36" doc:"A child of the caller's class."`
	}
	messagesInput struct {
		StudentID  value.ID `query:"studentId" required:"true" format:"uuid" maxLength:"36" doc:"A child of the caller's class."`
		GuardianID value.ID `query:"guardianId" required:"true" format:"uuid" maxLength:"36" doc:"A guardian from the list of contacts."`
		Limit      int      `query:"limit" minimum:"1" maximum:"50" default:"20" doc:"Maximum records per page."`
		Cursor     string   `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]*$" doc:"Opaque token from the previous page."`
	}
	toGuardianInput struct {
		app.OnceKey
		Body MessageToGuardian
	}
	toTeacherInput struct {
		app.OnceKey
		Body MessageToTeacher
	}
	shownToTeacherInput  struct{ Body ShownGuardianMessages }
	shownToGuardianInput struct{ Body ShownMessages }
	sentMessage          = app.CreatedBody[GuardianMessage]
)

func (h Handler) messageContracts(c app.Contracts) {
	const read, write = "communication.message.read", "communication.message.create"
	const teacher, family = "/guardian-messages", "/family/messages"
	const staffProblems = "Problems: messages-off, conversation-not-found"
	app.Handle[struct{}, result[GuardianThreadList]](c, "unit", "communication.thread.read", huma.Operation{
		OperationID: "listGuardianThreads", Method: "GET", Path: "/guardian-threads", Summary: "List the conversations with guardians",
		Description: "Of the classes the caller leads today. Problems: messages-off.",
	}, h.threads)
	app.Handle[contactsInput, result[GuardianContactList]](c, "unit", "communication.thread.create", huma.Operation{
		OperationID: "listGuardianContacts", Method: "GET", Path: "/guardian-contacts", Summary: "List the guardians to write to about a child",
		Description: "Only guardians who can use the portal for this child now. " + staffProblems + ".", Errors: []int{404},
	}, h.contacts)
	app.Handle[messagesInput, result[GuardianMessagePage]](c, "unit", read, huma.Operation{
		OperationID: "listGuardianMessages", Method: "GET", Path: teacher, Summary: "Read the conversation with a guardian",
		Description: "A message from the guardian appears once the school is open. The reading is logged. " + staffProblems + ", invalid-cursor.", Errors: []int{404},
	}, h.readGuardian)
	app.Handle[toGuardianInput, sentMessage](c, "unit", write, huma.Operation{
		OperationID: "sendGuardianMessage", Method: "POST", Path: teacher, Summary: "Write to a guardian", DefaultStatus: 201, RequestBody: body("The text and who it is for."),
		Description: "The guardian sees it at once. " + staffProblems + ", idempotency-key-reused.", Errors: []int{404},
	}, h.writeGuardian)
	app.Handle[shownToTeacherInput, struct{}](c, "unit", read, huma.Operation{
		OperationID: "markGuardianMessagesSeen", Method: "POST", Path: teacher + "/seen", Summary: "Mark a guardian's messages as read", DefaultStatus: 204, RequestBody: body("How far the caller read."),
		Description: "The guardian does not learn it. " + staffProblems + ".", Errors: []int{404},
	}, h.seenByTeacher)
	app.Handle[familyListInput, result[TeacherInbox]](c, app.ChildScope, read, huma.Operation{
		OperationID: "listTeacherMessages", Method: "GET", Path: family, Summary: "Read the conversation with the homeroom teacher",
		Description: "With the teacher who leads the child's class today. Problems: child-not-found, messages-off, invalid-cursor.",
	}, h.readTeacher)
	app.Handle[toTeacherInput, sentMessage](c, app.ChildScope, write, huma.Operation{
		OperationID: "sendTeacherMessage", Method: "POST", Path: family, Summary: "Write to the homeroom teacher", DefaultStatus: 201, RequestBody: body("The text."),
		Description: "Accepted at any hour. It reaches the teacher when the school is open. Problems: child-not-found, messages-off, no-homeroom-teacher, no-service-hours, conversation-not-found, idempotency-key-reused.", Errors: []int{404, 409},
	}, h.writeTeacher)
	app.Handle[shownToGuardianInput, struct{}](c, app.ChildScope, read, huma.Operation{
		OperationID: "markTeacherMessagesSeen", Method: "POST", Path: family + "/seen", Summary: "Mark the teacher's messages as read", DefaultStatus: 204, RequestBody: body("How far the caller read."),
		Description: "The teacher does not learn it. Problems: child-not-found, messages-off.",
	}, h.seenByGuardian)
}

func messageProblem(err error) error {
	switch {
	case errors.Is(err, domain.ErrMessagesOff):
		return fault(403, "messages-off", "Pesan belum dibuka untuk sekolah ini")
	case errors.Is(err, domain.ErrNoConversation):
		return fault(404, "conversation-not-found", "Percakapan ini tidak ada atau sudah berakhir")
	case errors.Is(err, domain.ErrNoTeacher):
		return fault(409, "no-homeroom-teacher", "Kelas ini belum punya wali kelas")
	case errors.Is(err, domain.ErrNoOpening):
		return fault(409, "no-service-hours", "Sekolah belum mengatur jam layanan pesan")
	case errors.Is(err, domain.ErrKeyReused):
		return fault(422, "idempotency-key-reused", "Kunci ini sudah dipakai untuk pesan lain")
	case errors.Is(err, domain.ErrUnavailable):
		return fault(503, "communication-unavailable", "Pesan belum bisa dibuka")
	}
	var field *domain.FieldError
	if errors.As(err, &field) {
		return problem(err)
	}
	return app.Failure(503, "Pesan belum bisa diproses", err)
}

func message(m domain.Message) GuardianMessage {
	return GuardianMessage{ID: m.ID, Author: m.Author, Body: m.Body, SentAt: m.SentAt, ReachesAt: m.ReachesAt}
}

func messagePage(rows []domain.Message, next *application.Position) GuardianMessagePage {
	page := GuardianMessagePage{Items: make([]GuardianMessage, len(rows))}
	for i, m := range rows {
		page.Items[i] = message(m)
	}
	if next != nil {
		cursor := writeCursor(*next)
		page.NextCursor = &cursor
	}
	return page
}

func sent(m domain.Message, again bool, err error) (*sentMessage, error) {
	if err != nil {
		return nil, messageProblem(err)
	}
	return app.Created(message(m), again), nil
}

func (h Handler) threads(ctx context.Context, _ *struct{}) (*result[GuardianThreadList], error) {
	if h.teacher == nil {
		return nil, errNoDatabase
	}
	rows, err := h.teacher.Threads(ctx)
	if err != nil {
		return nil, messageProblem(err)
	}
	out := GuardianThreadList{Items: make([]GuardianThread, len(rows))}
	for i, t := range rows {
		out.Items[i] = GuardianThread{StudentID: t.Student, StudentName: t.StudentName, GuardianID: t.Guardian, GuardianName: t.GuardianName, ClassGroupName: t.ClassName, LastAt: t.LastAt, New: t.New}
	}
	return private(out), nil
}

func (h Handler) contacts(ctx context.Context, in *contactsInput) (*result[GuardianContactList], error) {
	if h.teacher == nil {
		return nil, errNoDatabase
	}
	rows, err := h.teacher.Contacts(ctx, in.StudentID)
	if err != nil {
		return nil, messageProblem(err)
	}
	out := GuardianContactList{Items: make([]GuardianContact, len(rows))}
	for i, p := range rows {
		out.Items[i] = GuardianContact{GuardianID: p.ID, Name: p.Name}
	}
	return private(out), nil
}

func (h Handler) readGuardian(ctx context.Context, in *messagesInput) (*result[GuardianMessagePage], error) {
	if h.teacher == nil {
		return nil, errNoDatabase
	}
	after, err := readCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	rows, next, err := h.teacher.List(ctx, in.StudentID, in.GuardianID, after, in.Limit)
	if err != nil {
		return nil, messageProblem(err)
	}
	return private(messagePage(rows, next)), nil
}

func (h Handler) writeGuardian(ctx context.Context, in *toGuardianInput) (*sentMessage, error) {
	if h.teacher == nil {
		return nil, errNoDatabase
	}
	return sent(h.teacher.Send(ctx, in.Body.StudentID, in.Body.GuardianID, in.Body.Body, in.Key))
}

func (h Handler) seenByTeacher(ctx context.Context, in *shownToTeacherInput) (*struct{}, error) {
	if h.teacher == nil {
		return nil, errNoDatabase
	}
	if err := h.teacher.Seen(ctx, in.Body.StudentID, in.Body.GuardianID, in.Body.Until); err != nil {
		return nil, messageProblem(err)
	}
	return &struct{}{}, nil
}

func clockTime(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

func (h Handler) readTeacher(ctx context.Context, in *familyListInput) (*result[TeacherInbox], error) {
	if h.guardian == nil {
		return nil, errNoDatabase
	}
	after, err := readCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	inbox, err := h.guardian.Read(ctx, after, in.Limit)
	if err != nil {
		return nil, messageProblem(err)
	}
	out := TeacherInbox{GuardianMessagePage: messagePage(inbox.Messages, inbox.Next), New: inbox.New}
	if inbox.Teacher != "" {
		out.TeacherName = &inbox.Teacher
		out.Conversation = inbox.Conversation
		out.ServiceHours = &ServiceHours{Days: inbox.Hours.Days, OpensAt: clockTime(inbox.Hours.Open), ClosesAt: clockTime(inbox.Hours.Close), TimeZone: inbox.Hours.Zone.String()}
	}
	return private(out), nil
}

func (h Handler) writeTeacher(ctx context.Context, in *toTeacherInput) (*sentMessage, error) {
	if h.guardian == nil {
		return nil, errNoDatabase
	}
	return sent(h.guardian.Send(ctx, domain.Submission{Key: in.Key, Text: in.Body.Body, Conversation: in.Body.Conversation}))
}

func (h Handler) seenByGuardian(ctx context.Context, in *shownToGuardianInput) (*struct{}, error) {
	if h.guardian == nil {
		return nil, errNoDatabase
	}
	if err := h.guardian.Seen(ctx, in.Body.Until); err != nil {
		return nil, messageProblem(err)
	}
	return &struct{}{}, nil
}
