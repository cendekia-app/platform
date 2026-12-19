import { getLocale } from "@cendekia/i18n/runtime";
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

export type LookupAccount = Omit<AccountRecord, "status"> & { status?: AccountStatus };
export interface SavingsAccountsRepository {
  mode: "demo" | "live";
  updatedAt: string;
  role?: "principal" | "treasurer";
  list(): AccountRecord[] | null;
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
    .toSorted((a, b) => b.balance - a.balance);
}

export function groupActiveByClass(rows: readonly AccountRecord[]): ClassBalanceGroup[] {
  const map = new Map<string, { count: number; totalBalance: number; lowCount: number }>();
  for (const a of rows) {
    if (a.status !== "active" || !Number.isSafeInteger(a.balance)) continue;
    const prev = map.get(a.classCode) ?? { count: 0, totalBalance: 0, lowCount: 0 };
    map.set(a.classCode, {
      count: prev.count + 1,
      totalBalance: prev.totalBalance + a.balance,
      lowCount: prev.lowCount + (a.balance < LOW_BALANCE_THRESHOLD ? 1 : 0),
    });
  }
  return [...map.entries()]
    .toSorted(([a], [b]) => a.localeCompare(b, "id", { numeric: true }))
    .map(([classCode, v]) => ({
      classCode,
      count: v.count,
      totalBalance: v.totalBalance,
      lowCount: v.lowCount,
      averageBalance: v.count > 0 ? Math.trunc(v.totalBalance / v.count) : 0,
    }));
}

/** Six month-end integer rupiah balances ending at today's balance for the passbook chart. */
export function balanceTrend(account: Pick<AccountRecord, "balance">): {
  label: string;
  saldo: number;
}[] {
  const formatter = new Intl.DateTimeFormat(getLocale(), { month: "short", timeZone: "UTC" });
  const months = Array.from({ length: 6 }, (_, i) => formatter.format(Date.UTC(2026, 5 + i, 1)));
  const step = Math.trunc((account.balance * 12) / 100 / 1000) * 1000;
  return months.map((label, index) => {
    const isLast = index === months.length - 1;
    const offset = step * (months.length - 1 - index);
    const wave = !isLast && index % 2 === 1 ? Math.trunc(step / 3) : 0;
    return {
      label,
      saldo: Math.max(0, account.balance - offset + wave),
    };
  });
}
