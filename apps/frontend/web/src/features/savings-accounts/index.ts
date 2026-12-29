/** Public API of savings-accounts: routes and other features import from here only. */
export { AccountsPage } from "./components/accounts-page";
export { LiveAccounts } from "./components/live-accounts";
export { liveSavingsAccountsApi, toAccountRecord } from "./hooks/savings-accounts-api";
export type { SavingsAccountsRepository } from "./model/savings-accounts-repository";
