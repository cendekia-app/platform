import type { Denomination } from "@cendekia/api-client/setting";

import { asRupiah, compareRupiah, rupiahNumber } from "~/lib/rupiah";

export const denominationKey = (d: Denomination) => d.form + "-" + d.value;

export function orderedDenominations(rows: Denomination[]) {
  if (!rows.length || new Set(rows.map(denominationKey)).size !== rows.length) return null;
  return rows.toSorted((a, b) =>
    a.form === b.form ? compareRupiah(b.value, a.value) : a.form === "note" ? -1 : 1,
  );
}

export function physicalCount(rows: Denomination[], counts: Record<string, number>) {
  let total = 0n;
  const items = rows.map((d) => {
    const quantity = counts[denominationKey(d)] ?? 0;
    const subtotal = asRupiah(d.value) * BigInt(quantity);
    total += subtotal;
    return { ...d, quantity, subtotal: rupiahNumber(subtotal) };
  });
  return { items, total: rupiahNumber(total) };
}
