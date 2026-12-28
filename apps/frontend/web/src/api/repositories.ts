import {
  accessApi,
  supportAccessApi,
  type AccessRepository,
  type SupportAccessRepository,
} from "~/features/access";
import { approvalApi, type ApprovalRepository } from "~/features/approvals";
import { gateApi } from "~/features/attendance/hooks/gate-api";
import { billingApi, type BillingRepository } from "~/features/billing";
import {
  depositHistoryApi,
  type DepositHistoryRepository,
  type ClassSavingsRepository,
} from "~/features/class-savings";
import { dashboardsApi, type DashboardRepository } from "~/features/dashboards";
import { deductionApi, type DeductionRepository } from "~/features/deductions";
import { identityApi } from "~/features/identity";
import { reportApi } from "~/features/importer/hooks/report-api";
import {
  staffApi,
  type StaffRepository,
  periodApi,
  type PeriodRepository,
} from "~/features/master-data";
import type { AccountRepository } from "~/features/my-account";
import { purposePaymentApi, type PurposePaymentRepository } from "~/features/purpose-payments";
import { purposeApi, type PurposeRepository } from "~/features/purposes";
import { ledgerApi, type LedgerRepository } from "~/features/reports";
import { savingsApi, type SavingsRepository } from "~/features/savings";
import {
  liveSavingsAccountsApi,
  type SavingsAccountsRepository,
} from "~/features/savings-accounts";
import { searchApi } from "~/features/search/hooks/search-api";
import { settingsApi, type SettingsRepository } from "~/features/settings";
import {
  authenticatedShell,
  peopleFinderApi,
  shellApi,
  type PeopleFinder,
  type ShellRepository,
} from "~/features/shell";
import { tellerApi, type TellerDepositRepository } from "~/features/teller";
import { withdrawalApi, type WithdrawalRepository } from "~/features/withdrawals";
import { env } from "~/lib/env";

/** Every feature's repository port. Only the composition root (main.tsx) chooses the adapters behind them. */
export type Repositories = {
  search: typeof searchApi;
  gate: typeof gateApi;
  importer: typeof reportApi;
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
  deductions: DeductionRepository;
  purposes: PurposeRepository;
  purposePayments: PurposePaymentRepository;
  approvals: ApprovalRepository;
  identity: typeof identityApi;
  shell: ShellRepository;
  /** Absent in the demo, which searches pages only. */
  people?: PeopleFinder;
  savings: SavingsRepository;
  tellerDeposits: TellerDepositRepository;
  dashboards: DashboardRepository;
  withdrawals: WithdrawalRepository;
  ledger: LedgerRepository;
};

/** The adapters on the real API: the default everywhere but mock mode. */
export const apiRepositories: Repositories = {
  search: searchApi,
  gate: gateApi,
  importer: reportApi,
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
  people: peopleFinderApi,
  savings: savingsApi,
  tellerDeposits: tellerApi,
  dashboards: dashboardsApi,
  withdrawals: withdrawalApi,
  deductions: deductionApi,
  purposes: purposeApi,
  purposePayments: purposePaymentApi,
  approvals: approvalApi,
  ledger: ledgerApi,
};
