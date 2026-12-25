import type { FinancialStatements } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import { periodText, reportRows, reportTitle, type ReportKind } from "../model/statements";
import { plain } from "../model/words";

export const looks = {
  heading: "font-semibold *:pt-5",
  line: "*:first:pl-9",
  subtotal: "border-t font-semibold",
  total: "border-y-2 border-foreground/80 bg-subtle text-md font-semibold",
};

/** One statement on screen. The year before joins it where there is room; the paper always has both. */
export function StatementTable({
  kind,
  statements,
}: {
  kind: ReportKind;
  statements: FinancialStatements;
}) {
  const { current, previous } = statements;
  return (
    <div className="@container pb-2">
      <table className="w-full text-sm">
        <caption className="px-5 pt-5 pb-2 text-left">
          <span className="block text-md font-semibold">{reportTitle[kind]()}</span>
          <span className="text-muted-foreground">
            {periodText(kind, current)} · {m.acc_in_rupiah()}
          </span>
        </caption>
        <thead>
          <tr className="border-b text-xs text-muted-foreground *:px-5 *:py-2 *:font-medium">
            <th scope="col">
              <span className="sr-only">{m.acc_line()}</span>
            </th>
            <th scope="col" className="text-right">
              {m.acc_this_period()}
            </th>
            {previous && (
              <th scope="col" className="text-right @max-xl:hidden">
                {m.acc_year_before()}
              </th>
            )}
          </tr>
        </thead>
        <tbody>
          {reportRows(kind, statements).map(({ key, label, level, now, before }) => (
            <tr key={key} className={cn("*:px-5 *:py-2 *:align-top", looks[level])}>
              <th scope="row" className="text-left [font-weight:inherit]">
                {label}
              </th>
              <td className="text-right whitespace-nowrap tabular">
                {now === undefined ? "" : plain(now)}
              </td>
              {previous && (
                <td className="text-right whitespace-nowrap text-muted-foreground tabular @max-xl:hidden">
                  {before === undefined ? "" : plain(before)}
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
