import type { PaySlip } from "@cendekia/api-client/payroll";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { Facts, type Fact } from "~/components/display/fact-list";

import { earns, rateText } from "../model/run";

const amount = (label: string, value: number): Fact => ({ label, value: formatRupiah(value) });
const some = (label: string, value: number) => (value === 0 ? [] : [amount(label, value)]);

/** What the lines of a slip say, with the lessons behind pay per lesson. */
const lineName = ({ name, kind, lessons, rate }: PaySlip["lines"][number]) =>
  kind === "lesson"
    ? m.pay_line_lessons({ name, count: formatNumber(lessons), rate: formatRupiah(rate) })
    : name;

export const earningFacts = (slip: PaySlip) => [
  ...slip.lines.filter(earns).map((line) => amount(lineName(line), line.amount)),
  { ...amount(m.pay_earnings_sum(), slip.earnings), strong: true },
];

/** What leaves the pay. Tax that comes back is named as such. */
export const deductionFacts = (slip: PaySlip): Fact[] => [
  ...some(m.pay_jkn(), slip.worker.health),
  ...some(m.pay_jht(), slip.worker.oldAge),
  ...some(m.pay_jp(), slip.worker.pension),
  ...(slip.tax < 0
    ? [amount(m.pay_tax_back(), slip.tax)]
    : [amount(m.pay_tax_with({ rate: rateText(slip) }), slip.tax)]),
  ...slip.lines.filter((line) => !earns(line)).map((line) => amount(line.name, line.amount)),
  { ...amount(m.pay_taken_off_sum(), slip.earnings - slip.net), strong: true },
];

export const employerFacts = ({ employer }: PaySlip) => [
  ...some(m.pay_jkn(), employer.health),
  ...some(m.pay_jkk(), employer.accident),
  ...some(m.pay_jkm(), employer.death),
  ...some(m.pay_jht(), employer.oldAge),
  ...some(m.pay_jp(), employer.pension),
];

/** How the tax of the year was calculated, step by step. */
export const yearFacts = ({ year }: PaySlip) =>
  year
    ? [
        amount(m.pay_year_gross({ count: year.months }), year.gross),
        amount(m.pay_year_job_cost(), -year.jobCost),
        ...some(m.pay_year_pension(), -year.pension),
        ...some(m.pay_kind_zakat(), -year.zakat),
        amount(m.pay_year_relief(), -year.relief),
        amount(m.pay_year_taxable(), year.taxable),
        amount(m.pay_year_tax(), year.tax),
        amount(m.pay_year_withheld(), -year.withheld),
      ]
    : [];

/** A payslip on screen: net pay first, then where it came from. */
export function SlipFacts({ slip }: { slip: PaySlip }) {
  const parts = [
    { title: m.pay_earnings(), items: earningFacts(slip) },
    { title: m.pay_taken_off(), items: deductionFacts(slip) },
    { title: m.pay_by_school(), items: employerFacts(slip) },
    { title: m.pay_year(), items: yearFacts(slip) },
  ].filter(({ items }) => items.length > 0);
  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-col gap-1">
        <span className="text-sm text-muted-foreground">{m.pay_net()}</span>
        <span className="text-2xl font-semibold tabular">{formatRupiah(slip.net)}</span>
      </div>
      {parts.map(({ title, items }) => (
        <section key={title}>
          <h3 className="text-sm font-semibold">{title}</h3>
          <Facts items={items} />
        </section>
      ))}
    </div>
  );
}
