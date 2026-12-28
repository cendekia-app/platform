package application

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type FeeEmpty struct {
}

type FeePlanQuery struct {
	Limit        int32    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor       string   `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	SchoolYearID value.ID `query:"schoolYearId" maxLength:"36" format:"uuid"`
	Status       string   `query:"status" maxLength:"9" enum:"draft,published,archived"`
}

type FeeReliefQuery struct {
	Limit     int32    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor    string   `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	FeePlanID value.ID `query:"feePlanId" maxLength:"36" format:"uuid"`
	StudentID value.ID `query:"studentId" maxLength:"36" format:"uuid"`
	Status    string   `query:"status" maxLength:"17" enum:"proposed,approved,rejected,partially_revoked,revoked" doc:"proposed also lists reliefs whose revocation waits for a decision."`
}

type FeeOpeningBatchQuery struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	Status string `query:"status" maxLength:"8" enum:"proposed,approved,rejected"`
}

type FeeInvoiceQuery struct {
	Limit        int32    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor       string   `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	StudentID    value.ID `query:"studentId" maxLength:"36" format:"uuid"`
	SchoolYearID value.ID `query:"schoolYearId" maxLength:"36" format:"uuid"`
	BillRunID    value.ID `query:"billRunId" maxLength:"36" format:"uuid"`
	Kind         string   `query:"kind" maxLength:"14" enum:"spp,admission,reenrolment,activity,opening_arrear"`
	AsOf         string   `query:"asOf" maxLength:"10" format:"date"`
	Status       string   `query:"status" maxLength:"7" enum:"open,partial,paid,waived"`
	Owing        string   `query:"owing" maxLength:"7" enum:"any,overdue" doc:"Only bills with a balance, or only those past their due date."`
}

type FeePaymentQuery struct {
	Limit        int32    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor       string   `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	FeeInvoiceID value.ID `query:"feeInvoiceId" maxLength:"36" format:"uuid"`
	StudentID    value.ID `query:"studentId" maxLength:"36" format:"uuid"`
	SessionID    value.ID `query:"sessionId" maxLength:"36" format:"uuid"`
}

type FeeReceiptQuery struct {
	Limit     int32    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor    string   `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	Kind      string   `query:"kind" maxLength:"21" enum:"payment,contribution,payment_reversal,contribution_reversal,invoice_credit,payment_refund"`
	StudentID value.ID `query:"studentId" maxLength:"36" format:"uuid"`
}

type FeeCorrectionQuery struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor string `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	Status string `query:"status" maxLength:"20" enum:"proposed,approved,rejected,awaiting_replacement" doc:"awaiting_replacement lists approved corrections whose money still has to be recorded on the right bill."`
}

type FeeAgingQuery struct {
	AsOf         string   `query:"asOf" maxLength:"10" format:"date"`
	SchoolYearID value.ID `query:"schoolYearId" maxLength:"36" format:"uuid"`
}

type FeeMonthlySummaryQuery struct {
	Month        string   `query:"month" required:"true" maxLength:"7" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	SchoolYearID value.ID `query:"schoolYearId" maxLength:"36" format:"uuid"`
}

type GuardianFeeQuery struct {
	Limit     int32    `query:"limit" minimum:"1" maximum:"200" default:"50"`
	Cursor    string   `query:"cursor" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$"`
	StudentID value.ID `query:"studentId" maxLength:"36" format:"uuid"`
}

type FeePlanScope struct {
	GradeLevelIDs    []value.ID `json:"gradeLevelIds,omitempty" minItems:"1" maxItems:"20" maxLength:"36" format:"uuid" uniqueItems:"true"`
	AdmissionYearIDs []value.ID `json:"admissionYearIds,omitempty" minItems:"1" maxItems:"20" maxLength:"36" format:"uuid" uniqueItems:"true"`
}

type FeeInstallmentTerm struct {
	Code          string       `json:"code" maxLength:"7" pattern:"^term_(0[1-9]|1[0-2])$"`
	Amount        value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	EligibilityOn string       `json:"eligibilityOn" maxLength:"10" format:"date"`
	DueOn         string       `json:"dueOn" maxLength:"10" format:"date"`
}

type FeeSchedule struct {
	OpensOn        string               `json:"opensOn" maxLength:"10" format:"date"`
	ClosesOn       string               `json:"closesOn" maxLength:"10" format:"date"`
	EligibilityOn  *string              `json:"eligibilityOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
	DueOn          *string              `json:"dueOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
	EligibilityDay *int32               `json:"eligibilityDay,omitempty" nullable:"false" minimum:"1" maximum:"28"`
	DueDay         *int32               `json:"dueDay,omitempty" nullable:"false" minimum:"1" maximum:"28"`
	Installments   []FeeInstallmentTerm `json:"installments,omitempty" minItems:"2" maxItems:"12"`
}

type FeePlanCreate struct {
	SchoolYearID value.ID      `json:"schoolYearId" maxLength:"36" format:"uuid"`
	FeeCode      string        `json:"feeCode" minLength:"2" maxLength:"48" pattern:"^[a-z][a-z0-9_]+$"`
	Kind         string        `json:"kind" maxLength:"12" enum:"spp,admission,reenrolment,activity"`
	Title        string        `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Amount       value.Rupiah  `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	TargetScope  *FeePlanScope `json:"targetScope,omitempty" nullable:"false"`
	Schedule     FeeSchedule   `json:"schedule"`
}

type FeePlanPatch struct {
	Title       *string       `json:"title,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Amount      *value.Rupiah `json:"amount,omitempty" nullable:"false" minimum:"1" maximum:"100000000" format:"int64"`
	TargetScope *FeePlanScope `json:"targetScope,omitempty" nullable:"false"`
	Schedule    *FeeSchedule  `json:"schedule,omitempty" nullable:"false"`
}

type FeePlan struct {
	ID           value.ID      `json:"id" maxLength:"36" format:"uuid"`
	SchoolYearID value.ID      `json:"schoolYearId" maxLength:"36" format:"uuid"`
	FeeCode      string        `json:"feeCode" minLength:"2" maxLength:"48" pattern:"^[a-z][a-z0-9_]+$"`
	Kind         string        `json:"kind" maxLength:"12" enum:"spp,admission,reenrolment,activity"`
	Title        string        `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Amount       value.Rupiah  `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	TargetScope  *FeePlanScope `json:"targetScope,omitempty" nullable:"false"`
	Schedule     FeeSchedule   `json:"schedule"`
	Status       string        `json:"status" maxLength:"9" enum:"draft,published,archived"`
	Version      int32         `json:"version" minimum:"1" maximum:"2147483647"`
	CreatedAt    time.Time     `json:"createdAt" maxLength:"35"`
	PublishedOn  *string       `json:"publishedOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
	ArchivedOn   *string       `json:"archivedOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
}

type FeeReliefTerms struct {
	Mode        string        `json:"mode" maxLength:"6" enum:"amount,rate,waiver"`
	Amount      *value.Rupiah `json:"amount,omitempty" nullable:"false" minimum:"1" maximum:"100000000" format:"int64"`
	BasisPoints *int32        `json:"basisPoints,omitempty" nullable:"false" minimum:"1" maximum:"10000"`
}

type FeeReliefCreate struct {
	FeePlanID         value.ID       `json:"feePlanId" maxLength:"36" format:"uuid"`
	StudentID         value.ID       `json:"studentId" maxLength:"36" format:"uuid"`
	FromOccurrence    string         `json:"fromOccurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	ThroughOccurrence string         `json:"throughOccurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	Reason            string         `json:"reason" maxLength:"11" enum:"sibling,orphan,scholarship,kip_pip,other"`
	EvidenceReference string         `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	Terms             FeeReliefTerms `json:"terms"`
}

type FeeReliefRevokeCreate struct {
	EffectiveFromOccurrence string `json:"effectiveFromOccurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	Reason                  string `json:"reason" maxLength:"20" enum:"eligibility_ended,sibling_left,policy_change,administrative_error"`
	EvidenceReference       string `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
}

type FeeRelief struct {
	StudentDisplay              *string        `json:"studentDisplay,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$" doc:"Left out when the pupil's data may not be used."`
	ID                          value.ID       `json:"id" maxLength:"36" format:"uuid"`
	FeePlanID                   value.ID       `json:"feePlanId" maxLength:"36" format:"uuid"`
	StudentID                   value.ID       `json:"studentId" maxLength:"36" format:"uuid"`
	FromOccurrence              string         `json:"fromOccurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	ThroughOccurrence           string         `json:"throughOccurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	Reason                      string         `json:"reason" maxLength:"11" enum:"sibling,orphan,scholarship,kip_pip,other"`
	EvidenceReference           string         `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	Terms                       FeeReliefTerms `json:"terms"`
	Status                      string         `json:"status" maxLength:"17" enum:"proposed,approved,rejected,partially_revoked,revoked"`
	Version                     int32          `json:"version" minimum:"1" maximum:"2147483647"`
	CreatedAt                   time.Time      `json:"createdAt" maxLength:"35"`
	DecisionReason              *string        `json:"decisionReason,omitempty" nullable:"false" maxLength:"21" enum:"evidence_confirmed,evidence_insufficient,duplicate,policy_mismatch"`
	RevocationStatus            *string        `json:"revocationStatus,omitempty" nullable:"false" maxLength:"8" enum:"proposed,approved,rejected"`
	RevokedFromOccurrence       *string        `json:"revokedFromOccurrence,omitempty" nullable:"false" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	RevocationReason            *string        `json:"revocationReason,omitempty" nullable:"false" maxLength:"20" enum:"eligibility_ended,sibling_left,policy_change,administrative_error"`
	RevocationEvidenceReference *string        `json:"revocationEvidenceReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
}

type FeeDecision struct {
	Decision       string `json:"decision" maxLength:"7" enum:"approve,reject"`
	DecisionReason string `json:"decisionReason" maxLength:"21" enum:"evidence_confirmed,evidence_insufficient,duplicate,policy_mismatch"`
}

type FeeBillSelection struct {
	FeePlanID     value.ID   `json:"feePlanId" maxLength:"36" format:"uuid"`
	Occurrence    string     `json:"occurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	ScopeMode     string     `json:"scopeMode" maxLength:"13" enum:"plan_eligible,class_groups,students"`
	ClassGroupIDs []value.ID `json:"classGroupIds,omitempty" minItems:"1" maxItems:"100" maxLength:"36" format:"uuid" uniqueItems:"true"`
	StudentIDs    []value.ID `json:"studentIds,omitempty" minItems:"1" maxItems:"2000" maxLength:"36" format:"uuid" uniqueItems:"true"`
	DueOn         *string    `json:"dueOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
}

type FeeBillIssue struct {
	FeePlanID     value.ID `json:"feePlanId" maxLength:"36" format:"uuid"`
	Occurrence    string   `json:"occurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	PreviewID     value.ID `json:"previewId" maxLength:"36" format:"uuid"`
	PreviewDigest string   `json:"previewDigest" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
}

type FeeBillRunResume struct {
	PreviewID     *value.ID `json:"previewId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	PreviewDigest *string   `json:"previewDigest,omitempty" nullable:"false" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
}

type FeeBillPreviewRow struct {
	StudentID      value.ID      `json:"studentId" maxLength:"36" format:"uuid"`
	StudentDisplay *string       `json:"studentDisplay,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$" doc:"Left out when the pupil's data may not be used."`
	RowStatus      string        `json:"rowStatus" maxLength:"18" enum:"eligible,not_eligible,already_billed,processing_refused"`
	LateJoiner     *bool         `json:"lateJoiner,omitempty" nullable:"false"`
	GrossAmount    *value.Rupiah `json:"grossAmount,omitempty" nullable:"false" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ReliefAmount   *value.Rupiah `json:"reliefAmount,omitempty" nullable:"false" minimum:"0" maximum:"9007199254740991" format:"int64"`
	NetAmount      *value.Rupiah `json:"netAmount,omitempty" nullable:"false" minimum:"0" maximum:"9007199254740991" format:"int64"`
}

type FeeBillPreview struct {
	PreviewID              value.ID            `json:"previewId" maxLength:"36" format:"uuid"`
	PreviewDigest          string              `json:"previewDigest" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
	ExpiresAt              time.Time           `json:"expiresAt" maxLength:"35"`
	EligibleOn             string              `json:"eligibleOn" maxLength:"10" format:"date"`
	DueOn                  string              `json:"dueOn" maxLength:"10" format:"date"`
	Ready                  bool                `json:"ready"`
	TotalEligibleCount     int32               `json:"totalEligibleCount" minimum:"0" maximum:"2147483647"`
	AlreadyBilledCount     int32               `json:"alreadyBilledCount" minimum:"0" maximum:"2147483647"`
	NotEligibleCount       int32               `json:"notEligibleCount" minimum:"0" maximum:"2147483647"`
	ProcessingRefusedCount int32               `json:"processingRefusedCount" minimum:"0" maximum:"2147483647"`
	TotalNetAmount         value.Rupiah        `json:"totalNetAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ChunkCount             int32               `json:"chunkCount" minimum:"0" maximum:"2147483647"`
	Rows                   []FeeBillPreviewRow `json:"rows" minItems:"0" maxItems:"2000"`
	OpenRun                *FeeBillRun         `json:"openRun,omitempty" nullable:"false" doc:"The unfinished run for the same plan and period. Resume it with this preview instead of issuing a new one."`
}

type FeeBillRun struct {
	ID                 value.ID     `json:"id" maxLength:"36" format:"uuid"`
	FeePlanID          value.ID     `json:"feePlanId" maxLength:"36" format:"uuid"`
	Occurrence         string       `json:"occurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	Status             string       `json:"status" maxLength:"9" enum:"running,completed,paused,failed"`
	TotalChunks        int32        `json:"totalChunks" minimum:"0" maximum:"2147483647"`
	CompletedChunks    int32        `json:"completedChunks" minimum:"0" maximum:"2147483647"`
	TotalEligibleCount int32        `json:"totalEligibleCount" minimum:"0" maximum:"2147483647"`
	IssuedCount        int32        `json:"issuedCount" minimum:"0" maximum:"2147483647"`
	SkippedCount       int32        `json:"skippedCount" minimum:"0" maximum:"2147483647"`
	BilledAmount       value.Rupiah `json:"billedAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	PostedOn           string       `json:"postedOn" maxLength:"10" format:"date"`
	PauseReason        *string      `json:"pauseReason,omitempty" nullable:"false" maxLength:"18" enum:"transient_failure,state_changed"`
	InvoiceIDs         []value.ID   `json:"invoiceIds,omitempty" minItems:"0" maxItems:"2000" maxLength:"36" format:"uuid" uniqueItems:"true"`
	Version            int32        `json:"version" minimum:"1" maximum:"2147483647"`
}

type FeeEarlyIssueCreate struct {
	FeePlanID                value.ID `json:"feePlanId" maxLength:"36" format:"uuid"`
	StudentID                value.ID `json:"studentId" maxLength:"36" format:"uuid"`
	Occurrences              []string `json:"occurrences" minItems:"1" maxItems:"12" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$" uniqueItems:"true"`
	RefundPolicyAcknowledged bool     `json:"refundPolicyAcknowledged"`
}

type FeeEarlyIssueResult struct {
	FeePlanID    value.ID     `json:"feePlanId" maxLength:"36" format:"uuid"`
	StudentID    value.ID     `json:"studentId" maxLength:"36" format:"uuid"`
	PostedOn     string       `json:"postedOn" maxLength:"10" format:"date"`
	BilledAmount value.Rupiah `json:"billedAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	InvoiceIDs   []value.ID   `json:"invoiceIds" minItems:"1" maxItems:"12" maxLength:"36" format:"uuid" uniqueItems:"true"`
}

type FeeOpeningArrearRowInput struct {
	StudentID       value.ID     `json:"studentId" maxLength:"36" format:"uuid"`
	SchoolYearID    value.ID     `json:"schoolYearId" maxLength:"36" format:"uuid"`
	UnderlyingKind  string       `json:"underlyingKind" maxLength:"12" enum:"spp,admission,reenrolment,activity"`
	Label           string       `json:"label" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	LegacyReference string       `json:"legacyReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	OriginalDueOn   string       `json:"originalDueOn" maxLength:"10" format:"date"`
	Amount          value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
}

type FeeOpeningPreviewCreate struct {
	CutoffOn string                     `json:"cutoffOn" maxLength:"10" format:"date"`
	Rows     []FeeOpeningArrearRowInput `json:"rows" minItems:"1" maxItems:"200"`
}

type FeeOpeningPreviewRow struct {
	StudentID       value.ID     `json:"studentId" maxLength:"36" format:"uuid"`
	LegacyReference string       `json:"legacyReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	RowStatus       string       `json:"rowStatus" maxLength:"20" enum:"valid,not_found,duplicate_reference,kind_not_authorised,processing_refused,invalid_date"`
	Amount          value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
}

type FeeOpeningPreview struct {
	PreviewID     value.ID               `json:"previewId" maxLength:"36" format:"uuid"`
	PreviewDigest string                 `json:"previewDigest" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
	ExpiresAt     time.Time              `json:"expiresAt" maxLength:"35"`
	CutoffOn      string                 `json:"cutoffOn" maxLength:"10" format:"date"`
	Ready         bool                   `json:"ready"`
	TotalAmount   value.Rupiah           `json:"totalAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	Rows          []FeeOpeningPreviewRow `json:"rows" minItems:"1" maxItems:"200"`
}

type FeeOpeningBatchCreate struct {
	CutoffOn          string                     `json:"cutoffOn" maxLength:"10" format:"date"`
	EvidenceReference string                     `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	PreviewID         value.ID                   `json:"previewId" maxLength:"36" format:"uuid"`
	PreviewDigest     string                     `json:"previewDigest" minLength:"43" maxLength:"43" pattern:"^[A-Za-z0-9_-]+$"`
	Rows              []FeeOpeningArrearRowInput `json:"rows" minItems:"1" maxItems:"200"`
}

type FeeOpeningBatchRow struct {
	StudentDisplay  *string      `json:"studentDisplay,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$" doc:"Left out when the pupil's data may not be used."`
	UnderlyingKind  string       `json:"underlyingKind" maxLength:"12" enum:"spp,admission,reenrolment,activity"`
	Label           string       `json:"label" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	LegacyReference string       `json:"legacyReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	OriginalDueOn   string       `json:"originalDueOn" maxLength:"10" format:"date"`
	Amount          value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
}

type FeeOpeningBatch struct {
	Rows              []FeeOpeningBatchRow `json:"rows" minItems:"0" maxItems:"200" doc:"Each debt, so the principal knows what an approval posts."`
	ID                value.ID             `json:"id" maxLength:"36" format:"uuid"`
	CutoffOn          string               `json:"cutoffOn" maxLength:"10" format:"date"`
	EvidenceReference string               `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	RowCount          int32                `json:"rowCount" minimum:"0" maximum:"2147483647"`
	TotalAmount       value.Rupiah         `json:"totalAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	Status            string               `json:"status" maxLength:"8" enum:"proposed,approved,rejected"`
	DecisionReason    *string              `json:"decisionReason,omitempty" nullable:"false" maxLength:"21" enum:"evidence_confirmed,evidence_insufficient,duplicate,policy_mismatch"`
	PostedOn          *string              `json:"postedOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
	Version           int32                `json:"version" minimum:"1" maximum:"2147483647"`
	CreatedAt         time.Time            `json:"createdAt" maxLength:"35"`
}

type FeeInvoice struct {
	ID                  value.ID     `json:"id" maxLength:"36" format:"uuid"`
	StudentID           value.ID     `json:"studentId" maxLength:"36" format:"uuid"`
	StudentDisplay      string       `json:"studentDisplay" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	SchoolYearID        value.ID     `json:"schoolYearId" maxLength:"36" format:"uuid"`
	FeePlanID           *value.ID    `json:"feePlanId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	OpeningBatchID      *value.ID    `json:"openingBatchId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	LegacyReference     *string      `json:"legacyReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	FeeCode             string       `json:"feeCode" minLength:"2" maxLength:"48" pattern:"^[a-z][a-z0-9_]+$"`
	Title               string       `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Kind                string       `json:"kind" maxLength:"14" enum:"spp,admission,reenrolment,activity,opening_arrear"`
	Occurrence          string       `json:"occurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	EligibleOn          string       `json:"eligibleOn" maxLength:"10" format:"date"`
	ScheduledEligibleOn *string      `json:"scheduledEligibleOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
	IssuedOn            string       `json:"issuedOn" maxLength:"10" format:"date"`
	PostedOn            string       `json:"postedOn" maxLength:"10" format:"date"`
	DueOn               string       `json:"dueOn" maxLength:"10" format:"date"`
	AsOf                string       `json:"asOf" maxLength:"10" format:"date"`
	EarlyIssued         bool         `json:"earlyIssued"`
	GrossAmount         value.Rupiah `json:"grossAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ReliefAmount        value.Rupiah `json:"reliefAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CreditAmount        value.Rupiah `json:"creditAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	PaidAmount          value.Rupiah `json:"paidAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	Balance             value.Rupiah `json:"balance" minimum:"0" maximum:"9007199254740991" format:"int64"`
	OverdueDays         int32        `json:"overdueDays" minimum:"0" maximum:"2147483647"`
	Status              string       `json:"status" maxLength:"7" enum:"open,partial,paid,waived"`
	Version             int32        `json:"version" minimum:"1" maximum:"2147483647"`
}

type GuardianFeeInvoice struct {
	ID             value.ID     `json:"id" maxLength:"36" format:"uuid"`
	StudentID      value.ID     `json:"studentId" maxLength:"36" format:"uuid"`
	StudentDisplay string       `json:"studentDisplay" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	SchoolYearID   value.ID     `json:"schoolYearId" maxLength:"36" format:"uuid"`
	Title          string       `json:"title" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Kind           string       `json:"kind" maxLength:"14" enum:"spp,admission,reenrolment,activity,opening_arrear"`
	Occurrence     string       `json:"occurrence" maxLength:"7" pattern:"^(once|[0-9]{4}-(0[1-9]|1[0-2])|term_(0[1-9]|1[0-2]))$"`
	IssuedOn       string       `json:"issuedOn" maxLength:"10" format:"date"`
	DueOn          string       `json:"dueOn" maxLength:"10" format:"date"`
	AsOf           string       `json:"asOf" maxLength:"10" format:"date"`
	EarlyIssued    bool         `json:"earlyIssued"`
	GrossAmount    value.Rupiah `json:"grossAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ReliefAmount   value.Rupiah `json:"reliefAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CreditAmount   value.Rupiah `json:"creditAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	PaidAmount     value.Rupiah `json:"paidAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	Balance        value.Rupiah `json:"balance" minimum:"0" maximum:"9007199254740991" format:"int64"`
	OverdueDays    int32        `json:"overdueDays" minimum:"0" maximum:"2147483647"`
	Status         string       `json:"status" maxLength:"7" enum:"open,partial,paid,waived"`
	ReminderDue    bool         `json:"reminderDue"`
}

type FeeAllocation struct {
	FeeInvoiceID value.ID     `json:"feeInvoiceId" maxLength:"36" format:"uuid"`
	Amount       value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
}

type FeePaymentCreate struct {
	Amount              value.Rupiah    `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	Channel             string          `json:"channel" maxLength:"13" enum:"cash,bank_transfer"`
	ReceivedOn          string          `json:"receivedOn" maxLength:"10" format:"date"`
	BankAccountID       *value.ID       `json:"bankAccountId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	BankCreditReference *string         `json:"bankCreditReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	EvidenceReference   *string         `json:"evidenceReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	BankCreditChecked   *bool           `json:"bankCreditChecked,omitempty" nullable:"false"`
	ReplacesPaymentID   *value.ID       `json:"replacesPaymentId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	Allocations         []FeeAllocation `json:"allocations" minItems:"1" maxItems:"12"`
}

type FeePaymentSessionPupil struct {
	StudentID   value.ID        `json:"studentId" maxLength:"36" format:"uuid"`
	Amount      value.Rupiah    `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	Allocations []FeeAllocation `json:"allocations" minItems:"1" maxItems:"12"`
}

type FeePaymentSessionCreate struct {
	TotalAmount         value.Rupiah             `json:"totalAmount" minimum:"1" maximum:"100000000" format:"int64"`
	Channel             string                   `json:"channel" maxLength:"13" enum:"cash,bank_transfer"`
	ReceivedOn          string                   `json:"receivedOn" maxLength:"10" format:"date"`
	BankAccountID       *value.ID                `json:"bankAccountId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	BankCreditReference *string                  `json:"bankCreditReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	EvidenceReference   *string                  `json:"evidenceReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	BankCreditChecked   *bool                    `json:"bankCreditChecked,omitempty" nullable:"false"`
	Pupils              []FeePaymentSessionPupil `json:"pupils" minItems:"2" maxItems:"6"`
}

type FeePaymentSession struct {
	ID                  value.ID     `json:"id" maxLength:"36" format:"uuid"`
	TotalAmount         value.Rupiah `json:"totalAmount" minimum:"1" maximum:"100000000" format:"int64"`
	Channel             string       `json:"channel" maxLength:"13" enum:"cash,bank_transfer"`
	ReceivedOn          string       `json:"receivedOn" maxLength:"10" format:"date"`
	PostedOn            string       `json:"postedOn" maxLength:"10" format:"date"`
	StampReviewRequired bool         `json:"stampReviewRequired"`
	Payments            []FeePayment `json:"payments" minItems:"2" maxItems:"6"`
}

type FeeContributionCreate struct {
	Amount              value.Rupiah `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	Channel             string       `json:"channel" maxLength:"13" enum:"cash,bank_transfer"`
	ReceivedOn          string       `json:"receivedOn" maxLength:"10" format:"date"`
	BankAccountID       *value.ID    `json:"bankAccountId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	BankCreditReference *string      `json:"bankCreditReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	EvidenceReference   *string      `json:"evidenceReference,omitempty" nullable:"false" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	BankCreditChecked   *bool        `json:"bankCreditChecked,omitempty" nullable:"false"`
}

type FeePayment struct {
	ID          value.ID        `json:"id" maxLength:"36" format:"uuid"`
	SessionID   *value.ID       `json:"sessionId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	StudentID   value.ID        `json:"studentId" maxLength:"36" format:"uuid"`
	Amount      value.Rupiah    `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	Allocations []FeeAllocation `json:"allocations" minItems:"1" maxItems:"12"`
	Channel     string          `json:"channel" maxLength:"13" enum:"cash,bank_transfer,online"`
	ReceivedOn  string          `json:"receivedOn" maxLength:"10" format:"date"`
	PostedOn    string          `json:"postedOn" maxLength:"10" format:"date"`
	ReceiptID   value.ID        `json:"receiptId" maxLength:"36" format:"uuid"`
	Reversed    bool            `json:"reversed"`
}

type FeeCorrectionCreate struct {
	Kind              string        `json:"kind" maxLength:"24" enum:"invoice_credit,payment_reversal,payment_session_reversal,contribution_reversal"`
	TargetID          value.ID      `json:"targetId" maxLength:"36" format:"uuid"`
	Amount            *value.Rupiah `json:"amount,omitempty" nullable:"false" minimum:"1" maximum:"100000000" format:"int64"`
	Reason            string        `json:"reason" maxLength:"17" enum:"authorised_relief,billing_error,pupil_withdrawn,duplicate_record,wrong_allocation,wrong_custody"`
	EvidenceReference string        `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
}

type FeeCorrection struct {
	TargetLabel       *string       `json:"targetLabel,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$" doc:"The bill's title or the receipt's number."`
	StudentDisplay    *string       `json:"studentDisplay,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$" doc:"Left out when the pupil's data may not be used."`
	ID                value.ID      `json:"id" maxLength:"36" format:"uuid"`
	Kind              string        `json:"kind" maxLength:"24" enum:"invoice_credit,payment_reversal,payment_session_reversal,contribution_reversal"`
	TargetID          value.ID      `json:"targetId" maxLength:"36" format:"uuid"`
	Amount            *value.Rupiah `json:"amount,omitempty" nullable:"false" minimum:"1" maximum:"100000000" format:"int64"`
	Reason            string        `json:"reason" maxLength:"17" enum:"authorised_relief,billing_error,pupil_withdrawn,duplicate_record,wrong_allocation,wrong_custody"`
	EvidenceReference string        `json:"evidenceReference" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$"`
	Status            string        `json:"status" maxLength:"8" enum:"proposed,approved,rejected"`
	Version           int32         `json:"version" minimum:"1" maximum:"2147483647"`
	CreatedAt         time.Time     `json:"createdAt" maxLength:"35"`
	DecisionReason    *string       `json:"decisionReason,omitempty" nullable:"false" maxLength:"21" enum:"evidence_confirmed,evidence_insufficient,duplicate,policy_mismatch"`
	ReceiptID         *value.ID     `json:"receiptId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	ReplaceReceiptID  *value.ID     `json:"replaceReceiptId,omitempty" nullable:"false" maxLength:"36" format:"uuid" doc:"The receipt whose money still has to be recorded on the right bill."`
	ReceiptIDs        []value.ID    `json:"receiptIds,omitempty" minItems:"1" maxItems:"6" maxLength:"36" format:"uuid"`
}

type FeeReceiptLine struct {
	Description           string        `json:"description" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Amount                value.Rupiah  `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	InvoiceID             *value.ID     `json:"invoiceId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	RemainingBalanceAfter *value.Rupiah `json:"remainingBalanceAfter,omitempty" nullable:"false" minimum:"0" maximum:"9007199254740991" format:"int64"`
	StatusAfter           *string       `json:"statusAfter,omitempty" nullable:"false" maxLength:"7" enum:"partial,paid"`
}

type FeeReceipt struct {
	ID                  value.ID         `json:"id" maxLength:"36" format:"uuid"`
	Kind                string           `json:"kind" maxLength:"21" enum:"payment,contribution,payment_reversal,contribution_reversal,invoice_credit,payment_refund"`
	Number              string           `json:"number" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	IssuedBy            string           `json:"issuedBy" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	UnitName            string           `json:"unitName" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	UnitAddress         *string          `json:"unitAddress,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	PaymentID           *value.ID        `json:"paymentId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	ContributionID      *value.ID        `json:"contributionId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	StudentID           *value.ID        `json:"studentId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	StudentDisplay      *string          `json:"studentDisplay,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	SchoolYearLabel     *string          `json:"schoolYearLabel,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	ClassGroupName      *string          `json:"classGroupName,omitempty" nullable:"false" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	SessionID           *value.ID        `json:"sessionId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	IssuedOn            string           `json:"issuedOn" maxLength:"10" format:"date"`
	ReceivedOn          *string          `json:"receivedOn,omitempty" nullable:"false" maxLength:"10" format:"date"`
	PostedOn            string           `json:"postedOn" maxLength:"10" format:"date"`
	Amount              value.Rupiah     `json:"amount" minimum:"1" maximum:"100000000" format:"int64"`
	AmountInWords       string           `json:"amountInWords" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1F\\x7F]+$"`
	Channel             *string          `json:"channel,omitempty" nullable:"false" maxLength:"13" enum:"cash,bank_transfer,online"`
	Lines               []FeeReceiptLine `json:"lines" minItems:"1" maxItems:"12"`
	OriginalReceiptID   *value.ID        `json:"originalReceiptId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	RefundedByReceiptID *value.ID        `json:"refundedByReceiptId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	Reversed            bool             `json:"reversed"`
	AwaitsReplacement   bool             `json:"awaitsReplacement" doc:"The money of this reversed payment still has to be recorded on the right bill."`
	StampReviewRequired bool             `json:"stampReviewRequired"`
}

type FeeAgingBucket struct {
	Bucket       string       `json:"bucket" maxLength:"12" enum:"current,days_1_30,days_31_60,days_61_90,days_over_90"`
	InvoiceCount int32        `json:"invoiceCount" minimum:"0" maximum:"2147483647"`
	Amount       value.Rupiah `json:"amount" minimum:"0" maximum:"9007199254740991" format:"int64"`
}

type FeeAgingOriginSummary struct {
	InvoiceCount int32            `json:"invoiceCount" minimum:"0" maximum:"2147483647"`
	Total        value.Rupiah     `json:"total" minimum:"0" maximum:"9007199254740991" format:"int64"`
	Buckets      []FeeAgingBucket `json:"buckets" minItems:"5" maxItems:"5"`
}

type FeeAging struct {
	AsOf              string                `json:"asOf" maxLength:"10" format:"date"`
	SchoolYearID      *value.ID             `json:"schoolYearId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	Buckets           []FeeAgingBucket      `json:"buckets" minItems:"5" maxItems:"5"`
	Total             value.Rupiah          `json:"total" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CurrentBills      FeeAgingOriginSummary `json:"currentBills"`
	OpeningArrears    FeeAgingOriginSummary `json:"openingArrears"`
	Reconciliation    string                `json:"reconciliation" maxLength:"9" enum:"pending,matched,unmatched"`
	ReconciledThrough *string               `json:"reconciledThrough,omitempty" nullable:"false" maxLength:"10" format:"date"`
}

type FeeChannelTotal struct {
	Channel      string       `json:"channel" maxLength:"13" enum:"cash,bank_transfer,online"`
	PaymentCount int32        `json:"paymentCount" minimum:"0" maximum:"2147483647"`
	Amount       value.Rupiah `json:"amount" minimum:"0" maximum:"9007199254740991" format:"int64"`
}

type FeeKindTotal struct {
	Kind            string       `json:"kind" maxLength:"14" enum:"spp,admission,reenrolment,activity,opening_arrear"`
	BilledAmount    value.Rupiah `json:"billedAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CollectedAmount value.Rupiah `json:"collectedAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CreditedAmount  value.Rupiah `json:"creditedAmount" minimum:"0" maximum:"9007199254740991" format:"int64"`
}

type FeeMonthlySummary struct {
	Month                       string            `json:"month" maxLength:"7" pattern:"^[0-9]{4}-(0[1-9]|1[0-2])$"`
	SchoolYearID                *value.ID         `json:"schoolYearId,omitempty" nullable:"false" maxLength:"36" format:"uuid"`
	ThroughOn                   string            `json:"throughOn" maxLength:"10" format:"date"`
	OpeningReceivable           value.Rupiah      `json:"openingReceivable" minimum:"0" maximum:"9007199254740991" format:"int64"`
	NewBillsNet                 value.Rupiah      `json:"newBillsNet" minimum:"0" maximum:"9007199254740991" format:"int64"`
	OpeningArrearsAdded         value.Rupiah      `json:"openingArrearsAdded" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ReversalsAndRefunds         value.Rupiah      `json:"reversalsAndRefunds" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CollectionsTotal            value.Rupiah      `json:"collectionsTotal" minimum:"0" maximum:"9007199254740991" format:"int64"`
	CreditsTotal                value.Rupiah      `json:"creditsTotal" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ClosingReceivable           value.Rupiah      `json:"closingReceivable" minimum:"0" maximum:"9007199254740991" format:"int64"`
	LedgerReceivable            value.Rupiah      `json:"ledgerReceivable" minimum:"0" maximum:"9007199254740991" format:"int64"`
	ReconciliationDifference    value.Rupiah      `json:"reconciliationDifference" minimum:"-9007199254740991" maximum:"9007199254740991" format:"int64"`
	Reconciliation              string            `json:"reconciliation" maxLength:"9" enum:"pending,matched,unmatched"`
	VoluntaryContributionsTotal value.Rupiah      `json:"voluntaryContributionsTotal" minimum:"0" maximum:"9007199254740991" format:"int64"`
	UnclosedSchoolDays          []string          `json:"unclosedSchoolDays" minItems:"0" maxItems:"31" maxLength:"10" format:"date"`
	ByChannel                   []FeeChannelTotal `json:"byChannel" minItems:"3" maxItems:"3"`
	ByKind                      []FeeKindTotal    `json:"byKind" minItems:"5" maxItems:"5"`
}

type FeePlanPage struct {
	Items      []FeePlan `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string   `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type FeeReliefPage struct {
	Items      []FeeRelief `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string     `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type FeeOpeningBatchPage struct {
	Items      []FeeOpeningBatch `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string           `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type FeeInvoicePage struct {
	CountPending bool         `json:"countPending,omitempty" doc:"Some records are hidden until another desk’s cash has been counted."`
	Items        []FeeInvoice `json:"items" minItems:"0" maxItems:"200"`
	NextCursor   *string      `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type FeePaymentPage struct {
	CountPending bool         `json:"countPending,omitempty" doc:"Some records are hidden until another desk’s cash has been counted."`
	Items        []FeePayment `json:"items" minItems:"0" maxItems:"200"`
	NextCursor   *string      `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type FeeCorrectionPage struct {
	CountPending bool            `json:"countPending,omitempty" doc:"Some records are hidden until another desk’s cash has been counted."`
	Items        []FeeCorrection `json:"items" minItems:"0" maxItems:"200"`
	NextCursor   *string         `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type FeeReceiptPage struct {
	CountPending bool         `json:"countPending,omitempty" doc:"Some records are hidden until another desk’s cash has been counted."`
	Items        []FeeReceipt `json:"items" minItems:"0" maxItems:"200"`
	NextCursor   *string      `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}

type GuardianInvoicePage struct {
	Items      []GuardianFeeInvoice `json:"items" minItems:"0" maxItems:"200"`
	NextCursor *string              `json:"nextCursor,omitempty" nullable:"false" minLength:"16" maxLength:"512" pattern:"^[A-Za-z0-9_.-]+$" format:"uuid"`
}
