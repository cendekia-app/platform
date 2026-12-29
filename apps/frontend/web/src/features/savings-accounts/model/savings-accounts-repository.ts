import type { SavingsAccount } from "@cendekia/api-client/finance";

import type { AccountRights, AccountCommands } from "./live-actions";

export type AccountStatus = "active" | "frozen" | "closed";
export type LookupAccount = {
  id: string;
  name: string;
  classCode: string;
  balance: number;
  frozenReason?: string;
  status?: AccountStatus;
  detail?: SavingsAccount;
};
export interface SavingsAccountsRepository {
  commands?: AccountCommands;
  rights?: AccountRights;
  /**
   * The unit's accounts, limited to one class group by id when given. Null when the server has no account
   * list (501). Rejects with the API's refusal (403 included) for the page to show.
   */
  listLive?(unitId: string | null, classGroupId: string | null): Promise<LookupAccount[] | null>;
  getAccount(accountId: string, unitId?: string): Promise<LookupAccount | null>;
}
