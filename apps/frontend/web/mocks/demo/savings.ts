import { ApiError } from "@cendekia/api-client";
import type { CollectiveDeposit, CollectiveDepositRequest } from "@cendekia/api-client/finance";

import type { DemoData } from "./seed";

/**
 * Savings in the demo, as pure functions over the records: the ledger is append-only, a balance is the sum of its
 * lines, and a correction appends a reversing line (BR-002). Refusals use the backend's problem titles, so screens
 * show what the API would say.
 */

export const balanceOf = (data: DemoData, accountId: string) =>
  data.ledger.reduce((sum, e) => (e.accountId === accountId ? sum + e.amount : sum), 0);

/** Records every line or none; a repeated idempotency key returns the first deposit unchanged. */
export function recordCollectiveDeposit(
  data: DemoData,
  request: CollectiveDepositRequest,
  idempotencyKey: string,
  newId: () => string,
): { data: DemoData; deposit: CollectiveDeposit } {
  const earlier = data.deposits.find((d) => d.idempotencyKey === idempotencyKey);
  if (earlier)
    return { data, deposit: { id: earlier.id, total: earlier.total, count: earlier.count } };

  const accounts = new Set(data.savingsAccounts.map((a) => a.id));
  if (request.lines.some((line) => !accounts.has(line.accountId)))
    throw new ApiError(404, "Rekening tabungan tidak ditemukan");

  const deposit = {
    id: newId(),
    total: request.lines.reduce((sum, line) => sum + line.amount, 0),
    count: request.lines.length,
  };
  const lines = request.lines.map((line) => ({ id: newId(), ...line, reverses: null }));
  return {
    data: {
      ...data,
      ledger: [...data.ledger, ...lines],
      deposits: [...data.deposits, { ...deposit, idempotencyKey }],
    },
    deposit,
  };
}

/** Corrects a ledger line by appending its reverse; the line itself is never edited or removed. */
export function reverseEntry(data: DemoData, entryId: string, newId: () => string): DemoData {
  const entry = data.ledger.find((e) => e.id === entryId);
  if (!entry || entry.reverses) throw new ApiError(404, "Transaksi tidak ditemukan");
  if (data.ledger.some((e) => e.reverses === entryId))
    throw new ApiError(409, "Transaksi ini sudah dikoreksi");
  const reversal = {
    id: newId(),
    accountId: entry.accountId,
    amount: -entry.amount,
    reverses: entryId,
  };
  return { ...data, ledger: [...data.ledger, reversal] };
}
