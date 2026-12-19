import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

import type { TellerDepositInput } from "../model/teller-deposit-repository";

/** The students the desk can serve in the active unit; null data means the server cannot list them yet. */
export function useDeskStudents() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  return useQuery({
    queryKey: ["teller", "students", unit],
    queryFn: () => tellerDeposits.listStudents(unit),
  });
}

/** Records one deposit in the unit the desk was showing; the list is refreshed so today's totals stay true. */
export function useTellerDeposit() {
  const [unit] = useActiveUnit();
  const { tellerDeposits } = useRepositories();
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: TellerDepositInput) => tellerDeposits.deposit(input, unit),
    onSuccess: () => client.invalidateQueries({ queryKey: ["teller", "students", unit] }),
  });
}
