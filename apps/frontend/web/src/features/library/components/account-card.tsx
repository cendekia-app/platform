import type { LibraryAccount, LibraryLoan } from "@cendekia/api-client/library";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Field } from "@cendekia/ui/components/field";
import { BooksIcon, UserIcon } from "@phosphor-icons/react";
import { useState } from "react";

import type { useLending } from "../hooks/use-lending";
import { day, groupOf, lateText, nameOf } from "../model/loan";

const userIcon = <UserIcon />;
const booksIcon = <BooksIcon />;

/** Whom the desk serves: how many books they may still take, and what they have. */
export function AccountCard({
  account: { reader, loans, room, renewals },
  desk,
}: {
  account: LibraryAccount;
  desk: ReturnType<typeof useLending>;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  return (
    <Card>
      <CardHeader
        icon={userIcon}
        title={nameOf(reader)}
        description={groupOf(reader)}
        actions={
          <Button variant="ghost" onClick={desk.finish}>
            {m.lib_done()}
          </Button>
        }
      />
      <div className="flex flex-wrap items-end justify-between gap-4 border-b px-5 py-4">
        <p className="flex flex-col text-sm text-muted-foreground">
          {m.lib_room()}
          <span className="text-base font-semibold text-foreground tabular">
            {room ? m.lib_room_left({ count: formatNumber(room) }) : m.lib_room_none()}
          </span>
        </p>
        <Field label={m.lib_due_on()} className="w-full sm:w-56">
          <DatePicker
            clearable
            min={today}
            placeholder={m.lib_due_by_rules()}
            value={desk.dueOn}
            onChange={desk.setDueOn}
          />
        </Field>
      </div>
      {loans.length ? (
        <ul className="flex flex-col divide-y px-5">
          {loans.map((loan) => (
            <Loan key={loan.id} {...{ loan, desk }} extendable={loan.renewals < renewals} />
          ))}
        </ul>
      ) : (
        <EmptyState icon={booksIcon} title={m.lib_nothing_borrowed()} />
      )}
    </Card>
  );
}

function Loan({
  loan,
  desk,
  extendable,
}: {
  loan: LibraryLoan;
  desk: ReturnType<typeof useLending>;
  extendable: boolean;
}) {
  const { title, code, dueOn, lateDays, reader } = loan;
  return (
    <li className="flex flex-col gap-3 py-4 text-sm">
      <div className="flex items-start justify-between gap-4">
        <div className="flex min-w-0 flex-col gap-0.5">
          <span className="font-medium">{title}</span>
          <span className="text-muted-foreground tabular">{code}</span>
        </div>
        {lateDays > 0 ? (
          <Badge tone="danger" className="shrink-0">
            {lateText(lateDays)}
          </Badge>
        ) : (
          <span className="shrink-0 text-right text-muted-foreground tabular">
            {m.lib_until({ day: day(dueOn) })}
          </span>
        )}
      </div>
      <div className="flex flex-wrap gap-2">
        <Button
          disabled={desk.busy}
          aria-label={m.lib_return_one({ title })}
          onClick={() => desk.takeBack(loan)}
        >
          {m.lib_return()}
        </Button>
        {/* A late book has to come back before it goes out again. */}
        {extendable && !lateDays && !reader.left && (
          <Button
            disabled={desk.busy}
            aria-label={m.lib_renew_one({ title })}
            onClick={() => desk.renew(loan)}
          >
            {m.lib_renew()}
          </Button>
        )}
      </div>
    </li>
  );
}
