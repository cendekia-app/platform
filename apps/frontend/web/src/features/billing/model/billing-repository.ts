import type {
  CreditBalance,
  CreditEntryPage,
  CreditUsage,
  ListCreditEntriesParams,
  Plan,
  ServiceTariff,
  TopUpRequest,
} from "@cendekia/api-client/billing";
import type {
  CurrentAgreement,
  StudentQuota,
  UnitEntitlement,
} from "@cendekia/api-client/entitlement";

export type Subscription = {
  agreement: CurrentAgreement;
  quota: StudentQuota;
  /** Null while the console has not described the plan the agreement names. */
  plan: Plan | null;
  modules: UnitEntitlement[];
};
export type Wallet = {
  balance: CreditBalance;
  usage: CreditUsage;
  tariffs: ServiceTariff[];
  requests: TopUpRequest[];
};
export type BillingRepository = {
  subscription: (unit: string) => Promise<Subscription | null>;
  wallet: (unit: string, month: string) => Promise<Wallet>;
  entries: (unit: string, params: ListCreditEntriesParams) => Promise<CreditEntryPage>;
  request: (unit: string, amount: number, key: string) => Promise<TopUpRequest>;
  cancel: (unit: string, id: string, key: string) => Promise<void>;
};
