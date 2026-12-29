import { isRupiah } from "@cendekia/core/finance";
import { m } from "@cendekia/i18n/messages";

import type { Handover, HandoverRepository } from "../model/handover-repository";

// This adapter lives only for the current page and unit. No expected values leave it before comparison.
export function demoHandovers(): HandoverRepository {
  const lines = Array.from({ length: 20 }, (_, i) => (i === 0 ? 100000 : 30000));
  const pending = new Map([
    ["ST-0187", lines.reduce((a, b) => a + b, 0)],
    ["ST-0193", 640000],
  ]);
  let rows: Handover[] = [
    { ...base("ST-0187", "4B", 20, 27, "07.40"), status: "to-count" },
    { ...base("ST-0193", "3D", 19, 26, "11.05"), status: "to-count" },
    {
      ...base("ST-0189", "5B", 23, 28, "09.20"),
      status: "mismatch",
      result: { amount: 755000, counted: 745000 },
    },
    {
      ...base("ST-0164", "6C", 21, 28, "06.11"),
      status: "with-teacher",
      late: true,
      result: { amount: 880000 },
    },
    {
      ...base("ST-0194", "1D", 14, 25, "14.00"),
      status: "with-teacher",
      result: { amount: 210000 },
    },
    { ...base("ST-0185", "5A", 26, 28, "10.12"), status: "posted", result: { amount: 1110000 } },
    { ...base("ST-0191", "2A", 22, 26, "10.40"), status: "posted", result: { amount: 980000 } },
  ];
  return {
    date: new Date("2026-11-09T07:00:00+07:00"),
    list: () => rows,
    compare(id, counted) {
      const amount = pending.get(id);
      if (amount === undefined || !isRupiah(counted) || counted <= 0) return rows;
      pending.delete(id);
      rows = rows.map((row) =>
        row.id !== id
          ? row
          : {
              ...row,
              status: counted === amount ? "matched" : "mismatch",
              result: { amount, counted, lines: id === "ST-0187" ? lines : undefined },
            },
      );
      return rows;
    },
    add({ amount, code, teacher, savers }) {
      const id = "ST-" + String(200 + rows.length);
      pending.set(id, amount);
      rows = [
        { id, code, teacher, savers, students: savers, at: "14.00", status: "to-count" },
        ...rows,
      ];
      return rows;
    },
  };
}

function base(id: string, code: string, savers: number, students: number, at: string) {
  return { id, code, teacher: m.handover_holder({ code }), savers, students, at };
}
