package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// IdentityCard is the state of somebody's newest card.
type IdentityCard struct {
	ID         value.ID  `json:"id" format:"uuid" maxLength:"36" doc:"Card ID."`
	HolderKind string    `json:"holderKind" enum:"student,staff" doc:"Whose card it is."`
	HolderID   value.ID  `json:"holderId" format:"uuid" maxLength:"36" doc:"Student or staff ID."`
	Blocked    *string   `json:"blockedReason,omitempty" enum:"lost,damaged,misuse,holder_left" doc:"Why the card no longer works. Absent while it does."`
	IssuedAt   time.Time `json:"issuedAt" format:"date-time" doc:"When the card was issued."`
	Version    int32     `json:"version" format:"int32" minimum:"1" maximum:"2147483647" doc:"Version to send in If-Match."`
}

// IdentityCardList is the newest card of each requested holder who has one.
type IdentityCardList struct {
	Items []IdentityCard `json:"items" maxItems:"100" nullable:"false" doc:"Cards, one per holder."`
}

// PrintableCard is a working card with the code its QR holds.
type PrintableCard struct {
	Card IdentityCard `json:"card" doc:"The card."`
	Code string       `json:"code" minLength:"26" maxLength:"26" pattern:"^[A-Z2-7]{26}$" doc:"Random code. The QR holds CDK1: and this code." example:"ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
}

// PrintableCardList holds the cards to print.
type PrintableCardList struct {
	Items []PrintableCard `json:"items" maxItems:"100" nullable:"false" doc:"Working cards. A holder who left the unit has none."`
}

// IssueCardsRequest names who gets a card.
type IssueCardsRequest struct {
	HolderKind string     `json:"holderKind" enum:"student,staff" doc:"Whose cards to issue."`
	HolderIDs  []value.ID `json:"holderIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"100" nullable:"false" doc:"Student or staff IDs."`
}

// StopCardRequest says why a card must stop working.
type StopCardRequest struct {
	Reason string `json:"reason" enum:"lost,damaged,misuse" doc:"Why the card stops working." example:"lost"`
}

type (
	listCardsInput struct {
		HolderKind string     `query:"holderKind" required:"true" enum:"student,staff" doc:"Whose cards to read."`
		HolderIDs  []value.ID `query:"holderId,explode" format:"uuid" maxLength:"36" required:"true" minItems:"1" maxItems:"100" doc:"Student or staff IDs."`
	}
	issueCardsInput struct{ Body IssueCardsRequest }
	// CardPath names one card.
	CardPath struct {
		CardID value.ID `path:"cardId" format:"uuid" maxLength:"36" doc:"Card ID."`
	}
	stopCardInput struct {
		CardPath
		VersionHeaders
		Body StopCardRequest
	}
)

func (h *Students) registerCards(c app.Contracts) {
	app.Handle[listCardsInput, result[IdentityCardList]](c, "unit", "people.card.read", huma.Operation{
		OperationID: "listIdentityCards", Method: "GET", Path: "/cards", Summary: "Read the newest card of some students or staff",
		Description: "Somebody without a card is left out. The codes stay out of the answer. Problems: cards-off.", Errors: []int{409},
	}, h.listCards)
	app.Handle[issueCardsInput, result[PrintableCardList]](c, "unit", "people.card.create", huma.Operation{
		OperationID: "issueIdentityCards", Method: "POST", Path: "/cards", Summary: "Issue missing cards and read them for printing", DefaultStatus: 200,
		Description: "A working card stays as it is, so repeating the call changes nothing. Somebody who left the unit is left out. The read is audited. Problems: cards-off.",
		Errors:      []int{409}, RequestBody: &huma.RequestBody{Description: "Who gets a card."},
	}, h.issueCards)
	app.Handle[stopCardInput, result[IdentityCard]](c, "unit", "people.card.block", huma.Operation{
		OperationID: "blockIdentityCard", Method: "POST", Path: "/cards/{cardId}/block", Summary: "Block a card",
		Description: "A blocked card never works again. Problems: cards-off, card-blocked.", Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Why it is blocked."},
	}, h.blockCard)
	app.Handle[stopCardInput, result[PrintableCard]](c, "unit", "people.card.replace", huma.Operation{
		OperationID: "replaceIdentityCard", Method: "POST", Path: "/cards/{cardId}/replace", Summary: "Block a card and issue the next one",
		Description: "Both happen or neither. Problems: cards-off, card-blocked, card-holder-left.", Errors: versioned(), RequestBody: &huma.RequestBody{Description: "Why it is replaced."},
	}, h.replaceCard)
}

func cardBody(c domain.Card) IdentityCard {
	return IdentityCard{ID: c.ID, HolderKind: c.Kind, HolderID: c.Holder, Blocked: optional(c.Reason()), IssuedAt: c.IssuedAt, Version: c.Version}
}

func (h *Students) allowCards(ctx context.Context, permission string, write bool) error {
	if h.Cards == nil {
		return studentError(application.ErrUnavailable)
	}
	return h.allowUnit(ctx, permission, write)
}

func (h *Students) listCards(ctx context.Context, in *listCardsInput) (*result[IdentityCardList], error) {
	if err := h.allowCards(ctx, "people.card.read", false); err != nil {
		return nil, err
	}
	rows, err := h.Cards.List(ctx, in.HolderKind, in.HolderIDs)
	if err != nil {
		return nil, studentError(err)
	}
	out := &result[IdentityCardList]{Body: IdentityCardList{Items: make([]IdentityCard, len(rows))}}
	for i, c := range rows {
		out.Body.Items[i] = cardBody(c)
	}
	return out, nil
}

func (h *Students) issueCards(ctx context.Context, in *issueCardsInput) (*result[PrintableCardList], error) {
	if err := h.allowCards(ctx, "people.card.create", true); err != nil {
		return nil, err
	}
	rows, err := h.Cards.Issue(ctx, in.Body.HolderKind, in.Body.HolderIDs)
	if err != nil {
		return nil, studentError(err)
	}
	out, err := h.printable(ctx, "issueIdentityCards", rows)
	if err != nil {
		return nil, err
	}
	return &result[PrintableCardList]{Body: PrintableCardList{Items: out}}, nil
}

// printable records who read the codes before they leave the server.
func (h *Students) printable(ctx context.Context, operation string, rows []domain.Card) ([]PrintableCard, error) {
	out, ids := make([]PrintableCard, len(rows)), make([]value.ID, len(rows))
	var count int32
	for i, c := range rows {
		out[i], ids[i] = PrintableCard{Card: cardBody(c), Code: c.Code}, c.ID
		count++
	}
	if count > 0 && h.Audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "print", TargetType: "people.card", TargetIDs: ids, TargetCount: count}) != nil {
		return nil, studentError(application.ErrAudit)
	}
	return out, nil
}

func (h *Students) blockCard(ctx context.Context, in *stopCardInput) (*result[IdentityCard], error) {
	if err := h.allowCards(ctx, "people.card.block", true); err != nil {
		return nil, err
	}
	c, err := h.Cards.Block(ctx, in.CardID, version(in.IfMatch), in.Body.Reason)
	if err != nil {
		return nil, studentError(err)
	}
	return &result[IdentityCard]{Body: cardBody(c)}, nil
}

func (h *Students) replaceCard(ctx context.Context, in *stopCardInput) (*result[PrintableCard], error) {
	if err := h.allowCards(ctx, "people.card.replace", true); err != nil {
		return nil, err
	}
	c, err := h.Cards.Replace(ctx, in.CardID, version(in.IfMatch), in.Body.Reason)
	if err != nil {
		return nil, studentError(err)
	}
	out, err := h.printable(ctx, "replaceIdentityCard", []domain.Card{c})
	if err != nil {
		return nil, err
	}
	return &result[PrintableCard]{Body: out[0]}, nil
}
