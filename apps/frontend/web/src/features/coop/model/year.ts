import type { CoopYear } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { Fact } from "~/components/display/fact-list";

const minus = (amount: number) => formatRupiah(-amount);

const rare = (label: string, amount: number, value = formatRupiah(amount)): Fact[] =>
  amount === 0 ? [] : [{ label, value }];

/** How the result came about, line by line. A line that is zero and rare is left out. */
export function resultOf(year: CoopYear): Fact[] {
  const { opening, sales, returned, cost, differences, income, expenses, corrected, divided } =
    year;
  return [
    ...rare(m.cps_year_opening(), opening),
    { label: m.cps_year_sales(), value: formatRupiah(sales) },
    ...rare(m.cps_year_returned(), returned, minus(returned)),
    { label: m.cps_year_cost(), value: minus(cost) },
    ...rare(m.cps_year_differences(), differences),
    { label: m.cps_year_income(), value: formatRupiah(income) },
    { label: m.cps_year_expenses(), value: minus(expenses) },
    ...rare(m.cps_year_corrected(), corrected),
    ...rare(m.cps_year_divided(), divided, minus(divided)),
    { label: m.cps_result(), value: formatRupiah(year.result), strong: true },
  ];
}

/** What the cooperative has, and who it belongs to. Both sums are the same. */
export function balanceOf({ cash, bank, stock, savings, funds, result }: CoopYear): Fact[] {
  return [
    { label: m.cps_cash(), value: formatRupiah(cash) },
    { label: m.cps_bank(), value: formatRupiah(bank) },
    { label: m.cps_worth(), value: formatRupiah(stock) },
    { label: m.cps_has(), value: formatRupiah(cash + bank + stock), strong: true },
    { label: m.cop_entry(), value: formatRupiah(savings.entry) },
    { label: m.cop_regular(), value: formatRupiah(savings.regular) },
    { label: m.cop_voluntary(), value: formatRupiah(savings.voluntary) },
    ...funds.map(({ name, amount }) => ({ label: name, value: formatRupiah(amount) })),
    { label: m.cps_result(), value: formatRupiah(result) },
    {
      label: m.cps_owes(),
      value: formatRupiah(
        savings.entry +
          savings.regular +
          savings.voluntary +
          result +
          funds.reduce((sum, { amount }) => sum + amount, 0),
      ),
      strong: true,
    },
  ];
}
