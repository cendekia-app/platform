import { liveSavingsAccountsApi } from "../hooks/savings-accounts-api";
import type { SavingsAccountsRepository } from "../model/savings-accounts-repository";
import { LiveAccounts } from "./live-accounts";

export function AccountsPage({
  repository = liveSavingsAccountsApi,
  rights,
  unitId,
}: {
  repository?: SavingsAccountsRepository;
  rights?: SavingsAccountsRepository["rights"];
  unitId?: string;
}) {
  return <LiveAccounts repository={{ ...repository, rights }} unitId={unitId} />;
}
