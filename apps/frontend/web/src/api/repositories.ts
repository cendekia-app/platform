import {
  accessApi,
  supportAccessApi,
  type AccessRepository,
  type SupportAccessRepository,
} from "~/features/access";
import type { ClassSavingsRepository } from "~/features/class-savings";
import { dashboardsApi, type DashboardRepository } from "~/features/dashboards";
import type { DeductionRepository } from "~/features/deductions";
import type { AccountRepository } from "~/features/my-account";
import type { PurposeRepository } from "~/features/purposes";
import { ledgerApi, type LedgerRepository } from "~/features/reports";
import { savingsApi, type SavingsRepository } from "~/features/savings";
import {
  liveSavingsAccountsApi,
  type SavingsAccountsRepository,
} from "~/features/savings-accounts";
import { shellApi, type ShellRepository } from "~/features/shell";
import { tellerApi, type TellerDepositRepository } from "~/features/teller";

/** Every feature's repository port. Only the composition root (main.tsx) chooses the adapters behind them. */
export type Repositories = {
  access: AccessRepository;
  supportAccess: SupportAccessRepository;
  account?: AccountRepository;
  classBalances?: SavingsAccountsRepository;
  classSavings: ClassSavingsRepository | null;
  savingsDesk?: (unitId: string | null) => {
    deductions: DeductionRepository;
    purposes: PurposeRepository;
  };
  shell: ShellRepository;
  savings: SavingsRepository;
  tellerDeposits: TellerDepositRepository;
  dashboards: DashboardRepository;
  ledger: LedgerRepository;
};

/** The adapters on the real API: the default everywhere but mock mode. */
export const apiRepositories: Repositories = {
  access: accessApi,
  supportAccess: supportAccessApi,
  classBalances: liveSavingsAccountsApi,
  classSavings: null,
  shell: shellApi,
  savings: savingsApi,
  tellerDeposits: tellerApi,
  dashboards: dashboardsApi,
  ledger: ledgerApi,
};
