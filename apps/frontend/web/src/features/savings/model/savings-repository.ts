import type { CollectiveDeposit } from "@cendekia/api-client/finance";

import type { DepositForm } from "./deposit";

/** A savings account the deposit form can offer, with the student it belongs to. */
export type SavingsAccountOption = {
  id: string;
  studentName: string;
  nis: string;
  classGroup: string;
};

export type OfflineDepositIntent = { key: string; form: Pick<DepositForm, "lines"> };

export type OfflineDepositClaim = OfflineDepositIntent & { claimId: string };

export type OfflineDepositReceipt = Pick<OfflineDepositClaim, "key" | "claimId">;

export interface OfflineDepositIntents {
  inspect():
    | "empty"
    | "queued"
    | "expired"
    | "orphaned"
    | "dispatching"
    | "blocked"
    | "unavailable";
  queue(key: string, form: OfflineDepositIntent["form"]): boolean;
  queued(): OfflineDepositIntent | null;
  expiredDraft(): (() => OfflineDepositIntent | null) | null;
  retireOrphaned(): (() => boolean) | null;
  subscribeRetirement?: (listener: () => void) => () => void;
  retirementAllowed?: () => boolean;
  claim(): OfflineDepositClaim | null;
  hasClaim(receipt: OfflineDepositReceipt): boolean;
  settle(receipt: OfflineDepositReceipt): boolean;
}

/**
 * The savings feature's repository port (spec 0031, BR-003): what its hooks need from a data source. The composition
 * root plugs in the API adapter, or the demo adapter in mock mode. Reads act on the active unit; a deposit names the
 * unit it was made for, so it never follows the shell to another unit while it is under way.
 */
export interface SavingsRepository {
  /** Optional prototype capability, offered only by an opted-in demo adapter for an explicit unit. */
  offlineIntentsFor?(unitId: string): OfflineDepositIntents | null;
  /**
   * A unit's savings accounts (`unitId` null: the active unit), for picking one instead of typing its ID. Resolves to
   * null when the source cannot list accounts yet, which is not the same as a unit without accounts.
   */
  listAccounts(unitId: string | null): Promise<SavingsAccountOption[] | null>;
  /**
   * Records every line or none in `unitId` (null: the active unit); a retry with the same key never records the
   * deposit twice.
   */
  recordCollectiveDeposit(
    form: DepositForm,
    idempotencyKey: string,
    unitId: string | null,
  ): Promise<CollectiveDeposit>;
}
