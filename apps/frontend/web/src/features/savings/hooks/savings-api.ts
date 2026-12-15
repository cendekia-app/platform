import { createCollectiveDeposit } from "@cendekia/api-client/finance";

import type { SavingsRepository } from "../model/savings-repository";

/** The savings repository on the finance API. */
export const savingsApi: SavingsRepository = {
  // The finance API has no account list yet (spec 0001 listSavingsAccounts): null tells the page it is unavailable.
  listAccounts: () => Promise.resolve(null),
  async recordCollectiveDeposit(form, idempotencyKey, unitId) {
    const res = await createCollectiveDeposit(form, {
      headers: { "Idempotency-Key": idempotencyKey, ...(unitId && { "X-Unit-ID": unitId }) },
    });
    // apiFetch throws ApiError for any non-2xx status, so this is always 201.
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return res.data;
  },
};
