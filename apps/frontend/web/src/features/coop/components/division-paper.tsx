import type { CoopProfit } from "@cendekia/api-client/coop";
import { formatDate, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ComponentProps, ReactNode } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";
import { PaperSheet } from "~/components/documents/paper-sheet";
import { useLetterhead } from "~/hooks/use-letterhead";

import { percentText } from "../model/division";

/** The list for the members' meeting as it prints (0071 UX-004). */
export function DivisionSheet({
  unit,
  year,
  profit,
  onClose,
}: {
  unit: string;
  year: number;
  profit: CoopProfit;
  onClose: () => void;
}) {
  const school = useLetterhead(unit);
  return (
    <PaperSheet
      title={m.cps_paper_title({ year: String(year) })}
      description={m.cps_division()}
      query={school}
      paper={school.data && <DivisionPaper school={school.data} year={year} profit={profit} />}
      onClose={onClose}
    />
  );
}

const Cell = ({ end, children }: { end?: boolean; children: ReactNode }) => (
  <td
    className={
      end ? "border px-1.5 py-0.5 text-right whitespace-nowrap tabular" : "border px-1.5 py-0.5"
    }
  >
    {children}
  </td>
);

function DivisionPaper({
  school,
  year,
  profit: { amount, parts, shares, meetingOn },
}: {
  school: ComponentProps<typeof Letterhead>;
  year: number;
  profit: CoopProfit;
}) {
  const heads = [
    m.cps_number(),
    m.cps_member(),
    m.cps_from_savings(),
    m.cps_from_purchases(),
    m.cps_gets(),
    m.cps_signature(),
  ];
  return (
    <Paper>
      <Letterhead {...school} />
      <h1 className="mt-4 text-center font-bold uppercase">
        {m.cps_paper_title({ year: String(year) })}
      </h1>
      <p className="mt-3">
        {meetingOn
          ? m.cps_paper_decided({
              amount: formatRupiah(amount),
              day: formatDate(new Date(meetingOn)),
            })
          : m.cps_paper_proposed({ amount: formatRupiah(amount) })}
      </p>
      <table className="mt-3 w-full border-collapse">
        <tbody>
          {parts.map(({ name, permille, amount: part }) => (
            <tr key={name}>
              <Cell>{name}</Cell>
              <Cell end>{m.cps_percent({ percent: percentText(permille) })}</Cell>
              <Cell end>{formatRupiah(part)}</Cell>
            </tr>
          ))}
        </tbody>
      </table>
      <table className="mt-4 w-full border-collapse">
        <thead>
          <tr>
            {heads.map((head) => (
              <th key={head} className="border px-1.5 py-0.5 text-left first:whitespace-nowrap">
                {head}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {shares.map(({ memberId, number, name, className, fromSavings, fromPurchases }) => (
            <tr key={memberId}>
              <Cell>{formatNumber(number)}</Cell>
              <Cell>{[name, className].filter(Boolean).join(", ")}</Cell>
              <Cell end>{formatRupiah(fromSavings)}</Cell>
              <Cell end>{formatRupiah(fromPurchases)}</Cell>
              <Cell end>{formatRupiah(fromSavings + fromPurchases)}</Cell>
              <Cell>{""}</Cell>
            </tr>
          ))}
        </tbody>
      </table>
    </Paper>
  );
}
