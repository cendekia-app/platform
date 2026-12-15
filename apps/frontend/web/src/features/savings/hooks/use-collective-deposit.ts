import { useMutation } from "@tanstack/react-query";

import { useRepositories } from "~/providers/repositories";

import type { DepositForm } from "../model/deposit";

export const collectiveDepositKey = ["savings", "collective-deposit"] as const;

/**
 * Collective deposit. One Idempotency-Key per form submission, so a double
 * click or a retrying connection never records the deposit twice, and the unit
 * it was made for, so it never lands in the unit the shell moved to meanwhile.
 */
export function useCollectiveDeposit() {
  const { savings } = useRepositories();
  return useMutation({
    mutationKey: collectiveDepositKey,
    mutationFn: ({ form, key, unit }: { form: DepositForm; key: string; unit: string | null }) =>
      savings.recordCollectiveDeposit(form, key, unit),
  });
}
