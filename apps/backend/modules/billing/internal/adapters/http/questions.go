package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// SupportQuestionForm is a new question to Cendekia.
type SupportQuestionForm struct {
	Subject string `json:"subject" minLength:"5" maxLength:"150" pattern:"^[^\\x00-\\x1F]*$" doc:"What it is about, without personal data."`
	Text    string `json:"text" minLength:"10" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" doc:"The question, without personal data."`
	Page    string `json:"page,omitempty" maxLength:"100" pattern:"^(/[a-z/-]*)?$" doc:"The page the person came from."`
}

func (SupportQuestionForm) SchemaDescription() string { return "A question to Cendekia." }

// SupportMessageForm is one more message in a question, of either side.
type SupportMessageForm struct {
	Text string `json:"text" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$" doc:"The message, without personal data."`
}

func (SupportMessageForm) SchemaDescription() string { return "A message in a question." }

// SupportMessage is a message as both sides read it. It never tells who at Cendekia wrote it.
type SupportMessage struct {
	ID         value.ID  `json:"id" format:"uuid" maxLength:"36"`
	FromSchool bool      `json:"fromSchool" doc:"True for the person who asks, false for Cendekia."`
	Text       string    `json:"text" minLength:"1" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$"`
	SentAt     time.Time `json:"sentAt" maxLength:"35"`
}

func (SupportMessage) SchemaDescription() string { return "A message in a question." }

type SupportMessages struct {
	Items []SupportMessage `json:"items" maxItems:"200" nullable:"false"`
}

func (SupportMessages) SchemaDescription() string { return "The newest messages, oldest first." }

type SupportQuestionSummary struct {
	ID      value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Subject string    `json:"subject" minLength:"5" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0B\\x0C\\x0E-\\x1F]*$"`
	Page    string    `json:"page,omitempty" maxLength:"100" pattern:"^/[a-z/-]*$" doc:"The page it is about."`
	Status  string    `json:"status" enum:"open,responded,resolved" doc:"open waits for Cendekia."`
	AskedAt time.Time `json:"askedAt" maxLength:"35"`
}

func (SupportQuestionSummary) SchemaDescription() string { return "A question of the caller." }

type SupportQuestions struct {
	Items []SupportQuestionSummary `json:"items" maxItems:"100" nullable:"false"`
}

func (SupportQuestions) SchemaDescription() string { return "The caller's newest questions first." }

type SupportQuestion struct {
	SupportQuestionSummary
	Messages []SupportMessage `json:"messages" maxItems:"200" nullable:"false" doc:"Oldest first."`
}

func (SupportQuestion) SchemaDescription() string {
	return "A question of the caller with its messages."
}

type (
	QuestionPath struct {
		ID value.ID `path:"questionId" format:"uuid" maxLength:"36" doc:"Question ID."`
	}
	askInput struct {
		app.OnceKey
		Body SupportQuestionForm
	}
	addInput struct {
		QuestionPath
		app.OnceKey
		Body SupportMessageForm
	}
	answerInput struct {
		TicketPath
		app.OnceKey
		Body SupportMessageForm
	}
)

func (h *Console) registerQuestions(c app.Contracts) {
	app.Handle(c, "unit", application.ReadQuestions, huma.Operation{
		OperationID: "listMyQuestions", Method: "GET", Path: "/questions", Summary: "List the caller's questions to Cendekia",
		Description: "Of this unit, newest first. Nobody else at the school sees them.",
	}, h.listMyQuestions)
	app.Handle(c, "unit", application.ReadQuestions, huma.Operation{
		OperationID: "getMyQuestion", Method: "GET", Path: "/questions/{questionId}", Summary: "Read a question to Cendekia",
		Description: "Somebody else's question does not exist for the caller.",
	}, h.getMyQuestion)
	app.Handle(c, "unit", application.AskQuestions, huma.Operation{
		OperationID: "askQuestion", Method: "POST", Path: "/questions", Summary: "Ask Cendekia", DefaultStatus: 201, Errors: []int{403, 409, 429},
		Description: "Gives Cendekia no access to the school's data. Problems: support-questions-off, personal-data-in-text, too-many-questions, rate-limited, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The question."},
	}, h.askQuestion)
	app.Handle(c, "unit", application.AskQuestions, huma.Operation{
		OperationID: "addToQuestion", Method: "POST", Path: "/questions/{questionId}/messages", Summary: "Write in a question again", DefaultStatus: 201, Errors: []int{403, 409, 429},
		Description: "Opens a solved question again. Problems: support-questions-off, personal-data-in-text, rate-limited, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The message."},
	}, h.addToQuestion)
	app.Handle(c, "console", "billing.support_ticket.read", huma.Operation{
		OperationID: "listTicketMessages", Method: "GET", Path: "/console/support-tickets/{ticketId}/messages", Summary: "Read the messages of a ticket",
		Description: "Only a question from the app has messages.",
	}, h.listTicketMessages)
	app.Handle(c, "console", "billing.support_ticket.update", huma.Operation{
		OperationID: "answerSupportTicket", Method: "POST", Path: "/console/support-tickets/{ticketId}/messages", Summary: "Answer a question from the app", DefaultStatus: 201, Errors: []int{409},
		Description: "The first answer is the first response. The person who asked gets a notice. Problems: personal-data-in-text, not-from-the-app, ticket-resolved, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The answer."},
	}, h.answerSupportTicket)
}

func messages(in []domain.SupportMessage) []SupportMessage {
	out := make([]SupportMessage, len(in))
	for i, m := range in {
		out[i] = SupportMessage(m)
	}
	return out
}

func summary(q domain.Question) SupportQuestionSummary {
	return SupportQuestionSummary{ID: q.ID, Subject: q.Subject, Page: q.Page, Status: q.Status, AskedAt: q.AskedAt}
}

func question(q domain.Question) SupportQuestion {
	return SupportQuestion{SupportQuestionSummary: summary(q), Messages: messages(q.Messages)}
}

func (h *Console) questions() (*application.Questions, error) {
	if h.Questions == nil {
		return nil, namedProblem(501, "not-implemented", "Fitur ini belum tersedia", nil)
	}
	return h.Questions, nil
}

func (h *Console) listMyQuestions(ctx context.Context, _ *struct{}) (*app.PrivateBody[SupportQuestions], error) {
	s, err := h.questions()
	if err != nil {
		return nil, err
	}
	found, err := s.Mine(ctx)
	if err != nil {
		return nil, questionProblem(ctx, err)
	}
	out := SupportQuestions{Items: make([]SupportQuestionSummary, len(found))}
	for i, q := range found {
		out.Items[i] = summary(q)
	}
	return app.Private(out), nil
}

func (h *Console) getMyQuestion(ctx context.Context, in *QuestionPath) (*app.PrivateBody[SupportQuestion], error) {
	s, err := h.questions()
	if err != nil {
		return nil, err
	}
	q, err := s.Get(ctx, in.ID)
	if err != nil {
		return nil, questionProblem(ctx, err)
	}
	return app.Private(question(q)), nil
}

func (h *Console) askQuestion(ctx context.Context, in *askInput) (*app.CreatedBody[SupportQuestion], error) {
	s, err := h.questions()
	if err != nil {
		return nil, err
	}
	q, again, err := s.Ask(ctx, in.Body.Subject, in.Body.Text, in.Body.Page, in.Key)
	if err != nil {
		return nil, questionProblem(ctx, err)
	}
	return app.Created(question(q), again), nil
}

func (h *Console) addToQuestion(ctx context.Context, in *addInput) (*app.CreatedBody[SupportQuestion], error) {
	s, err := h.questions()
	if err != nil {
		return nil, err
	}
	q, again, err := s.Add(ctx, in.ID, in.Body.Text, in.Key)
	if err != nil {
		return nil, questionProblem(ctx, err)
	}
	return app.Created(question(q), again), nil
}

func (h *Console) listTicketMessages(ctx context.Context, in *TicketPath) (*app.PrivateBody[SupportMessages], error) {
	if _, err := h.ticketActor(ctx); err != nil {
		return nil, err
	}
	found, err := h.Tickets.Messages(consoleContext(ctx), in.ID)
	if err != nil {
		return nil, ticketProblem(ctx, err)
	}
	return app.Private(SupportMessages{Items: messages(found)}), nil
}

func (h *Console) answerSupportTicket(ctx context.Context, in *answerInput) (*app.CreatedBody[domain.SupportTicket], error) {
	actor, err := h.ticketActor(ctx)
	if err != nil {
		return nil, err
	}
	r, again, err := h.Tickets.Answer(consoleContext(ctx), actor, in.ID, in.Key, in.Body.Text)
	if errors.Is(err, domain.ErrPersonalData) {
		return nil, personalData()
	}
	if err != nil {
		return nil, ticketProblem(ctx, err)
	}
	return app.Created(r, again), nil
}

func personalData() error {
	return app.Refusal(422, "personal-data-in-text", "Hapus dulu nomor HP, email, atau NISN dari pesan")
}

func questionProblem(ctx context.Context, err error) error {
	for _, p := range []struct {
		err         error
		status      int
		code, title string
	}{
		{domain.ErrTicketMissing, 404, "not-found", "Pertanyaan tidak ditemukan"},
		{domain.ErrQuestionsOff, 403, "support-questions-off", "Pertanyaan ke Cendekia belum dibuka"},
		{domain.ErrTooManyQuestions, 409, "too-many-questions", "Tunggu jawaban pertanyaan yang ada dulu"},
		{domain.ErrTooManyMessages, 429, "rate-limited", "Terlalu banyak pesan. Coba lagi nanti"},
		{domain.ErrTicketKey, 422, "idempotency-key-reused", "Kunci permintaan sudah digunakan"},
		{domain.ErrTicketInvalid, 422, "validation-failed", "Tulis pertanyaan lebih lengkap"},
	} {
		if errors.Is(err, p.err) {
			return app.Refusal(p.status, p.code, p.title)
		}
	}
	if errors.Is(err, domain.ErrPersonalData) {
		return personalData()
	}
	obs.ContextLogger(ctx, slog.Default()).ErrorContext(ctx, "question operation failed", "error_type", fmt.Sprintf("%T", err))
	return namedProblem(503, "service-unavailable", "Pertanyaan belum bisa diproses. Coba lagi nanti.", nil)
}
