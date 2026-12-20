import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { asRupiah, rupiahNumber } from "./rupiah";

export function cashDifference(value: number) {
  const diff = asRupiah(value);
  if (diff === 0n) return m.closing_kpi_diff_match();
  if (diff < 0n) return m.cash_short({ amount: formatRupiah(rupiahNumber(-diff)) });
  return m.cash_over({ amount: formatRupiah(value) });
}
