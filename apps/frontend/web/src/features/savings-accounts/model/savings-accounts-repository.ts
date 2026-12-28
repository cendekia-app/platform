import type { SavingsAccount } from "@cendekia/api-client/finance";
import { getLocale } from "@cendekia/i18n/runtime";

import { asRupiah, compareRupiah, rupiahNumber, sumRupiah } from "~/lib/rupiah";

import type { AccountRights, AccountCommands } from "./live-actions";

export const LOW_BALANCE_THRESHOLD = 25000;

export type AccountStatus = "active" | "frozen" | "closed";
export type AccountFilterStatus = AccountStatus | "low";

export type AccountRecord = {
  id: string;
  nis: string;
  name: string;
  portrait?: string;
  classCode: string;
  /** Integer rupiah balance (>= 0). */
  balance: number;
  /** Integer rupiah spent in November (>= 0). */
  spent: number;
  last: string;
  status: AccountStatus;
  canteenLimit: number;
  opening?: { actor: string; date: string };
  card?: { number: string; printedOn: string };
  frozenReason?: string;
  events?: { status: "active" | "frozen"; reason: string; actor: string; date?: string }[];
};

export type AccountMovement = {
  day: string;
  at: string;
  title: "canteen" | "deposit" | "books" | "opening";
  /** Signed integer rupiah. */
  amount: number;
  status: "credit" | "debit" | "pending" | "carried";
};

export type ClassBalanceGroup = {
  classCode: string;
  count: number;
  totalBalance: number;
  lowCount: number;
  averageBalance: number;
};

export type LookupAccount = Omit<AccountRecord, "status"> & {
  status?: AccountStatus;
  detail?: SavingsAccount;
};
export interface SavingsAccountsRepository {
  mode: "demo" | "live";
  updatedAt: string;
  commands?: AccountCommands;
  rights?: AccountRights;
  role?: "principal" | "treasurer";
  list(): AccountRecord[] | null;
  /**
   * Live mode: the unit's accounts, limited to one class group by id when given. Null when the server has no account
   * list (501). Rejects with the API's refusal (403 included) for the page to show.
   */
  listLive?(unitId: string | null, classGroupId: string | null): Promise<LookupAccount[] | null>;
  getAccount(accountId: string, unitId?: string): Promise<LookupAccount | null>;
  getHistory(account: AccountRecord): AccountMovement[];
  setStatus(nis: string, nextStatus: "active" | "frozen", reason: string): AccountRecord[];
}

export function isLowBalance(account: Pick<AccountRecord, "status" | "balance">): boolean {
  return account.status === "active" && account.balance < LOW_BALANCE_THRESHOLD;
}

export function filterAccounts(
  rows: readonly AccountRecord[],
  status: AccountFilterStatus,
  query: string,
): AccountRecord[] {
  const needle = query.trim().toLowerCase();
  return rows
    .filter((a) => (status === "low" ? isLowBalance(a) : a.status === status))
    .filter((a) =>
      needle ? `${a.name} ${a.nis} ${a.classCode}`.toLowerCase().includes(needle) : true,
    )
    .toSorted((a, b) => compareRupiah(b.balance, a.balance));
}

export function totalActiveBalance(rows: readonly AccountRecord[]) {
  return sumRupiah(rows.filter((a) => a.status === "active").map((a) => a.balance));
}

export function groupActiveByClass(rows: readonly AccountRecord[]): ClassBalanceGroup[] {
  const map = new Map<string, { count: number; totalBalance: bigint; lowCount: number }>();
  for (const a of rows) {
    if (a.status !== "active") continue;
    const prev = map.get(a.classCode) ?? { count: 0, totalBalance: 0n, lowCount: 0 };
    map.set(a.classCode, {
      count: prev.count + 1,
      totalBalance: prev.totalBalance + asRupiah(a.balance),
      lowCount: prev.lowCount + (a.balance < LOW_BALANCE_THRESHOLD ? 1 : 0),
    });
  }
  return [...map.entries()]
    .toSorted(([a], [b]) => a.localeCompare(b, "id", { numeric: true }))
    .map(([classCode, v]) => ({
      classCode,
      count: v.count,
      totalBalance: rupiahNumber(v.totalBalance),
      lowCount: v.lowCount,
      averageBalance: rupiahNumber(v.totalBalance / BigInt(v.count)),
    }));
}

/** Six month-end integer rupiah balances ending at today's balance for the passbook chart. */
export function balanceTrend(account: Pick<AccountRecord, "balance">): {
  label: string;
  saldo: number;
}[] {
  const formatter = new Intl.DateTimeFormat(getLocale(), { month: "short", timeZone: "UTC" });
  const months = Array.from({ length: 6 }, (_, i) => formatter.format(Date.UTC(2026, 5 + i, 1)));
  const balance = asRupiah(account.balance);
  const step = ((balance * 12n) / 100000n) * 1000n;
  return months.map((label, index) => {
    const isLast = index === months.length - 1;
    const offset = step * BigInt(months.length - 1 - index);
    const wave = !isLast && index % 2 === 1 ? step / 3n : 0n;
    return {
      label,
      saldo: rupiahNumber(balance - offset + wave),
    };
  });
}
