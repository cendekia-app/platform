import type { CollectiveDeposit } from "@cendekia/api-client/finance";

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
 * root plugs in the API adapter, or the demo adapter in mock mode. Both act on the active unit.
 */
export interface SavingsRepository {
  /** A unit's savings accounts (null: the active unit), for picking one instead of typing its ID. */
  listAccounts(unitId: string | null): Promise<SavingsAccountOption[]>;
  /** Records every line or none; a retry with the same key never records the deposit twice. */
  recordCollectiveDeposit(form: DepositForm, idempotencyKey: string): Promise<CollectiveDeposit>;
}
