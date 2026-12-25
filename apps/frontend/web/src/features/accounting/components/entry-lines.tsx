import type { BookEntryLine } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import { sides } from "../model/entry";
import { plain } from "../model/words";
import type { OpenBooks } from "./with-books";

const cell = "px-2 py-2 text-right align-top tabular first:pl-0 last:pr-0";

/** The debits and credits of an entry, as an accountant reads them. */
export function EntryLines({
  lines,
  books: { accounts, funds },
}: {
  lines: readonly BookEntryLine[];
  books: Pick<OpenBooks, "accounts" | "funds">;
}) {
  const sum = sides(lines);
  return (
    <table className="w-full text-sm">
      <thead>
        <tr className="border-b text-xs text-muted-foreground *:font-medium">
          <th scope="col" className={cn(cell, "text-left")}>
            {m.acc_account()}
          </th>
          <th scope="col" className={cell}>
            {m.acc_debit()}
          </th>
          <th scope="col" className={cell}>
            {m.acc_credit()}
          </th>
        </tr>
      </thead>
      <tbody className="divide-y">
        {lines.map(({ accountId, fundId, amount }) => {
          const fund = funds.find(({ id }) => id === fundId);
          return (
            <tr key={`${accountId}${fundId}${amount}`}>
              <th scope="row" className={cn(cell, "text-left font-medium")}>
                {accounts.find(({ id }) => id === accountId)?.name ?? "–"}
                {fund && !fund.general && (
                  <span className="block font-normal text-muted-foreground">{fund.name}</span>
                )}
              </th>
              <td className={cell}>{amount > 0 ? plain(amount) : ""}</td>
              <td className={cell}>{amount < 0 ? plain(-amount) : ""}</td>
            </tr>
          );
        })}
      </tbody>
      <tfoot>
        <tr className="border-t font-semibold">
          <th scope="row" className={cn(cell, "text-left")}>
            {m.acc_sum()}
          </th>
          <td className={cell}>{plain(sum.debit)}</td>
          <td className={cell}>{plain(sum.credit)}</td>
        </tr>
      </tfoot>
    </table>
  );
}
