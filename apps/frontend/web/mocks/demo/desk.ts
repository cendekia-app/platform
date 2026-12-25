import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";

import type {
  DeskDecision,
  DeskPort,
  DeskRequest,
  Guardian,
  WriteHeaders,
} from "~/components/desk/desk-request";

import { receiptPdf } from "./withdrawal-receipt";

/** Synthetic demo-only PIN; real guardian PINs are verified server-side and never shown. */
export const demoPin = "135790";
const maxPinAttempts = 5;

export const problem = (status: number, title: string, slug: string) =>
  new ApiError(status, title, undefined, `https://cendekia.app/problems/${slug}`);

const people = [
  ["2404101", "Aisyah Putri", "4B", "Rina Putri (ibu)", 470_000],
  ["2403108", "Nadia Kurnia", "3B", "Rina Kurnia (ibu)", 640_000],
  ["2405104", "Bima Pratama", "5A", "Sutrisno (ayah)", 830_000],
  ["2404112", "Fikri Maulana", "4B", "Dedi Maulana (ayah)", 410_000],
  ["2404119", "Salsa Ramadhani", "4B", "Wati Ramadhani (ibu)", 290_000],
  ["2404124", "Bagas Prakoso", "4B", "Hendra Prakoso (ayah)", 340_000],
] as const;

export type DemoAccount = {
  accountId: string;
  studentId: string;
  name: string;
  className: string;
  balance: number;
  status: "active" | "frozen";
};

export const demoAccounts = (): DemoAccount[] =>
  people.map(([nis, name, className, , balance]) => ({
    accountId: nis,
    studentId: nis,
    name,
    className,
    balance,
    status: name === "Bagas Prakoso" ? "frozen" : "active",
  }));

const guardiansOf = (studentId: string): Guardian[] => {
  const person = people.find(([nis]) => nis === studentId);
  return person ? [{ id: `guardian-${studentId}`, name: person[3], authorityKnown: true }] : [];
};

/** One unit's desk requests of one kind, kept in memory, under the same rules the API enforces. */
export function deskRows(options: {
  accounts: DemoAccount[];
  rows: DeskRequest[];
  receiptNumber: (row: DeskRequest) => string;
  receiptLines: (row: DeskRequest) => string[];
  onApproved?: (row: DeskRequest) => void;
}) {
  const { accounts } = options;
  let { rows } = options;
  const attempts = new Map<string, number>();
  const accountOf = (row: DeskRequest) => accounts.find((a) => a.accountId === row.accountId);
  const fresh = (row: DeskRequest): DeskRequest => ({
    ...row,
    balance: accountOf(row)?.balance ?? null,
  });
  const find = (id: string) => {
    const found = rows.find((item) => item.id === id);
    if (!found) throw problem(404, m.error_unexpected(), "not-found");
    return found;
  };
  const replace = (next: DeskRequest) => {
    const saved = { ...next, version: next.version + 1 };
    rows = rows.map((item) => (item.id === saved.id ? saved : item));
    return fresh(saved);
  };
  const pending = (id: string) => {
    const found = find(id);
    if (found.status !== "pending")
      throw problem(409, m.withdrawal_err_not_pending(), "request-not-pending");
    return found;
  };
  const checkPin = (id: string, pin: string) => {
    const left = attempts.get(id) ?? maxPinAttempts;
    if (left <= 0) throw problem(429, m.withdrawal_pin_locked_heading(), "pin-locked");
    if (pin === demoPin) {
      attempts.delete(id);
      return;
    }
    attempts.set(id, left - 1);
    throw left - 1 <= 0
      ? problem(429, m.withdrawal_pin_locked_heading(), "pin-locked")
      : problem(422, m.withdrawal_pin_wrong({ left: left - 1 }), "pin-incorrect");
  };

  return {
    add(created: DeskRequest[]) {
      rows = [...created, ...rows];
      return created.map(fresh);
    },
    list: () => rows.map(fresh),
    get: (id: string) => fresh(find(id)),
    cancel: (id: string, reason: string) =>
      replace({ ...pending(id), status: "cancelled", cancelReason: reason }),
    decide(id: string, { approve, pin }: DeskDecision) {
      const found = pending(id);
      checkPin(id, pin);
      if (!approve) return replace({ ...found, status: "declined" });
      const account = accountOf(found);
      if (!account || account.balance < found.amount)
        throw problem(422, m.deduction_insufficient(), "insufficient-balance");
      account.balance -= found.amount;
      options.onApproved?.(found);
      return replace({
        ...found,
        status: "approved",
        receiptNumber: options.receiptNumber(found),
      });
    },
    receipt: (id: string) => receiptPdf(options.receiptLines(find(id))),
  };
}

/** One value per unit, made on first use, so each unit's demo stays apart. */
export function perUnit<T>(make: (unit: string) => T) {
  const units = new Map<string, T>();
  return (unit: string | undefined): T => {
    const key = unit ?? "";
    const found = units.get(key) ?? make(key);
    units.set(key, found);
    return found;
  };
}

export const unitIn = (headers: WriteHeaders) => headers["X-Unit-ID"];

/** The desk half of a demo repository, over whichever unit each call names. */
export const demoDeskPort = (
  of: (unit: string | undefined) => ReturnType<typeof deskRows>,
): DeskPort => ({
  demoPinHint: demoPin,
  list: async (unit) => ({ items: of(unit).list() }),
  get: async (unit, id) => of(unit).get(id),
  guardians: async (_unit, studentId) => guardiansOf(studentId),
  cancel: async (id, reason, headers) => of(unitIn(headers)).cancel(id, reason),
  decide: async (id, decision, headers) => of(unitIn(headers)).decide(id, decision),
  receipt: async (unit, id) => of(unit).receipt(id),
});
