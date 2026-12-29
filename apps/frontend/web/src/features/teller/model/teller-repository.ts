import { isRupiah } from "@cendekia/core/finance";
export type Student = {
  portrait: number;
  name: string;
  nis: string;
  group: string;
  balance: number;
  canteen: number;
  limit: number;
};
export type Transaction = Pick<Student, "portrait" | "name" | "group"> & {
  id: string;
  at: string;
  amount: number;
  qr: boolean;
  kind: "deposit" | "charge";
};
export type Desk = {
  students: Student[];
  rows: Transaction[];
  sent: boolean;
  pending: number;
  opening: number;
  due: string;
  previous: { day: string; count: number; at: string; amount: number; repaid: number }[];
};
export type Deposit = { nis: string; qr: boolean; amount: number };
export type Counts = Record<number, number>;
export const notes = [100_000, 50_000, 20_000, 10_000, 5_000, 2_000, 1_000];
export function counted(counts: Counts) {
  return notes.reduce((sum, n) => sum + n * (counts[n] ?? 0), counts[1] ?? 0);
}
export function totals(rows: Transaction[]) {
  return rows.reduce(
    (sum, row) => {
      sum[row.kind] += row.amount;
      if (row.qr) sum.qr++;
      if (row.kind === "deposit") sum.count++;
      return sum;
    },
    { deposit: 0, charge: 0, qr: 0, count: 0 },
  );
}
export function validAmount(desk: Desk, student: Student, amount: number) {
  return (
    !desk.sent &&
    amount > 0 &&
    isRupiah(amount) &&
    Number.isSafeInteger(student.balance + amount) &&
    Number.isSafeInteger(desk.opening + totals(desk.rows).deposit + amount)
  );
}
export interface TellerRepository {
  mine(): Desk;
  deposit(input: Deposit): Desk;
  handover(counts: Counts): Desk;
}
