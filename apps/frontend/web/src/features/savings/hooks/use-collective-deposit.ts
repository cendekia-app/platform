import { createCollectiveDeposit } from "@cendekia/api-client/finance";
import { useMutation } from "@tanstack/react-query";

import type { DepositForm } from "../model/deposit";

/**
 * Collective deposit. One Idempotency-Key per form submission, so a double
 * click or a retrying connection never records the deposit twice.
 */
export function useCollectiveDeposit() {
  return useMutation({
    mutationFn: async ({ form, key }: { form: DepositForm; key: string }) => {
      const res = await createCollectiveDeposit(form, { headers: { "Idempotency-Key": key } });
      // apiFetch throws ApiError for any non-2xx status, so this is always 201.
      if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
      return res.data;
    },
  });
}
