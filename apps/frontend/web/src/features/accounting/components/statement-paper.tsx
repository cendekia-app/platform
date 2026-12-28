import type { FinancialStatements } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import { Letterhead, Paper } from "~/components/documents/paper";

import {
  columnTitle,
  periodText,
  reportRows,
  reportTitle,
  type ReportKind,
} from "../model/statements";
import { plain } from "../model/words";

const cell = "py-[0.6mm] align-top";
const looks = {
  heading: "font-bold *:pt-[2.5mm]",
  line: "*:first:pl-[6mm]",
  subtotal: "font-bold *:border-t *:border-current",
  total: "font-bold uppercase *:border-y *:border-current",
};

/** One statement on A4 under the letterhead, with room for both signatures. */
export function StatementPaper({
  kind,
  school,
  statements,
}: {
  kind: ReportKind;
  school: { name: string; number: string; address: string };
  statements: FinancialStatements;
}) {
  const { current, previous } = statements;
  return (
    <Paper>
      <Letterhead {...school} />
      <div className="mt-5 mb-4 text-center">
        <h2 className="doc-text-title uppercase">{reportTitle[kind]()}</h2>
        <p>{periodText(kind, current)}</p>
        <p>({m.acc_in_rupiah()})</p>
      </div>
      <table className="w-full border-collapse">
        <thead>
          <tr className="*:border-b *:border-current *:pb-[1mm]">
            <th scope="col">
              <span className="sr-only">{m.acc_line()}</span>
            </th>
            <th scope="col" className="w-[34mm] text-right">
              {columnTitle(kind, current)}
            </th>
            {previous && (
              <th scope="col" className="w-[34mm] text-right">
                {columnTitle(kind, previous)}
              </th>
            )}
          </tr>
        </thead>
        <tbody>
          {reportRows(kind, statements).map(({ key, label, level, now, before }) => (
            <tr key={key} className={cn("break-inside-avoid", looks[level])}>
              <th scope="row" className={cn(cell, "text-left [font-weight:inherit]")}>
                {label}
              </th>
              <td className={cn(cell, "text-right tabular")}>
                {now === undefined ? "" : plain(now)}
              </td>
              {previous && (
                <td className={cn(cell, "text-right tabular")}>
                  {before === undefined ? "" : plain(before)}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
      <div className="mt-10 grid break-inside-avoid grid-cols-2 gap-10 text-center">
        {[m.acc_sign_principal(), m.acc_sign_treasurer()].map((role) => (
          <div key={role}>
            <p>{role}</p>
            <div className="doc-sign-space" />
            <p>(…………………………………)</p>
          </div>
        ))}
      </div>
    </Paper>
  );
}
