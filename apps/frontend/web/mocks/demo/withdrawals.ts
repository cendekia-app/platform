import { ApiError } from "@cendekia/api-client";
import { formatDateTime, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import {
  validateWithdrawalAmount,
  type CashSource,
  type CreateWithdrawalInput,
  type DeskDecision,
  type StudentAccount,
  type WithdrawalRepository,
  type WithdrawalRequest,
  type WithdrawalStatus,
} from "~/features/withdrawals";

import { receiptPdf } from "./withdrawal-receipt";

/** Demo policy `finance.withdrawal_max_amount`, whole rupiah. */
const limit = 500_000;
const maxPinAttempts = 5;
/** Synthetic demo-only PIN; real guardian PINs are verified server-side and never shown. */
const demoPin = "135790";
/** Series prefix for Penarikan receipts (spec 0010). */
const prefix = ["P", "N"].join("");
const receiptOf = (sequence: number) => `${prefix}-${String(sequence).padStart(4, "0")}`;

const sources: CashSource[] = [{ id: "safe", label: "Brankas bendahara", kind: "safe" }];

const people = [
  ["2404101", "Aisyah Putri", "4B", "Rina Putri (ibu)", 470_000],
  ["2403108", "Nadia Kurnia", "3B", "Rina Kurnia (ibu)", 640_000],
  ["2405104", "Bima Pratama", "5A", "Sutrisno (ayah)", 830_000],
  ["2404112", "Fikri Maulana", "4B", "Dedi Maulana (ayah)", 410_000],
  ["2404119", "Salsa Ramadhani", "4B", "Wati Ramadhani (ibu)", 290_000],
] as const;

const problem = (status: number, title: string, slug: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${slug}`);

const guardians = (studentId: string) => {
  const person = people.find(([nis]) => nis === studentId);
  return person ? [{ id: `guardian-${studentId}`, name: person[3], authorityKnown: true }] : [];
};

const receiptLines = (found: WithdrawalRequest): string[] => [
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
  let accounts: StudentAccount[] = people.map(([nis, name, className, , balance]) => ({
    accountId: nis,
    studentId: nis,
    name,
    className,
    balance,
  }));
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
    status: WithdrawalStatus,
    requestedByViewer = false,
  ): WithdrawalRequest => {
    const account = accounts.find((item) => item.accountId === nis)!;
    return {
      id: `demo-${sequence}`,
      studentId: nis,
      accountId: nis,
      student: account.name,
      className: account.className,
      amount,
      balance: account.balance,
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
  let rows = [
    row(412, "2404101", 150_000, "Andi Pratama", 7, "pending"),
    row(415, "2403108", 500_000, "Andi Pratama", 8, "pending"),
    row(409, "2405104", 250_000, "Hana Prameswari", 9, "approved"),
  ];
  let sequence = 416;
  const attempts = new Map<string, number>();

  const fresh = (item: WithdrawalRequest): WithdrawalRequest => ({
    ...item,
    balance: accounts.find((account) => account.accountId === item.accountId)?.balance ?? null,
  });
  const find = (id: string) => {
    const found = rows.find((item) => item.id === id);
    if (!found) throw problem(404, m.error_unexpected(), "not-found");
    return found;
  };
  const replace = (next: WithdrawalRequest) => {
    rows = rows.map((item) => (item.id === next.id ? next : item));
    return fresh(next);
  };
  const pending = (id: string) => {
    const found = find(id);
    if (found.status !== "pending")
      throw problem(409, m.withdrawal_err_not_pending(), "request-not-pending");
    return found;
  };

  return {
    list: () => rows.map(fresh),
    get: (id: string) => fresh(find(id)),
    students: () => accounts.map((account) => ({ ...account })),
    create(input: CreateWithdrawalInput) {
      const account = accounts.find((item) => item.accountId === input.accountId);
      if (!account || validateWithdrawalAmount(input.amount, account.balance, limit))
        throw problem(422, m.error_unexpected(), "validation-failed");
      const created: WithdrawalRequest = {
        ...row(sequence, account.accountId, input.amount, "Hana Prameswari", 13, "pending", true),
        note: input.note ?? null,
      };
      sequence += 1;
      rows = [created, ...rows];
      return fresh(created);
    },
    cancel: (id: string, reason: string) =>
      replace({ ...pending(id), status: "cancelled", cancelReason: reason }),
    decide(id: string, { approve, pin }: DeskDecision) {
      const found = pending(id);
      const left = attempts.get(id) ?? maxPinAttempts;
      if (left <= 0) throw problem(429, m.withdrawal_pin_locked_heading(), "pin-locked");
      if (pin !== demoPin) {
        attempts.set(id, left - 1);
        throw left - 1 <= 0
          ? problem(429, m.withdrawal_pin_locked_heading(), "pin-locked")
          : problem(422, m.withdrawal_pin_wrong({ left: left - 1 }), "pin-incorrect");
      }
      attempts.delete(id);
      if (!approve) return replace({ ...found, status: "declined" });
      const account = accounts.find((item) => item.accountId === found.accountId)!;
      account.balance -= found.amount;
      return replace({
        ...found,
        status: "approved",
        receiptNumber: receiptOf(Number(found.id.split("-")[1])),
      });
    },
    receipt: (id: string) => receiptPdf(receiptLines(find(id))),
  };
}

/** The demo desk: the same rules the API enforces, with each unit's rows and balances apart. */
export function demoWithdrawals(now: () => Date = () => new Date()): WithdrawalRepository {
  const units = new Map<string, ReturnType<typeof unitDesk>>();
  const of = (unit: string | undefined) => {
    const key = unit ?? "";
    const desk = units.get(key) ?? unitDesk(now);
    units.set(key, desk);
    return desk;
  };

  return {
    demoPinHint: demoPin,
    terms: async () => ({ enabled: true, maxPerTransaction: limit }),
    list: async (unit) => ({ items: of(unit).list() }),
    get: async (unit, id) => of(unit).get(id),
    students: async (unit) => of(unit).students(),
    cashSources: async () => sources,
    guardians: async (_unit, studentId) => guardians(studentId),
    create: async (input, headers) => of(headers["X-Unit-ID"]).create(input),
    cancel: async (id, reason, headers) => of(headers["X-Unit-ID"]).cancel(id, reason),
    decide: async (id, decision, headers) => of(headers["X-Unit-ID"]).decide(id, decision),
    receipt: async (unit, id) => of(unit).receipt(id),
  };
}
