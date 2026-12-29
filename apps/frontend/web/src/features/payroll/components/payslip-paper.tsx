import type { PaySlip } from "@cendekia/api-client/payroll";
import { formatDate, formatCalendarMonth, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ReactNode } from "react";

import type { Fact } from "~/components/display/fact-list";
import { Letterhead, Paper, PrintJob } from "~/components/documents/paper";
import { useLetterhead } from "~/hooks/use-letterhead";

import { deductionFacts, earningFacts, employerFacts, yearFacts } from "./slip-facts";

type Printed = { slip: PaySlip; name: string; month: string; paidOn?: string };

/** One payslip on A4 under the letterhead, for who keeps paper. */
function PayslipPaper({
  slip,
  name,
  month,
  paidOn,
  school,
}: Printed & { school: { name: string; number: string; address: string } }) {
  const employer = employerFacts(slip);
  const year = yearFacts(slip);
  return (
    <Paper>
      <Letterhead {...school} />
      <h2 className="doc-text-title mt-5 text-center uppercase">{m.pay_slip()}</h2>
      <p className="text-center">{formatCalendarMonth(month)}</p>
      <dl className="mt-4 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3">
        <Line label={m.pay_name()}>{name}</Line>
        <Line label={m.pay_tax_status()}>{slip.terms.taxStatus}</Line>
        {paidOn && <Line label={m.pay_paid_on()}>{formatDate(paidOn)}</Line>}
      </dl>
      <Part title={m.pay_earnings()} items={earningFacts(slip)} />
      <Part title={m.pay_taken_off()} items={deductionFacts(slip)} />
      <p className="mt-4 flex justify-between border-y border-current py-[1mm] font-bold">
        <span>{m.pay_net()}</span>
        <span className="tabular">{formatRupiah(slip.net)}</span>
      </p>
      {employer.length > 0 && <Part title={m.pay_by_school()} items={employer} />}
      {year.length > 0 && <Part title={m.pay_year()} items={year} />}
    </Paper>
  );
}

const Line = ({ label, children }: { label: string; children: ReactNode }) => (
  <>
    <dt>{label}</dt>
    <dd>: {children}</dd>
  </>
);

const Part = ({ title, items }: { title: string; items: readonly Fact[] }) => (
  <section className="mt-4 break-inside-avoid">
    <h3 className="font-bold">{title}</h3>
    <dl>
      {items.map(({ label, value, strong }) => (
        <div
          key={label}
          className={strong ? "flex justify-between font-bold" : "flex justify-between"}
        >
          <dt>{label}</dt>
          <dd className="tabular">{value}</dd>
        </div>
      ))}
    </dl>
  </section>
);

/** Sends payslips to the printer, one person a page, once the letterhead is known. */
export function PrintSlips({
  unit,
  slips,
  onDone,
}: {
  unit: string;
  slips: readonly Printed[];
  onDone: () => void;
}) {
  const school = useLetterhead(unit);
  if (!school.data) return null;
  return (
    <PrintJob onDone={onDone}>
      {slips.map((printed) => (
        <PayslipPaper
          key={`${printed.slip.staffId}${printed.month}`}
          {...printed}
          school={school.data}
        />
      ))}
    </PrintJob>
  );
}
