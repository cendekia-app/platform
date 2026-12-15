import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";
import { useRepositories } from "~/providers/repositories";

export const savingsAccountsQueryKey = ["savings", "accounts"] as const;

/**
 * The active unit's savings accounts the deposit form offers, cached per unit so a unit switch never shows the
 * previous unit's accounts. The unit comes from the URL, as the shell passes it to every API call.
 */
export function useSavingsAccounts() {
  const { savings } = useRepositories();
  const [unit] = useActiveUnit();
  return useQuery({
    queryKey: [...savingsAccountsQueryKey, unit],
    queryFn: () => savings.listAccounts(unit),
  });
}
