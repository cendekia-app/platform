// Student savings: collective deposits by the homeroom teacher. Routes import only from here.
export { SavingsPage } from "./components/savings-page";
export { PendingDepositsProvider } from "./hooks/use-pending-deposits";
export { savingsApi } from "./hooks/savings-api";
export type { SavingsRepository } from "./model/savings-repository";

export { savingsAccountsQueryKey } from "./hooks/use-savings-accounts";
