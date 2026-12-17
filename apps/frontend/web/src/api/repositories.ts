import type { ClassSavingsRepository } from "~/features/class-savings";
import { dashboardsApi, type DashboardRepository } from "~/features/dashboards";
import type { AccountRepository } from "~/features/my-account";
import { savingsApi, type SavingsRepository } from "~/features/savings";
import { shellApi, type ShellRepository } from "~/features/shell";

/** Every feature's repository port. Only the composition root (main.tsx) chooses the adapters behind them. */
export type Repositories = {
  account?: AccountRepository;
  classSavings: ClassSavingsRepository | null;
  shell: ShellRepository;
  savings: SavingsRepository;
  dashboards: DashboardRepository;
};

/** The adapters on the real API: the default everywhere but mock mode. */
export const apiRepositories: Repositories = {
  classSavings: null,
  shell: shellApi,
  savings: savingsApi,
  dashboards: dashboardsApi,
};
