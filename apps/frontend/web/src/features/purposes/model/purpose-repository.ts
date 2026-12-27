import type { WriteHeaders } from "~/components/desk/desk-request";

export type PurposeStatus = "proposed" | "active" | "deactivated" | "rejected";
export type PurposeAction = "activate" | "deactivate" | "reactivate";

/** What a savings balance may be deducted for (spec 0013 FR-001 to FR-005). */
export type SavingsPurpose = {
  id: string;
  name: string;
  /** Whole rupiah per student; null when there is no cap. */
  maxAmount: number | null;
  status: PurposeStatus;
  /** The change waiting for the principal; null when nothing waits. */
  pending: PurposeAction | null;
  proposer: string | null;
  proposedByViewer: boolean | null;
  /** Approved deductions so far. */
  uses: number;
  /** Whole rupiah collected and not yet paid out; null for a role that may not see it. */
  held: number | null;
  rejection: string | null;
  version: number;
};

export type ProposePurposeInput = { name: string; maxAmount?: number };

export interface PurposeRepository {
  list(unit: string): Promise<SavingsPurpose[]>;
  propose(input: ProposePurposeInput, headers: WriteHeaders): Promise<SavingsPurpose>;
  /** Asks the principal to switch a purpose off or on again. */
  requestChange(
    id: string,
    action: "deactivate" | "reactivate",
    headers: WriteHeaders,
  ): Promise<SavingsPurpose>;
}

export type PurposeNameError = "short" | "taken";

/** FR-004: a rejected name may be proposed again; every other name stays taken for good. */
export function purposeNameError(
  name: string,
  existing: readonly Pick<SavingsPurpose, "name" | "status">[],
): PurposeNameError | null {
  const wanted = name.trim().toLowerCase();
  if (wanted.length < 3) return "short";
  return existing.some(
    (item) => item.status !== "rejected" && item.name.trim().toLowerCase() === wanted,
  )
    ? "taken"
    : null;
}

export type PurposeFilter = "active" | "waiting" | "closed";

/** Each purpose shows in one place: waiting while a change is open, else by what it is now. */
export function purposeFilter(purpose: Pick<SavingsPurpose, "status" | "pending">): PurposeFilter {
  if (purpose.pending) return "waiting";
  return purpose.status === "active" ? "active" : "closed";
}
