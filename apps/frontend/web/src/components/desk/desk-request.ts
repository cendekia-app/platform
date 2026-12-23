/**
 * A debit from a student's savings that a guardian answers with their PIN at the desk (spec 0013): a cash withdrawal
 * or a deduction for a purpose. Both share one state machine (BR-006), so they share one screen.
 */
export type DeskKind = "withdrawal" | "deduction";
export type DeskStatus = "pending" | "approved" | "declined" | "expired" | "cancelled";

export type Guardian = {
  id: string;
  name: string;
  /** False when this role cannot see the authority status; the server decides when the PIN is sent. */
  authorityKnown: boolean;
};

export type DeskRequest = {
  kind: DeskKind;
  id: string;
  studentId: string;
  accountId: string;
  student: string;
  className: string | null;
  /** Whole rupiah integer. */
  amount: number;
  /** The student's balance now, whole rupiah; null when it could not be read. */
  balance: number | null;
  /** What a deduction is for; null on a withdrawal. */
  purpose: string | null;
  /** The cash a withdrawal is paid from; null on a deduction. */
  sourceLabel: string | null;
  requester: string | null;
  /** The signed-in person recorded it, so someone else runs the desk step (BR-001); null when unchecked. */
  requestedByViewer: boolean | null;
  requestedAt: string;
  expiresAt: string;
  status: DeskStatus;
  receiptNumber: string | null;
  note: string | null;
  cancelReason: string | null;
  version: number;
};

export type DeskPage = { items: DeskRequest[]; nextCursor?: string | undefined };
export type DeskDecision = { approve: boolean; guardianId: string; pin: string };

/** Sent with every write; the hooks keep them unchanged across a retry. */
export type WriteHeaders = Record<string, string>;

/** What the desk screens need, whichever debit they show. */
export interface DeskPort {
  /** Only the demo adapter sets this, so a walkthrough knows the synthetic PIN. */
  demoPinHint?: string;
  list(unit: string, cursor?: string): Promise<DeskPage>;
  get(unit: string, id: string): Promise<DeskRequest>;
  /** Current guardians of the student, without those known to lack verified authority. */
  guardians(unit: string, studentId: string): Promise<Guardian[]>;
  cancel(id: string, reason: string, headers: WriteHeaders): Promise<DeskRequest>;
  /** The PIN goes straight to the request and is never kept. */
  decide(id: string, decision: DeskDecision, headers: WriteHeaders): Promise<DeskRequest>;
  receipt(unit: string, id: string): Promise<Blob>;
}

/** Maker-checker (spec 0013 BR-001): the person who recorded a request cannot run its desk step. */
export function canVerifyAtDesk(
  request: Pick<DeskRequest, "status" | "requestedByViewer">,
  canApprove: boolean,
): boolean {
  return request.status === "pending" && canApprove && request.requestedByViewer === false;
}
