import { useMutation } from "@tanstack/react-query";

import { useRepositories } from "~/providers/repositories";

import type { DepositForm } from "../model/deposit";

/**
 * Collective deposit. One Idempotency-Key per form submission, so a double
 * click or a retrying connection never records the deposit twice.
 */
export function useCollectiveDeposit() {
  const { savings } = useRepositories();
  return useMutation({
    mutationFn: ({ form, key }: { form: DepositForm; key: string }) =>
      savings.recordCollectiveDeposit(form, key),
  });
}
