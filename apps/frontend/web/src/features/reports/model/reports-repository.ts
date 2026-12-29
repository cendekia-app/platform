import type { LedgerReconciliation } from "@cendekia/api-client/finance";

export interface LedgerRepository {
  latest(unit: string, signal: AbortSignal): Promise<LedgerReconciliation>;
}
