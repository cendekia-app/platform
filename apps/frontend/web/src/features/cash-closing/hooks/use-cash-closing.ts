import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";

import type { CashClosingRepository } from "../model/cash-closing-repository";
import { demoCashClosingRepository } from "./demo-cash-closing";

export function useCashClosing(repository?: CashClosingRepository) {
  const [unit] = useActiveUnit();
  const repo =
    repository ?? (import.meta.env.VITE_API_MOCK === "true" ? demoCashClosingRepository : null);
  return {
    unit,
    query: useQuery({
      queryKey: ["cash-closing", unit, repo === demoCashClosingRepository],
      enabled: !!repo || !unit,
      queryFn: () => repo?.read(unit ?? "") ?? null,
    }),
  };
}
