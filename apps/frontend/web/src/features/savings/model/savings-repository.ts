import type { CollectiveDeposit, DepositSuggestionList } from "@cendekia/api-client/finance";

import type { DepositForm } from "./deposit";

/** A savings account the deposit form can offer, with the student it belongs to. */
export type SavingsAccountOption = {
  id: string;
  studentName: string;
  nis: string;
  classGroup: string;
};

/**
 * The savings feature's repository port (spec 0031, BR-003): what its hooks need from a data source. The composition
 * root plugs in the API adapter, or the demo adapter in mock mode. Reads act on the active unit; a deposit names the
 * unit it was made for, so it never follows the shell to another unit while it is under way.
 */
export interface SavingsRepository {
  collection?(
    this: void,
    unit: string,
    group: string,
  ): Promise<{ user: string; roster: DepositSuggestionList }>;
  /**
   * A unit's savings accounts (`unitId` null: the active unit), for picking one instead of typing its ID, limited to
   * one class group when `classGroupId` is given. Resolves to null when the source cannot list accounts yet, which
   * is not the same as a unit without accounts.
   */
  listAccounts(
    unitId: string | null,
    classGroupId?: string | null,
  ): Promise<SavingsAccountOption[] | null>;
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
