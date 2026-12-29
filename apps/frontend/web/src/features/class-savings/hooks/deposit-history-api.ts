import {
  cancelDepositCorrection,
  createDepositCorrection,
  getDeposit,
  listDepositCorrections,
  listDeposits,
  type CollectiveDeposit,
  type DepositCorrection,
  type DepositLineRecord,
} from "@cendekia/api-client/finance";

import { json, ok, orNone } from "~/api/desk-requests";
import { readClassNames, readSavingsAccounts } from "~/api/savings-accounts";
import { shareReceipts } from "~/lib/deposit-pdf";

import {
  standingOf,
  type Correction,
  type DepositHistoryRepository,
  type LineStatus,
} from "../model/deposit-history";

const correctionOf = (row: DepositCorrection): Correction => ({
  id: row.id,
  student: row.studentName ?? null,
  className: row.className ?? null,
  receiptNumber: row.originalReceiptNumber ?? null,
  before: row.originalAmount,
  after: row.correctedAmount ?? null,
  reason: row.reason,
  status: row.status,
  requester: row.requestedByName ?? null,
  requestedByViewer: row.requestedByYou ?? null,
  requestedAt: row.requestedAt,
  decidedAt: row.decidedAt ?? null,
  decisionReason: row.decisionReason ?? null,
  version: row.version,
});

const statusOf = (line: DepositLineRecord): LineStatus =>
  line.reversed && line.status === "pending" ? "voided" : line.status;

type Paged<T> = { items: T[]; nextCursor?: string };
const at = (cursor?: string) => (cursor ? { cursor } : {});

export const depositHistoryApi: DepositHistoryRepository = {
  async deposits(unit, group, cursor) {
    const [page, classes] = await Promise.all([
      ok<Paged<CollectiveDeposit>>(
        listDeposits({ ...(group && { classGroupId: group }), ...at(cursor) }, json(unit)),
      ),
      readClassNames(unit),
    ]);
    return {
      items: page.items.map((row) => ({
        id: row.id,
        day: row.postedOn ?? null,
        channel: row.channel ?? null,
        className: classes.get(row.classGroupId ?? "") ?? null,
        savers: row.count,
        total: row.total,
        ...(row.lines
          ? standingOf(
              row.lines.map((line) => ({
                amount: line.amount,
                corrected: line.correctedAmount,
                status: statusOf(line),
              })),
            )
          : { standing: row.total, corrected: 0 }),
      })),
      nextCursor: page.nextCursor,
    };
  },
  async lines(unit, deposit) {
    const [row, accounts] = await Promise.all([
      ok<CollectiveDeposit>(getDeposit(deposit.id, json(unit))),
      orNone(readSavingsAccounts(unit)),
    ]);
    const names = new Map(accounts.map((account) => [account.id, account.studentName]));
    return (row.lines ?? []).map((line) => ({
      id: line.depositLineId,
      receiptNumber: line.receiptNumber,
      student: names.get(line.accountId) ?? null,
      amount: line.amount,
      corrected: line.correctedAmount,
      status: statusOf(line),
    }));
  },
  print: shareReceipts,
  async corrections(unit, cursor) {
    const page = await ok<Paged<DepositCorrection>>(listDepositCorrections(at(cursor), json(unit)));
    return { items: page.items.map(correctionOf), nextCursor: page.nextCursor };
  },
  async correct(input, headers) {
    return correctionOf(await ok<DepositCorrection>(createDepositCorrection(input, { headers })));
  },
  async cancelCorrection(id, headers) {
    return correctionOf(await ok<DepositCorrection>(cancelDepositCorrection(id, { headers })));
  },
};
