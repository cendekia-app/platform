import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { DeskRequest, DeskStatus } from "~/components/desk/desk-request";
import {
  validateWithdrawalAmount,
  type CashSource,
  type CreateWithdrawalInput,
  type WithdrawalRepository,
} from "~/features/withdrawals";

import { demoAccounts, demoDeskPort, deskRows, perUnit, problem, unitIn } from "./desk";

/** Demo policy `finance.withdrawal_max_amount`, whole rupiah. */
const limit = 500_000;
/** Series prefix for Penarikan receipts (spec 0010). */
const prefix = ["P", "N"].join("");
const receiptOf = (sequence: number) => `${prefix}-${String(sequence).padStart(4, "0")}`;

const sources: CashSource[] = [{ id: "safe", label: "Brankas bendahara", kind: "safe" }];

const receiptLines = (found: DeskRequest): string[] => [
  m.withdrawal_receipt_demo_title(),
  m.withdrawal_receipt_line_number({ number: found.receiptNumber ?? "-" }),
  m.withdrawal_receipt_line_student({
    student: `${found.student}${found.className ? `, ${found.className}` : ""}`,
  }),
  m.withdrawal_receipt_line_amount({ amount: formatRupiah(found.amount) }),
  m.withdrawal_receipt_line_date({ date: formatDateTime(new Date(found.requestedAt)) }),
  m.withdrawal_receipt_line_approval({ requester: found.requester ?? "-" }),
];

/** One unit's synthetic desk, kept in memory. */
function unitDesk(now: () => Date) {
  const accounts = demoAccounts();
  const at = (hour: number, minute: number) => {
    const date = now();
    date.setHours(hour, minute, 0, 0);
    return date.toISOString();
  };
  const row = (
    sequence: number,
    nis: string,
    amount: number,
    requester: string,
    hour: number,
    status: DeskStatus,
    requestedByViewer = false,
  ): DeskRequest => {
    const account = accounts.find((item) => item.accountId === nis)!;
    return {
      kind: "withdrawal",
      id: `demo-${sequence}`,
      studentId: nis,
      accountId: nis,
      student: account.name,
      className: account.className,
      amount,
      balance: account.balance,
      purpose: null,
      sourceLabel: sources[0]!.label,
      requester,
      requestedByViewer,
      requestedAt: at(hour, 12),
      expiresAt: at(23, 59),
      status,
      receiptNumber: status === "approved" ? receiptOf(sequence) : null,
      note: null,
      cancelReason: null,
      version: 1,
    };
  };
  const rows = deskRows({
    accounts,
    rows: [
      row(412, "2404101", 150_000, "Andi Pratama", 7, "pending"),
      row(415, "2403108", 500_000, "Andi Pratama", 8, "pending"),
      row(409, "2405104", 250_000, "Hana Prameswari", 9, "approved"),
    ],
    receiptNumber: (item) => receiptOf(Number(item.id.split("-")[1])),
    receiptLines,
  });
  let sequence = 416;

  return {
    ...rows,
    students: () =>
      accounts
        .filter((account) => account.status === "active")
        .map(({ status: _, ...account }) => account),
    create(input: CreateWithdrawalInput) {
      const account = accounts.find((item) => item.accountId === input.accountId);
      if (!account || validateWithdrawalAmount(input.amount, account.balance, limit))
        throw problem(422, m.error_unexpected(), "validation-failed");
      const created: DeskRequest = {
        ...row(sequence, account.accountId, input.amount, "Hana Prameswari", 13, "pending", true),
        note: input.note ?? null,
      };
      sequence += 1;
      return rows.add([created])[0]!;
    },
  };
}

/** The demo desk: the same rules the API enforces, with each unit's rows and balances apart. */
export function demoWithdrawals(now: () => Date = () => new Date()): WithdrawalRepository {
  const of = perUnit(() => unitDesk(now));
  return {
    ...demoDeskPort(of),
    terms: async () => ({ enabled: true, maxPerTransaction: limit }),
    students: async (unit) => of(unit).students(),
    cashSources: async () => sources,
    create: async (input, headers) => of(unitIn(headers)).create(input),
  };
}
