import type { ClassSavings, Handover } from "~/features/class-savings";

import { accountsOf, balanceOf } from "./savings";
import type { DemoData } from "./seed";

// The preview's deposit pattern, in thousands of rupiah. The envelope is still awaiting a count.
const amounts = [
  50, 20, 100, 200, 50, 0, 0, 0, 75, 25, 50, 30, 40, 25, 60, 30, 50, 20, 75, 30, 50, 25, 40, 50, 50,
  50, 50,
];
const usual = [
  50, 20, 100, 10, 50, 20, 25, 10, 75, 25, 50, 30, 40, 20, 60, 30, 50, 20, 75, 25, 50, 25, 40, 50,
  50, 50, 50,
];

export function classSavingsOf(data: DemoData, unitId: string): ClassSavings | null {
  const unit = data.units.find((u) => u.id === unitId);
  if (!unit) return null;
  const accounts = accountsOf(data, unitId);
  const group = accounts.find((a) => a.classGroup === "4B")?.classGroup ?? accounts[0]?.classGroup;
  if (!group) return null;
  const students = accounts
    .filter((a) => a.classGroup === group)
    .map((a, i) => {
      const base = usual[i % usual.length]! * 1000;
      const amount = amounts[i % amounts.length]! * 1000;
      return {
        monthDeposits: amount,
        usage: { week: (i % 3) * 5000, month: (i % 3) * 5000 + (i % 5) * 10000 },
        nis: a.nis,
        name: a.studentName,
        balance: balanceOf(data, a.id),
        amount,
        usual: base,
        weeks: [3, 4, 5, 6].map((n) => (base / 10) * (6 + (((i + 2) * n) % 7))),
      };
    });
  const posted = (
    id: string,
    date: string,
    at: string,
    amount: number,
    count: number,
    difference = 0,
  ): Handover => {
    const savers = Math.min(count, students.length);
    // Allocate each synthetic handover in whole thousands, including its remainder.
    const share = Math.floor(amount / 1000 / savers) * 1000;
    students.slice(0, savers).forEach((student, i) => {
      student.monthDeposits += share + (i === 0 ? amount - share * savers : 0);
    });
    return { id, date, at, amount, savers, difference, posted: true };
  };
  return {
    unitName: unit.name,
    group,
    students,
    history: [
      {
        id: "ST-0187",
        date: "2026-11-09",
        at: "07.40",
        amount: students.reduce((sum, s) => sum + s.amount, 0),
        savers: students.filter((s) => s.amount > 0).length,
        difference: 0,
        posted: false,
      },
      posted("ST-0171", "2026-11-06", "11.20", 1180000, 25),
      posted("ST-0158", "2026-11-05", "10.02", 845000, 21),
      posted("ST-0142", "2026-11-04", "10.15", 1105000, 24, 5000),
      posted("ST-0127", "2026-11-03", "09.48", 960000, 22),
      posted("ST-0109", "2026-11-02", "10.30", 1030000, 23),
    ],
  };
}
