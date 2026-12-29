import { ApiError } from "@cendekia/api-client";
import type { CollectiveDeposit, CollectiveDepositRequest } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";

import type { DemoData, DemoLedgerEntry } from "./seed";

/**
 * Savings in the demo, as pure functions over the records: the ledger is append-only and frozen (BR-002, AC-017), a
 * balance is the sum of its lines, and a correction appends a reversing line. Everything acts on one unit, as the API
 * does with X-Unit-ID. Refusals carry the backend's problem title and reason, so screens show what the API would say.
 */

/** The ledger with new lines after the old ones; neither the list nor a line can be changed afterwards. */
export const appendToLedger = (ledger: readonly DemoLedgerEntry[], lines: DemoLedgerEntry[]) =>
  Object.freeze([...ledger, ...lines.map((line) => Object.freeze(line))]);

export const balanceOf = (data: DemoData, accountId: string) =>
  data.ledger.reduce((sum, e) => (e.accountId === accountId ? sum + e.amount : sum), 0);

/** The unit's savings accounts with their student, in roll order. */
export function accountsOf(data: DemoData, unitId: string) {
  const classGroups = new Map(data.classGroups.map((c) => [c.id, c.name]));
  const classGroupOf = new Map(
    data.enrolments.map((e) => [e.studentId, classGroups.get(e.classGroupId) ?? ""]),
  );
  const students = new Map(data.students.filter((s) => s.unitId === unitId).map((s) => [s.id, s]));
  return data.savingsAccounts.flatMap((account) => {
    const student = students.get(account.studentId);
    if (!student) return [];
    const classGroup = classGroupOf.get(student.id) ?? "";
    return [{ id: account.id, studentName: student.fullName, nis: student.nis, classGroup }];
  });
}

const refuse = (reason: string) => new ApiError(422, "Setoran belum bisa dicatat", reason);

/**
 * Records every line or none, in one unit. A retry of the same body returns the first deposit unchanged; a repeated
 * account or an account outside the unit refuses the whole deposit, as the finance API does.
 */
export function recordCollectiveDeposit(
  data: DemoData,
  unitId: string,
  request: CollectiveDepositRequest,
  idempotencyKey: string,
  newId: () => string,
  now: () => Date = () => new Date(),
  channel: "collective" | "teller" = "collective",
): { data: DemoData; deposit: CollectiveDeposit } {
  // Match RecordDeposit's SQL: order does not matter and a missing note is the empty note.
  const note = request.note ?? "";
  const amounts = new Map(request.lines.map(({ accountId, amount }) => [accountId, amount]));
  if (amounts.size !== request.lines.length)
    throw refuse("satu murid muncul dua kali dalam setoran");
  const earlier = data.deposits.find(
    (d) => d.unitId === unitId && d.idempotencyKey === idempotencyKey,
  );
  if (earlier) {
    if (
      earlier.channel !== channel ||
      earlier.note !== note ||
      earlier.count !== amounts.size ||
      request.lines.some(({ accountId, amount }) => earlier.amounts.get(accountId) !== amount)
    ) {
      throw new ApiError(
        422,
        "Setoran belum bisa dicatat",
        "record deposit: kunci idempotensi sudah dipakai untuk setoran lain",
        "about:blank",
      );
    }
    return {
      data,
      deposit: {
        id: earlier.id,
        total: earlier.total,
        count: earlier.count,
        lines: earlier.lines,
        postedOn: earlier.postedOn,
        channel,
      },
    };
  }

  const inUnit = new Set(accountsOf(data, unitId).map((a) => a.id));
  if (request.lines.some(({ accountId }) => !inUnit.has(accountId)))
    throw refuse("rekening tabungan tidak ditemukan");

  const deposit = {
    id: newId(),
    total: request.lines.reduce((sum, line) => sum + line.amount, 0),
    count: request.lines.length,
  };
  const result = { ...confirmed(deposit, request.lines, now), channel };
  const lines = request.lines.map((line, index) => ({
    id: result.lines![index]!.journalId,
    ...line,
    reverses: null,
  }));
  return {
    data: {
      ...data,
      ledger: appendToLedger(data.ledger, lines),
      deposits: [...data.deposits, { ...result, unitId, idempotencyKey, note, amounts }],
    },
    deposit: result,
  };
}

/** What the API answers: the recorded deposit with its posting day and one receipt per line. */
function confirmed(
  deposit: { id: string; total: number; count: number },
  sent: readonly { accountId: string; amount: number }[],
  now: () => Date,
): CollectiveDeposit {
  return {
    ...deposit,
    postedOn: formatIsoDate(now()),
    lines: sent.map((line, i) => ({
      accountId: line.accountId,
      amount: line.amount,
      depositLineId: `${deposit.id}-l${i + 1}`,
      journalId: `${deposit.id}-j${i + 1}`,
      receiptId: `${deposit.id}-r${i + 1}`,
      receiptNumber: `TAB-DEMO-${String(i + 1).padStart(4, "0")}`,
      status: "pending",
    })),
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
  return { ...data, ledger: appendToLedger(data.ledger, [reversal]) };
}
