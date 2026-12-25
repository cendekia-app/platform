import { ApiError } from "@cendekia/api-client";
import {
  createTellerDeposit,
  getDepositReceipts,
  listDepositSuggestions,
  listReceipts,
  lookupSavingsCard,
  type SavingsAccount,
} from "@cendekia/api-client/finance";

import { readClassNames, readSavingsAccounts } from "~/api/savings-accounts";

import type { TellerDepositRepository } from "../model/teller-deposit-repository";

const unitHeaders = (unitId: string | null) => (unitId ? { "X-Unit-ID": unitId } : undefined);

const options = (unit: string | null) => ({ headers: unitHeaders(unit) });

const studentOf = (account: SavingsAccount) => ({
  accountId: account.id,
  studentName: account.studentName ?? "",
  status: account.status ?? "active",
  balance: account.balance,
  ...(account.pendingAmount !== undefined && { pendingAmount: account.pendingAmount }),
});

/** The teller desk's deposit repository on the finance API. */
export const tellerApi: TellerDepositRepository = {
  async mine(unit, filter) {
    const r = await listReceipts({ ...filter, mine: true, limit: 20 }, options(unit));
    if (r.status !== 200) throw new Error("Receipt list unavailable");
    return r.data;
  },
  async print(depositId, unit) {
    const r = await getDepositReceipts(depositId, options(unit));
    if (r.status !== 200) throw new Error("Receipt print unavailable");
    return r.data;
  },
  async students(unit) {
    const [accounts, classes] = await Promise.all([
      readSavingsAccounts(unit),
      readClassNames(unit),
    ]);
    return accounts
      .filter((account) => account.studentName)
      .map((account) =>
        Object.assign(studentOf(account), {
          className: classes.get(account.classGroupId ?? "") ?? null,
        }),
      );
  },
  async usual(accountId, unit) {
    // Asked for one account, never for a class: a treasurer may serve any class.
    const r = await listDepositSuggestions({ accountId, limit: 1 }, options(unit));
    const found = r.status === 200 ? r.data.items[0] : undefined;
    return found
      ? {
          ...(found.suggestedAmount !== undefined && { suggestedAmount: found.suggestedAmount }),
          depositedTodayAmount: found.depositedTodayAmount,
        }
      : null;
  },
  async scanCard(code, unitId) {
    const res = await lookupSavingsCard({ cardCode: code }, options(unitId)).catch(
      (error: unknown) => {
        if (error instanceof ApiError && error.status === 404) return null;
        throw error;
      },
    );
    if (!res) return null;
    if (res.status !== 200) throw new Error(`Unexpected status: ${res.status}`);
    const account = res.data.items[0];
    if (!account) return null;
    return {
      ...studentOf(account),
      // An identity card opens the account without being a savings card, so it may name none.
      cardId: account.card?.id,
      blocked: account.card?.status === "blocked",
    };
  },
  async deposit({ accountId, amount, cardId }, idempotencyKey, unitId) {
    // The contract's cardId is the card's UUID, taken from the scan, never the printed code.
    const res = await createTellerDeposit(
      { accountId, amount, ...(cardId && { cardId }) },
      { headers: { "Idempotency-Key": idempotencyKey, ...unitHeaders(unitId) } },
    );
    // apiFetch throws ApiError for any non-2xx status, so this is always 201.
    if (res.status !== 201) throw new Error(`Unexpected status: ${res.status}`);
    return res.data;
  },
};
