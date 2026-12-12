import type { CollectiveDeposit } from "@cendekia/api-client/finance";

import type { DepositForm } from "./deposit";

/**
 * The savings feature's repository port (spec 0031, BR-003): what its hooks need from a data source. The composition
 * root plugs in the API adapter, or the demo adapter in mock mode.
 */
export interface SavingsRepository {
  /** Records every line or none; a retry with the same key never records the deposit twice. */
  recordCollectiveDeposit(form: DepositForm, idempotencyKey: string): Promise<CollectiveDeposit>;
}
