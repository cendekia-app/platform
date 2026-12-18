import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";

import type { CashClosingRepository } from "../model/cash-closing-repository";
import { demoCashClosingRepository } from "./demo-cash-closing";

const liveCashClosingRepository: CashClosingRepository = {
  // The finance API does not expose /savings/day-closes yet (spec 0012): null renders an honest unavailable state.
  read: () => Promise.resolve(null),
};

export function useCashClosing(repository?: CashClosingRepository) {
  const [unit] = useActiveUnit();
  const repo =
    repository ??
    (import.meta.env.VITE_API_MOCK === "true"
      ? demoCashClosingRepository
      : liveCashClosingRepository);
  return {
    unit,
    query: useQuery({
      queryKey: ["cash-closing", unit, repo === demoCashClosingRepository],
      queryFn: () => repo.read(unit ?? ""),
    }),
  };
}
