import {
  accessApi,
  supportAccessApi,
  type AccessRepository,
  type SupportAccessRepository,
} from "~/features/access";
import { affairsApi } from "~/features/affairs/hooks/affairs-api";
import type { AffairsRepository } from "~/features/affairs/model/affairs-repository";
import { approvalApi, type ApprovalRepository } from "~/features/approvals";
import { gateApi } from "~/features/attendance/hooks/gate-api";
import { billingApi, type BillingRepository } from "~/features/billing";
import { depositHistoryApi, type DepositHistoryRepository } from "~/features/class-savings";
import { deductionApi, type DeductionRepository } from "~/features/deductions";
import { identityApi } from "~/features/identity";
import { reportApi } from "~/features/importer/hooks/report-api";
import {
  staffApi,
  type StaffRepository,
  periodApi,
  type PeriodRepository,
} from "~/features/master-data";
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
import { syahadahApi } from "~/features/tahfizh/hooks/syahadah-api";
import type { SyahadahRepository } from "~/features/tahfizh/model/syahadah-repository";
import { tellerApi, type TellerDepositRepository } from "~/features/teller";
import { withdrawalApi, type WithdrawalRepository } from "~/features/withdrawals";
import { clerkKey } from "~/lib/env";

/** Every feature's repository port. Only the composition root (main.tsx) chooses the adapters behind them. */
export type Repositories = {
  syahadah: SyahadahRepository;
  affairs: AffairsRepository;
  search: typeof searchApi;
  gate: typeof gateApi;
  importer: typeof reportApi;
  billing: BillingRepository;
  settings: SettingsRepository;
  access: AccessRepository;
  periods?: PeriodRepository;
  staff?: StaffRepository;
  supportAccess: SupportAccessRepository;
  classBalances?: SavingsAccountsRepository;
  depositHistory?: DepositHistoryRepository;
  deductions: DeductionRepository;
  purposes: PurposeRepository;
  purposePayments: PurposePaymentRepository;
  approvals: ApprovalRepository;
  staffAccounts?: boolean;
  identity: typeof identityApi;
  shell: ShellRepository;
  /** Absent in the demo, which searches pages only. */
  people?: PeopleFinder;
  savings: SavingsRepository;
  tellerDeposits: TellerDepositRepository;
  withdrawals: WithdrawalRepository;
  ledger: LedgerRepository;
};

/** The adapters on the real API: the default everywhere but mock mode. */
export const apiRepositories: Repositories = {
  syahadah: syahadahApi,
  affairs: affairsApi,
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
  staffAccounts: !!clerkKey,
  identity: identityApi,
  shell: clerkKey ? authenticatedShell : shellApi,
  people: peopleFinderApi,
  savings: savingsApi,
  tellerDeposits: tellerApi,
  withdrawals: withdrawalApi,
  deductions: deductionApi,
  purposes: purposeApi,
  purposePayments: purposePaymentApi,
  approvals: approvalApi,
  ledger: ledgerApi,
};
