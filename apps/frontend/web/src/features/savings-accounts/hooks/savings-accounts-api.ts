import { ApiError } from "@cendekia/api-client";
import {
  getSavingsAccount,
  listSavingsAccounts,
  type SavingsAccount,
} from "@cendekia/api-client/finance";
import { listClassGroups } from "@cendekia/api-client/roster";

import type {
  LookupAccount,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";

function toAccountRecord(account: SavingsAccount, classNames?: Map<string, string>): LookupAccount {
  return {
    id: account.id,
    nis: account.studentId,
    name: account.studentName ?? account.studentId,
    classCode: (account.classGroupId && classNames?.get(account.classGroupId)) || "—",
    balance: Number.isSafeInteger(account.balance) ? account.balance : 0,
    spent: 0,
    last: account.openedOn ?? "—",
    status: account.status,
    canteenLimit: 15000,
    frozenReason: account.frozenReason,
  };
}

const PAGE = 200;
/** A unit has a few thousand accounts at most; the cap stops a cursor that never ends. */
const MAX_PAGES = 25;

/**
 * Live repository wired to `listSavingsAccounts` and `getSavingsAccount` for balance reads.
 * History, freeze/reopen, and passbook endpoints are gated until their backend handlers ship.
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
  async listLive(unitId, classGroupId) {
    const headers = unitId ? { "X-Unit-ID": unitId } : undefined;
    // Class names are a display nicety: a caller the roster refuses still gets the accounts.
    const groups = await listClassGroups({ limit: PAGE }, { headers }).catch(() => null);
    const classNames = new Map(
      groups?.status === 200 ? groups.data.items.map((g) => [g.id, g.name]) : [],
    );
    const readPage = async (cursor: string | undefined, page: number): Promise<LookupAccount[]> => {
      const res = await listSavingsAccounts(
        { limit: PAGE, ...(classGroupId && { classGroupId }), ...(cursor && { cursor }) },
        { headers },
      );
      if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
      const items = res.data.items.map((a) => toAccountRecord(a, classNames));
      const next = res.data.nextCursor;
      return next && page + 1 < MAX_PAGES ? [...items, ...(await readPage(next, page + 1))] : items;
    };
    try {
      return await readPage(undefined, 0);
    } catch (error) {
      // 501 not-implemented: no list on the server yet; the page says so instead of showing an empty unit.
      if (error instanceof ApiError && error.status === 501) return null;
      throw error;
    }
  },
  getHistory: () => [],
  setStatus: () => [],
};
