export type PurposeStatus = "proposed" | "active" | "deactivated" | "rejected";
export type PurposeAction = "activate" | "deactivate" | "reactivate";

export type SavingsPurpose = {
  id: string;
  name: string;
  /** Optional whole rupiah integer limit per student. */
  max?: number;
  status: PurposeStatus;
  pending?: PurposeAction;
  proposer: string;
  uses: number;
  /** Whole rupiah integer total collected. */
  payable: number;
  reason?: string;
};

export type ProposePurposeInput = {
  name: string;
  /** Optional whole rupiah integer limit per student. */
  max?: number;
  proposer: string;
  reason?: string;
};

export interface PurposeRepository {
  list(): SavingsPurpose[];
  propose(input: ProposePurposeInput): SavingsPurpose[];
  proposeStatusChange(id: string): { action: PurposeAction; rows: SavingsPurpose[] } | null;
}

export function isDuplicatePurposeName(name: string, existingNames: string[]): boolean {
  const normalized = name.trim().toLowerCase();
  if (!normalized) return false;
  return existingNames.some((existing) => existing.trim().toLowerCase() === normalized);
}

export function isValidPurposeLimit(max: number | undefined): boolean {
  if (max === undefined || max === 0) return true;
  return Number.isSafeInteger(max) && max > 0;
}

/** Purposes are ordered most used first when offered in deduction forms (spec 0013 UX-001). */
export function activePurposesByUsage(purposes: SavingsPurpose[]): SavingsPurpose[] {
  return purposes
    .filter((purpose) => purpose.status === "active")
    .toSorted((left, right) => right.uses - left.uses);
}
