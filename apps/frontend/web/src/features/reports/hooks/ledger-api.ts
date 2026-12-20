import { getLedgerReconciliation } from "@cendekia/api-client/finance";

import type { LedgerRepository } from "../model/reports-repository";

export const ledgerApi: LedgerRepository = {
  async latest(unit, signal) {
    const response = await getLedgerReconciliation({ headers: { "X-Unit-ID": unit }, signal });
    if (response.status !== 200) throw new Error("Unexpected reconciliation response");
    return response.data;
  },
};
