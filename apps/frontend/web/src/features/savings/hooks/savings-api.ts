import { createCollectiveDeposit } from "@cendekia/api-client/finance";

import type { SavingsRepository } from "../model/savings-repository";

/** The savings repository on the finance API. */
export const savingsApi: SavingsRepository = {
  async recordCollectiveDeposit(form, idempotencyKey) {
    const res = await createCollectiveDeposit(form, {
      headers: { "Idempotency-Key": idempotencyKey },
    });
    // apiFetch throws ApiError for any non-2xx status, so this is always 201.
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return res.data;
  },
};
