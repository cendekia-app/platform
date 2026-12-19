import { useQuery } from "@tanstack/react-query";

import { useActiveUnit } from "~/hooks";

import type { ReportsRepository } from "../model/reports-repository";
import { demoReportsRepository } from "./demo-reports";

const liveReportsRepository: ReportsRepository = {
  // Live report, reconciliation (501 stub), and weekly report endpoints are not connected yet.
  readReports: () => Promise.resolve(null),
  readReconciliation: () => Promise.resolve(null),
  readWeeklyReport: () => Promise.resolve(null),
};

function selectRepository(repository?: ReportsRepository) {
  return (
    repository ??
    (import.meta.env.VITE_API_MOCK === "true" ? demoReportsRepository : liveReportsRepository)
  );
}

export function useReports(repository?: ReportsRepository) {
  const [unit] = useActiveUnit();
  const repo = selectRepository(repository);
  return {
    unit,
    query: useQuery({
      queryKey: ["bookkeeping-reports", unit, repo === demoReportsRepository],
      queryFn: () => repo.readReports(unit ?? ""),
    }),
  };
}

export function useReconciliation(repository?: ReportsRepository) {
  const [unit] = useActiveUnit();
  const repo = selectRepository(repository);
  return {
    unit,
    query: useQuery({
      queryKey: ["bookkeeping-reconciliation", unit, repo === demoReportsRepository],
      queryFn: () => repo.readReconciliation(unit ?? ""),
    }),
  };
}

export function useWeeklyReport(repository?: ReportsRepository) {
  const [unit] = useActiveUnit();
  const repo = selectRepository(repository);
  return {
    unit,
    query: useQuery({
      queryKey: ["bookkeeping-weekly-report", unit, repo === demoReportsRepository],
      queryFn: () => repo.readWeeklyReport(unit ?? ""),
    }),
  };
}
