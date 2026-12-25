import type { PayJournalEntry } from "@cendekia/api-client/payroll";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardBody, CardHeader } from "@cendekia/ui/components/card";
import { cn } from "@cendekia/ui/lib/utils";
import { BookOpenIcon } from "@phosphor-icons/react";

import { accountLabel } from "../model/words";

const cell = "px-2 py-2 text-right align-top tabular first:pl-0 last:pr-0";
const journalIcon = <BookOpenIcon />;
const total = (entries: readonly PayJournalEntry[], side: "debit" | "credit") =>
  entries.reduce((sum, entry) => sum + entry[side], 0);

/** The entry an accountant makes of this month. Cendekia does not post it (0046, Non-Goals). */
export function JournalCard({ journal }: { journal: readonly PayJournalEntry[] }) {
  const lines = journal.filter(({ debit, credit }) => debit + credit > 0);
  return (
    <Card>
      <CardHeader icon={journalIcon} title={m.pay_journal()} />
      <CardBody>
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
            {lines.map(({ account, debit, credit }) => (
              <tr key={account}>
                <th scope="row" className={cn(cell, "text-left font-medium")}>
                  {accountLabel[account]()}
                </th>
                <td className={cell}>{debit > 0 ? formatNumber(debit) : ""}</td>
                <td className={cell}>{credit > 0 ? formatNumber(credit) : ""}</td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr className="border-t font-semibold">
              <th scope="row" className={cn(cell, "text-left")}>
                {m.acc_sum()}
              </th>
              <td className={cell}>{formatNumber(total(lines, "debit"))}</td>
              <td className={cell}>{formatNumber(total(lines, "credit"))}</td>
            </tr>
          </tfoot>
        </table>
      </CardBody>
    </Card>
  );
}
