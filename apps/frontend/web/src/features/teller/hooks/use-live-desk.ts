import { skipToken, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import type { TellerDepositInput } from "../model/teller-deposit-repository";

/** The students the desk can serve in the active unit; null data means the server cannot list them yet. */
export function useDeskStudents(classGroupId: string | null) {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useQuery({
    queryKey: ["teller", "students", unit, classGroupId],
    // The server lists suggestions for one class (or one account), so nothing is asked before a class is chosen.
    queryFn: classGroupId ? () => tellerDeposits.listStudents(unit, classGroupId) : skipToken,
  });
}

/** Records one deposit in the unit the desk was showing; the list is refreshed so today's totals stay true. */
export function useTellerDeposit() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ input, key }: { input: TellerDepositInput; key: string }) =>
      tellerDeposits.deposit(input, key, unit),
    onSuccess: () => client.invalidateQueries({ queryKey: ["teller", "students", unit] }),
  });
}

/** Looks up the card a teller scanned; nothing is recorded by it. */
export function useScanCard() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useMutation({
    gcTime: 0,
    mutationFn: (code: string) => tellerDeposits.scanCard(code, unit),
  });
}
