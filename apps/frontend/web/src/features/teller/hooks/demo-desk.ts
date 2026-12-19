import {
  counted,
  notes,
  totals,
  validAmount,
  type Desk,
  type TellerRepository,
  type Transaction,
} from "../model/teller-repository";

const students = [
  {
    portrait: 0,
    name: "Aisyah Putri",
    nis: "4101",
    group: "4B",
    balance: 470000,
    canteen: 6000,
    limit: 10000,
  },
  {
    portrait: 1,
    name: "Citra Lestari",
    nis: "6102",
    group: "6B",
    balance: 960000,
    canteen: 0,
    limit: 15000,
  },
  {
    portrait: 2,
    name: "Bima Sobari",
    nis: "5103",
    group: "5A",
    balance: 215000,
    canteen: 12000,
    limit: 15000,
  },
  {
    portrait: 3,
    name: "Naufal Rizki",
    nis: "3104",
    group: "3A",
    balance: 18000,
    canteen: 4000,
    limit: 15000,
  },
];
const transactions: (Transaction & { owner: string })[] = [
  {
    owner: "desk-a",
    id: "SL-2292",
    at: "13.05",
    portrait: 4,
    name: "Rizky Maulana",
    group: "6B",
    kind: "charge",
    amount: 95_000,
    qr: true,
  },
  {
    owner: "desk-a",
    id: "SL-2291",
    at: "12.58",
    portrait: 2,
    name: "Bima Sobari",
    group: "5A",
    kind: "deposit",
    amount: 50_000,
    qr: true,
  },
  {
    owner: "desk-a",
    id: "SL-2290",
    at: "12.41",
    portrait: 1,
    name: "Citra Lestari",
    group: "6B",
    kind: "deposit",
    amount: 100_000,
    qr: true,
  },
  {
    owner: "desk-a",
    id: "SL-2289",
    at: "11.06",
    portrait: 3,
    name: "Naufal Rizki",
    group: "3A",
    kind: "deposit",
    amount: 20_000,
    qr: false,
  },
  {
    owner: "desk-a",
    id: "SL-2288",
    at: "10.12",
    portrait: 5,
    name: "Oktavia Rahmawati",
    group: "6A",
    kind: "deposit",
    amount: 150_000,
    qr: true,
  },
  {
    owner: "desk-a",
    id: "SL-2287",
    at: "09.47",
    portrait: 6,
    name: "Hafiz Maulana",
    group: "2C",
    kind: "deposit",
    amount: 10_000,
    qr: true,
  },
  {
    owner: "desk-a",
    id: "SL-2286",
    at: "07.31",
    portrait: 7,
    name: "Gita Ramadhani",
    group: "1A",
    kind: "deposit",
    amount: 25_000,
    qr: false,
  },
];
export function demoDesk(owner = "desk-a"): TellerRepository {
  let desk: Desk = {
    students,
    rows: transactions.filter((row) => row.owner === owner),
    opening: 200000,
    due: "13.00",
    pending: 2,
    sent: false,
    previous: [
      { day: "2026-11-06", amount: 410000, count: 9, at: "14.05", repaid: 0 },
      { day: "2026-11-05", amount: 285000, count: 7, at: "13.58", repaid: 0 },
      { day: "2026-11-04", amount: 520000, count: 12, at: "14.10", repaid: 2000 },
      { day: "2026-11-03", amount: 190000, count: 5, at: "13.40", repaid: 0 },
    ],
  };
  return {
    mine: () => desk,
    deposit({ nis, amount, qr }) {
      const student = desk.students.find((s) => s.nis === nis);
      if (!student || !validAmount(desk, student, amount)) return desk;
      const row: Transaction = {
        portrait: student.portrait,
        name: student.name,
        group: student.group,
        id: "SL-" + (2286 + desk.rows.length),
        amount,
        qr,
        kind: "deposit",
        at: "13.42",
      };
      desk = {
        ...desk,
        students: desk.students.map((s) =>
          s === student ? { ...s, balance: s.balance + amount } : s,
        ),
        rows: [row, ...desk.rows],
      };
      return desk;
    },
    handover(counts) {
      const cash = totals(desk.rows).deposit;
      if (
        desk.sent ||
        !cash ||
        ![...notes, 1].every(
          (n) => Number.isSafeInteger(counts[n] ?? 0) && (counts[n] ?? 0) >= 0,
        ) ||
        counted(counts) !== desk.opening + cash
      )
        return desk;
      desk = { ...desk, sent: true };
      return desk;
    },
  };
}
