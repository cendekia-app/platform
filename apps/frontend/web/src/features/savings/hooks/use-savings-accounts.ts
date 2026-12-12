import { useQuery } from "@tanstack/react-query";

import { useRepositories } from "~/providers/repositories";

/** The active unit's savings accounts the deposit form offers. */
export function useSavingsAccounts() {
  const { savings } = useRepositories();
  return useQuery({ queryKey: ["savings", "accounts"], queryFn: () => savings.listAccounts() });
}
