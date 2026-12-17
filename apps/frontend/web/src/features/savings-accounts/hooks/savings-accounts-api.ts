import { getSavingsAccount, type SavingsAccount } from "@cendekia/api-client/finance";

import type {
  AccountRecord,
  AccountStatus,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";

function mapStatus(status: SavingsAccount["status"]): AccountStatus {
  if (status === "frozen" || status === "closed") return status;
  return "active";
}

function toAccountRecord(account: SavingsAccount): AccountRecord {
  return {
    id: account.id,
    nis: account.studentId,
    name: account.studentName ?? account.studentId,
    classCode: account.classGroupId ?? "—",
    balance: Number.isSafeInteger(account.balance) ? account.balance : 0,
    spent: 0,
    last: account.openedOn ?? "—",
    status: mapStatus(account.status),
    canteenLimit: 15000,
    frozenReason: account.frozenReason,
  };
}

/**
 * Live repository wired to `getSavingsAccount` for single-account balance reads.
 * List, history, freeze/reopen, and passbook endpoints are gated until their backend handlers ship.
 */
export const liveSavingsAccountsApi: SavingsAccountsRepository = {
  mode: "live",
  updatedAt: "",
  list: () => null,
  async getAccount(accountId, unitId) {
    const trimmed = accountId.trim();
    if (!trimmed) return null;
    const response = await getSavingsAccount(trimmed, {
      headers: unitId ? { "X-Unit-ID": unitId } : undefined,
    });
    if (response.status !== 200) return null;
    return toAccountRecord(response.data);
  },
  getHistory: () => [],
  setStatus: () => [],
};
