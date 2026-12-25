package http

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// InvoiceQuery is exported because huma reads only exported embedded structs.
type InvoiceQuery struct {
	PageParams
	State string `query:"state" enum:"open,partial,overdue,paid,cancelled" doc:"Only invoices in this state."`
}

type consoleInvoiceQuery struct {
	InvoiceQuery
	FoundationID string `query:"foundationId" format:"uuid" maxLength:"36" doc:"Only this foundation's invoices."`
}

type InvoicePath struct {
	InvoiceID value.ID `path:"invoiceId" format:"uuid" maxLength:"36" doc:"Invoice ID."`
}

type foundationHeader struct {
	FoundationID value.ID `header:"X-Foundation-ID" required:"true" format:"uuid" maxLength:"36" doc:"Foundation whose permitted units are read."`
}

type foundationInvoicesInput struct {
	foundationHeader
	InvoiceQuery
}

type foundationInvoiceInput struct {
	foundationHeader
	InvoicePath
}

type previewInput struct {
	AgreementID value.ID `path:"agreementId" format:"uuid" maxLength:"36" doc:"Agreement ID."`
	FromMonth   string   `query:"fromMonth" required:"true" format:"date" maxLength:"10" doc:"First day of the first month."`
	ToMonth     string   `query:"toMonth" required:"true" format:"date" maxLength:"10" doc:"First day of the last month."`
}

type issueInput struct {
	CreationHeaders
	Body IssueInvoice
}

type cancelInvoiceInput struct {
	InvoicePath
	Body InvoiceReason
}

type payInvoiceInput struct {
	InvoicePath
	CreationHeaders
	Body RecordInvoicePayment
}

type reversePaymentInput struct {
	InvoicePath
	PaymentID value.ID `path:"paymentId" format:"uuid" maxLength:"36" doc:"The payment to take back."`
	CreationHeaders
	Body InvoiceReason
}

const invoiceRead = "billing.subscription_invoice.read"

func (h *Console) registerInvoices(c app.Contracts) {
	app.Handle(c, "unit", invoiceRead, huma.Operation{
		OperationID: "listInvoices", Method: "GET", Path: "/invoices", Summary: "List invoices of Cendekia",
		Description: "Newest first. An invoice is listed when the caller may read every unit on it.",
	}, h.listInvoices)
	app.Handle(c, "unit", invoiceRead, huma.Operation{
		OperationID: "getInvoice", Method: "GET", Path: "/invoices/{invoiceId}", Summary: "Read an invoice of Cendekia",
		Description: "With its calculation per unit and month, and its payments.",
	}, h.getInvoice)
	app.Handle(c, "foundation", invoiceRead, huma.Operation{
		OperationID: "listFoundationInvoices", Method: "GET", Path: "/foundation/invoices", Summary: "List invoices of Cendekia to a foundation",
		Description: "Newest first. An invoice is listed when the caller may read every unit on it.",
	}, func(ctx context.Context, in *foundationInvoicesInput) (*result[InvoicePage], error) {
		return h.listInvoices(ctx, &in.InvoiceQuery)
	})
	app.Handle(c, "foundation", invoiceRead, huma.Operation{
		OperationID: "getFoundationInvoice", Method: "GET", Path: "/foundation/invoices/{invoiceId}", Summary: "Read an invoice of Cendekia to a foundation",
		Description: "With its calculation per unit and month, and its payments.",
	}, func(ctx context.Context, in *foundationInvoiceInput) (*result[Invoice], error) {
		return h.getInvoice(ctx, &in.InvoicePath)
	})
	app.Handle(c, "console", invoiceRead, huma.Operation{
		OperationID: "listConsoleInvoices", Method: "GET", Path: "/console/invoices", Summary: "List invoices", Description: "Newest first.",
	}, h.listConsoleInvoices)
	app.Handle(c, "console", invoiceRead, huma.Operation{
		OperationID: "getConsoleInvoice", Method: "GET", Path: "/console/invoices/{invoiceId}", Summary: "Read an invoice",
		Description: "With its calculation per unit and month, and its payments.",
	}, h.getConsoleInvoice)
}

func (h *Console) registerInvoiceWork(c app.Contracts) {
	app.Handle(c, "console", "billing.subscription_close.read", huma.Operation{
		OperationID: "previewInvoice", Method: "GET", Path: "/console/agreements/{agreementId}/invoice-preview", Summary: "Preview an invoice",
		Description: "Counts the active students of every covered unit and prices the months. Saves nothing. Problems: month-open, " +
			"month-outside-agreement, month-billed, invoices-off.", Errors: []int{409},
	}, h.previewInvoice)
	app.Handle(c, "console", "billing.subscription_close.create", huma.Operation{
		OperationID: "issueInvoice", Method: "POST", Path: "/console/invoices", Summary: "Issue an invoice", DefaultStatus: 201, Errors: []int{409},
		Description: "Prices the months again and refuses when the total is not the one of the preview. Problems: usage-changed, nothing-to-bill, " +
			"month-open, month-outside-agreement, month-billed, invoices-off, idempotency-key-reused.",
		RequestBody: &huma.RequestBody{Description: "The preview a person accepted."},
	}, h.issueInvoice)
	app.Handle(c, "console", "billing.subscription_invoice.cancel", huma.Operation{
		OperationID: "cancelInvoice", Method: "POST", Path: "/console/invoices/{invoiceId}/cancel", Summary: "Cancel an invoice", Errors: []int{409},
		Description: "Its months can be billed again. Problems: invoice-paid, invoice-cancelled.", RequestBody: &huma.RequestBody{Description: "Why the invoice is wrong."},
	}, h.cancelInvoice)
	app.Handle(c, "console", "billing.subscription_receipt.create", huma.Operation{
		OperationID: "recordInvoicePayment", Method: "POST", Path: "/console/invoices/{invoiceId}/payments", Summary: "Record a payment", Errors: []int{409},
		Description: "Problems: payment-exceeds-due, invoice-cancelled, bank-reference-used, idempotency-key-reused.", RequestBody: &huma.RequestBody{Description: "The transfer that arrived."},
	}, h.recordInvoicePayment)
	app.Handle(c, "console", "billing.subscription_receipt.create", huma.Operation{
		OperationID: "reverseInvoicePayment", Method: "POST", Path: "/console/invoices/{invoiceId}/payments/{paymentId}/reverse", Summary: "Reverse a payment", Errors: []int{409},
		Description: "Both rows stay. Problems: payment-reversed, idempotency-key-reused.", RequestBody: &huma.RequestBody{Description: "Why the payment is wrong."},
	}, h.reverseInvoicePayment)
}

func (h *Console) listInvoices(ctx context.Context, in *InvoiceQuery) (*result[InvoicePage], error) {
	return h.invoicePage(ctx, application.InvoiceFilter{State: in.State, Cursor: in.Cursor, Limit: int(in.Limit)})
}

func (h *Console) listConsoleInvoices(ctx context.Context, in *consoleInvoiceQuery) (*result[InvoicePage], error) {
	f := application.InvoiceFilter{State: in.State, Cursor: in.Cursor, Limit: int(in.Limit)}
	if in.FoundationID != "" {
		id, err := value.ParseID(in.FoundationID)
		if err != nil {
			return nil, invoiceProblem(ctx, domain.FieldError{Field: "foundationId", Message: "Yayasan tidak dikenal"})
		}
		f.Foundation = &id
	}
	return h.invoicePage(consoleContext(ctx), f)
}

func (h *Console) invoicePage(ctx context.Context, f application.InvoiceFilter) (*result[InvoicePage], error) {
	if h.Invoices == nil {
		return nil, invoiceProblem(ctx, domain.ErrInvoicesUnavailable)
	}
	page, err := h.Invoices.List(ctx, f)
	if err != nil {
		return nil, invoiceProblem(ctx, err)
	}
	out := InvoicePage{Items: make([]InvoiceSummary, len(page.Items))}
	for i, row := range page.Items {
		out.Items[i] = invoiceSummary(row)
	}
	if page.NextCursor != "" {
		out.NextCursor = &page.NextCursor
	}
	return &result[InvoicePage]{Body: out}, nil
}

func (h *Console) getInvoice(ctx context.Context, in *InvoicePath) (*result[Invoice], error) {
	return h.invoice(ctx, func(s *application.Invoices) (domain.Invoice, error) { return s.Get(ctx, in.InvoiceID) })
}

func (h *Console) getConsoleInvoice(ctx context.Context, in *InvoicePath) (*result[Invoice], error) {
	ctx = consoleContext(ctx)
	return h.invoice(ctx, func(s *application.Invoices) (domain.Invoice, error) { return s.Get(ctx, in.InvoiceID) })
}

func (h *Console) previewInvoice(ctx context.Context, in *previewInput) (*result[InvoicePreview], error) {
	ctx = consoleContext(ctx)
	from, fromErr := value.ParseDate(in.FromMonth)
	to, toErr := value.ParseDate(in.ToMonth)
	if fromErr != nil || toErr != nil {
		return nil, invoiceProblem(ctx, domain.FieldError{Field: "toMonth", Message: "Pilih bulan awal dan akhir"})
	}
	if h.Invoices == nil {
		return nil, invoiceProblem(ctx, domain.ErrInvoicesUnavailable)
	}
	i, err := h.Invoices.Preview(ctx, application.InvoiceRequest{Agreement: in.AgreementID, From: from, To: to})
	if err != nil {
		return nil, invoiceProblem(ctx, err)
	}
	return &result[InvoicePreview]{Body: InvoicePreview{FoundationName: i.FoundationName, Reference: i.Reference, PlanName: i.PlanName, Total: int64(i.Total), Lines: invoiceLines(i.Lines)}}, nil
}

func (h *Console) issueInvoice(ctx context.Context, in *issueInput) (*result[Invoice], error) {
	ctx = consoleContext(ctx)
	return h.invoice(ctx, func(s *application.Invoices) (domain.Invoice, error) {
		return s.Issue(ctx, application.IssueRequest{
			InvoiceRequest: application.InvoiceRequest{Agreement: in.Body.AgreementID, From: in.Body.FromMonth, To: in.Body.ToMonth},
			DueOn:          in.Body.DueOn, Total: value.Rupiah(in.Body.Total), Key: in.Key,
		})
	})
}

func (h *Console) cancelInvoice(ctx context.Context, in *cancelInvoiceInput) (*result[Invoice], error) {
	ctx = consoleContext(ctx)
	return h.invoice(ctx, func(s *application.Invoices) (domain.Invoice, error) {
		return s.Cancel(ctx, in.InvoiceID, in.Body.Reason)
	})
}

func (h *Console) recordInvoicePayment(ctx context.Context, in *payInvoiceInput) (*result[Invoice], error) {
	ctx = consoleContext(ctx)
	return h.invoice(ctx, func(s *application.Invoices) (domain.Invoice, error) {
		return s.Pay(ctx, in.InvoiceID, value.Rupiah(in.Body.Amount), in.Body.ReceivedOn, in.Body.BankReference, in.Key)
	})
}

func (h *Console) reverseInvoicePayment(ctx context.Context, in *reversePaymentInput) (*result[Invoice], error) {
	ctx = consoleContext(ctx)
	return h.invoice(ctx, func(s *application.Invoices) (domain.Invoice, error) {
		return s.Reverse(ctx, in.InvoiceID, in.PaymentID, in.Body.Reason, in.Key)
	})
}

func (h *Console) invoice(ctx context.Context, do func(*application.Invoices) (domain.Invoice, error)) (*result[Invoice], error) {
	if h.Invoices == nil {
		return nil, invoiceProblem(ctx, domain.ErrInvoicesUnavailable)
	}
	i, err := do(h.Invoices)
	if err != nil {
		return nil, invoiceProblem(ctx, err)
	}
	return &result[Invoice]{Body: invoiceBody(i)}, nil
}

var invoiceProblems = []struct {
	err         error
	status      int
	code, title string
}{
	{domain.ErrInvoicesUnavailable, 501, "not-implemented", "Fitur ini belum tersedia"},
	{domain.ErrInvoicesOff, 409, "invoices-off", "Tagihan belum diaktifkan untuk salah satu unit"},
	{domain.ErrInvoiceNotFound, 404, "not-found", "Tagihan tidak ditemukan"},
	{domain.ErrAgreementUnknown, 404, "not-found", "Perjanjian tidak ditemukan"},
	{domain.ErrPaymentNotFound, 404, "not-found", "Pembayaran tidak ditemukan"},
	{domain.ErrMonthOpen, 409, "month-open", "Bulan itu belum selesai, jadi belum bisa ditagih"},
	{domain.ErrMonthOutside, 409, "month-outside-agreement", "Bulan itu di luar masa perjanjian"},
	{domain.ErrMonthBilled, 409, "month-billed", "Ada bulan yang sudah ditagih"},
	{domain.ErrUsageChanged, 409, "usage-changed", "Jumlah tagihan berubah. Hitung ulang sebelum menerbitkan."},
	{domain.ErrNothingToBill, 409, "nothing-to-bill", "Tidak ada yang perlu ditagih pada bulan itu"},
	{domain.ErrInvoiceTooLarge, 422, "amount-too-large", "Jumlah tagihan terlalu besar"},
	{domain.ErrInvoicePaid, 409, "invoice-paid", "Tagihan sudah punya pembayaran. Batalkan pembayarannya dulu."},
	{domain.ErrInvoiceCancelled, 409, "invoice-cancelled", "Tagihan ini sudah dibatalkan"},
	{domain.ErrPaymentExceedsDue, 409, "payment-exceeds-due", "Jumlahnya melebihi sisa tagihan"},
	{domain.ErrPaymentReversed, 409, "payment-reversed", "Pembayaran ini sudah dibatalkan"},
	{domain.ErrBankReferenceUsed, 409, "bank-reference-used", "Referensi transfer ini sudah dicatat"},
	{domain.ErrKeyReused, 422, "idempotency-key-reused", "Kunci permintaan sudah digunakan"},
	{domain.ErrPlanNotFound, 404, "plan-not-found", "Paket tidak ditemukan"},
	{domain.ErrInvalidCursor, 422, "invalid-cursor", "Muat ulang daftar tagihan"},
}

func invoiceProblem(ctx context.Context, err error) error {
	var field domain.FieldError
	if errors.As(err, &field) {
		return &app.ProblemDetails{Status: 422, Type: problemPrefix + "validation-failed", Title: "Periksa isian", Errors: []app.ProblemDetail{{Location: "body." + field.Field, Message: field.Message}}}
	}
	for _, p := range invoiceProblems {
		if errors.Is(err, p.err) {
			return namedProblem(p.status, p.code, p.title, nil)
		}
	}
	obs.ContextLogger(ctx, slog.Default()).ErrorContext(ctx, "invoice operation failed", "error_type", fmt.Sprintf("%T", err))
	return namedProblem(503, "service-unavailable", "Tagihan belum bisa diproses. Coba lagi nanti.", nil)
}
