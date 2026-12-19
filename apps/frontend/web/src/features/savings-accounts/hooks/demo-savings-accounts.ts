import { m } from "@cendekia/i18n/messages";

import { asRupiah, rupiahNumber } from "~/lib/rupiah";

import type {
  AccountMovement,
  AccountRecord,
  SavingsAccountsRepository,
} from "../model/savings-accounts-repository";

const STAR_NIS = "2401001";

const AISYAH_HISTORY: AccountMovement[] = [
  { day: "today", at: "09.52", title: "canteen", amount: -6000, status: "debit" },
  {
    day: "today",
    at: "07.40",
    title: "deposit",
    amount: 50000,
    status: "pending",
  },
  {
    day: "2026-11-06",
    at: "11.20",
    title: "deposit",
    amount: 50000,
    status: "credit",
  },
  {
    day: "2026-11-04",
    at: "10.15",
    title: "deposit",
    amount: 50000,
    status: "credit",
  },
  {
    day: "2026-11-02",
    at: "08.10",
    title: "books",
    amount: -24000,
    status: "debit",
  },
  {
    day: "2026-10-31",
    at: "—",
    title: "opening",
    amount: 400000,
    status: "carried",
  },
];

const INITIAL_ACCOUNTS: AccountRecord[] = [
  {
    id: "acc-2401001",
    portrait: "/demo/savings/6.svg",
    nis: STAR_NIS,
    name: "Aisyah Putri",
    classCode: "4B",
    balance: 470000,
    spent: 30000,
    last: "today",
    status: "active",
    canteenLimit: 10000,
  },
  {
    id: "acc-2401002",
    portrait: "/demo/savings/10.svg",
    nis: "2401002",
    name: "Dimas Ardiansyah",
    classCode: "4B",
    balance: 20000,
    spent: 96000,
    last: "today",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401003",
    portrait: "/demo/savings/2.svg",
    nis: "2401003",
    name: "Bima Pratama",
    classCode: "5A",
    balance: 830000,
    spent: 118000,
    last: "today",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401004",
    portrait: "/demo/savings/7.svg",
    nis: "2401004",
    name: "Rafa Sobari",
    classCode: "6A",
    balance: 450000,
    spent: 61000,
    last: "2026-11-06",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401005",
    portrait: "/demo/savings/4.svg",
    nis: "2401005",
    name: "Nadia Kurnia",
    classCode: "3B",
    balance: 640000,
    spent: 35000,
    last: "2026-11-05",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401006",
    portrait: "/demo/savings/5.svg",
    nis: "2401006",
    name: "Arif Nugroho",
    classCode: "6C",
    balance: 610000,
    spent: 87000,
    last: "2026-11-03",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401007",
    portrait: "/demo/savings/9.svg",
    nis: "2401007",
    name: "Keisha Anindya",
    classCode: "2A",
    balance: 195000,
    spent: 27000,
    last: "today",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401008",
    portrait: "/demo/savings/11.svg",
    nis: "2401008",
    name: "Galih Saputra",
    classCode: "1B",
    balance: 12000,
    spent: 45000,
    last: "2026-11-04",
    status: "frozen",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401009",
    portrait: "/demo/savings/3.svg",
    nis: "2401009",
    name: "Tiara Maharani",
    classCode: "5B",
    balance: 700000,
    spent: 74000,
    last: "today",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401010",
    portrait: "/demo/savings/8.svg",
    nis: "2401010",
    name: "Fadli Rahman",
    classCode: "3D",
    balance: 285000,
    spent: 31000,
    last: "today",
    status: "active",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401011",
    portrait: "/demo/savings/12.svg",
    nis: "2401011",
    name: "Nayla Putri",
    classCode: "4C",
    balance: 0,
    spent: 0,
    last: "—",
    status: "closed",
    canteenLimit: 15000,
  },
  {
    id: "acc-2401012",
    portrait: "/demo/savings/1.svg",
    nis: "2401012",
    name: "Rizky Maulana",
    classCode: "6B",
    balance: 905000,
    spent: 143000,
    last: "today",
    status: "active",
    canteenLimit: 15000,
  },
];

/** Demo-only repository scoped to the current page instance; never used when live mode is active. */
export function demoSavingsAccounts(
  role?: SavingsAccountsRepository["role"],
  actor = "",
): SavingsAccountsRepository {
  let rows: AccountRecord[] = structuredClone(INITIAL_ACCOUNTS);
  for (const account of rows) {
    account.opening = { actor: "Fadilah", date: "2025-07-15" };
    account.card = { number: `0412-${account.nis}`, printedOn: "2025-07-15" };
    if (account.status === "frozen") {
      account.frozenReason = m.savings_lost_card();
      account.events = [
        { status: "frozen", reason: account.frozenReason, actor: "Sri Rahayu", date: "2026-11-04" },
      ];
    }
  }
  return {
    role,
    mode: "demo",
    updatedAt: "13.42",
    list: () => rows,
    async getAccount(accountId) {
      return rows.find((a) => a.id === accountId || a.nis === accountId) ?? null;
    },
    getHistory(account) {
      if (account.nis === STAR_NIS) return AISYAH_HISTORY;
      const deposit = account.balance < 25000 ? account.balance : 25000;
      const movements: AccountMovement[] = [];
      if (deposit > 0)
        movements.push({
          day: account.last,
          at: "10.12",
          title: "deposit",
          amount: deposit,
          status: "credit",
        });
      return [
        ...movements,
        {
          day: "2026-10-31",
          at: "—",
          title: "opening",
          amount: rupiahNumber(asRupiah(account.balance) - asRupiah(deposit)),
          status: "carried",
        },
      ];
    },
    setStatus(nis, nextStatus, reason) {
      if (!role || (nextStatus === "active" && role !== "principal")) return rows;
      const trimmed = reason.trim();
      if (trimmed.length < 5) return rows;
      const updated = rows.slice();
      const index = rows.findIndex((row) => row.nis === nis);
      const row = rows[index];
      if (!row || row.status === nextStatus || row.status === "closed") return rows;
      updated[index] = {
        ...row,
        status: nextStatus,
        events: [{ status: nextStatus, reason: trimmed, actor }, ...(row.events ?? [])],
        frozenReason: nextStatus === "frozen" ? trimmed : undefined,
      };
      rows = updated;
      return rows;
    },
  };
}
