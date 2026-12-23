import {
  accessApi,
  supportAccessApi,
  type AccessRepository,
  type SupportAccessRepository,
} from "~/features/access";
import { billingApi, type BillingRepository } from "~/features/billing";
import {
  depositHistoryApi,
  type DepositHistoryRepository,
  type ClassSavingsRepository,
} from "~/features/class-savings";
import { dashboardsApi, type DashboardRepository } from "~/features/dashboards";
import type { DeductionRepository } from "~/features/deductions";
import { identityApi } from "~/features/identity";
import {
  staffApi,
  type StaffRepository,
  periodApi,
  type PeriodRepository,
} from "~/features/master-data";
import type { AccountRepository } from "~/features/my-account";
import type { PurposeRepository } from "~/features/purposes";
import { ledgerApi, type LedgerRepository } from "~/features/reports";
import { savingsApi, type SavingsRepository } from "~/features/savings";
import {
  liveSavingsAccountsApi,
  type SavingsAccountsRepository,
} from "~/features/savings-accounts";
import { settingsApi, type SettingsRepository } from "~/features/settings";
import { authenticatedShell, shellApi, type ShellRepository } from "~/features/shell";
import { tellerApi, type TellerDepositRepository } from "~/features/teller";
import { withdrawalApi, type WithdrawalRepository } from "~/features/withdrawals";
import { env } from "~/lib/env";

/** Every feature's repository port. Only the composition root (main.tsx) chooses the adapters behind them. */
export type Repositories = {
  billing: BillingRepository;
  settings: SettingsRepository;
  access: AccessRepository;
  periods?: PeriodRepository;
  staff?: StaffRepository;
  supportAccess: SupportAccessRepository;
  account?: AccountRepository;
  classBalances?: SavingsAccountsRepository;
  depositHistory?: DepositHistoryRepository;
  classSavings: ClassSavingsRepository | null;
  savingsDesk?: (unitId: string | null) => {
    deductions: DeductionRepository;
    purposes: PurposeRepository;
  };
  identity: typeof identityApi;
  shell: ShellRepository;
  savings: SavingsRepository;
  tellerDeposits: TellerDepositRepository;
  dashboards: DashboardRepository;
  withdrawals: WithdrawalRepository;
  ledger: LedgerRepository;
};

/** The adapters on the real API: the default everywhere but mock mode. */
export const apiRepositories: Repositories = {
  billing: billingApi,
  access: accessApi,
  settings: settingsApi,
  periods: periodApi,
  staff: staffApi,
  supportAccess: supportAccessApi,
  classBalances: liveSavingsAccountsApi,
  depositHistory: depositHistoryApi,
  classSavings: null,
  identity: identityApi,
  shell: env.VITE_CLERK_PUBLISHABLE_KEY && !env.VITE_API_MOCK ? authenticatedShell : shellApi,
  savings: savingsApi,
  tellerDeposits: tellerApi,
  dashboards: dashboardsApi,
  withdrawals: withdrawalApi,
  ledger: ledgerApi,
};
