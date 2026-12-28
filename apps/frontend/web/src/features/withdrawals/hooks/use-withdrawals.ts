import { useQuery } from "@tanstack/react-query";

import { useRepositories } from "~/providers/repositories";

const key = (unit: string, ...parts: string[]) => ["cash", unit, "withdrawals", ...parts];

export function useWithdrawalTerms(unit: string) {
  const { withdrawals } = useRepositories();
  return useQuery({ queryKey: key(unit, "terms"), queryFn: () => withdrawals.terms(unit) });
}

export function useStudentAccounts(unit: string) {
  const { withdrawals } = useRepositories();
  return useQuery({ queryKey: key(unit, "students"), queryFn: () => withdrawals.students(unit) });
}

export function useCashSources(unit: string) {
  const { withdrawals } = useRepositories();
  return useQuery({ queryKey: key(unit, "sources"), queryFn: () => withdrawals.cashSources(unit) });
}
