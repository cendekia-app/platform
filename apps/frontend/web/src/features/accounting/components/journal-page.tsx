import type { BookEntry } from "@cendekia/api-client/accounting";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Segmented } from "@cendekia/ui/components/segmented";
import { LockIcon, LockOpenIcon, PlusIcon } from "@phosphor-icons/react";
import { useQueryClient } from "@tanstack/react-query";
import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";
import { useState } from "react";
import { toast } from "sonner";

import { MonthSwitch } from "~/components/page/month-switch";

import { keys } from "../hooks/books-api";
import type { JournalAccess } from "../model/access";
import { isClosed, monthDays, monthOf, monthToClose } from "../model/months";
import { AccountsView } from "./accounts-view";
import { EntriesView } from "./entries-view";
import { FinanceView } from "./finance-view";
import { JournalDialogs, type JournalStep } from "./journal-dialogs";
import { LedgerPage } from "./ledger-page";
import { WithBooks, type OpenBooks } from "./with-books";

/** The journal of a month: what the school recorded, what finance posted, and the balance of every account (spec 0053). */
export function JournalPage({ unit, can }: { unit: string | null; can: JournalAccess }) {
  return (
    <WithBooks unit={unit} title={m.nav_journal()} canSetUp={can.setUp}>
      {(books) => unit && <Journal {...{ unit, can, books }} />}
    </WithBooks>
  );
}

const views = ["entries", "finance", "accounts"] as const;
type View = (typeof views)[number];
const viewLabel: Record<View, () => string> = {
  entries: m.acc_view_entries,
  finance: m.acc_view_finance,
  accounts: m.acc_view_accounts,
};

function Journal({ unit, can, books }: { unit: string; can: JournalAccess; books: OpenBooks }) {
  const client = useQueryClient();
  const { calendar, today } = books;
  const [wanted, go] = useQueryState("bulan", parseAsString);
  const [view, show] = useQueryState("lihat", parseAsStringLiteral(views).withDefault("entries"));
  const [account, openAccount] = useQueryState(
    "akun",
    parseAsString.withOptions({ history: "push" }),
  );
  const [step, ask] = useState<JournalStep>();
  const [first, last] = [monthOf(calendar.since), monthOf(today)];
  const month = wanted && wanted >= first && wanted <= last ? wanted : last;
  const closed = isClosed(calendar, monthDays(month).to);
  const switcher = <MonthSwitch {...{ month, first, last }} onGo={(next) => void go(next)} />;

  const done = (message: string) => {
    void client.invalidateQueries({ queryKey: keys.all(unit) });
    ask(undefined);
    toast.success(message);
  };
  const dialogs = step && (
    <JournalDialogs
      {...{ unit, books, step }}
      canCancel={can.record}
      onAsk={ask}
      onDone={done}
      onClose={() => ask(undefined)}
    />
  );
  if (account)
    return (
      <>
        <LedgerPage
          key={account}
          {...{ unit, account, month, books, switcher }}
          onEdit={can.setUp ? (one) => ask({ kind: "account", one }) : undefined}
          onBack={() => void openAccount(null)}
        />
        {dialogs}
      </>
    );
  return (
    <Page className="wrap-anywhere">
      <PageHeader
        title={m.nav_journal()}
        actions={
          <JournalActions can={can} calendar={calendar} month={month} today={today} onAsk={ask} />
        }
      />
      {calendar.reopenReason && (
        <Notice tone="warning" title={m.acc_reopened_notice({ reason: calendar.reopenReason })} />
      )}
      <Block className="flex flex-wrap items-center justify-between gap-3">
        <Segmented<View>
          className="self-start"
          label={m.nav_journal()}
          value={view}
          onChange={(next) => void show(next)}
          options={views.map((value) => ({ value, label: viewLabel[value]() }))}
        />
        <div className="flex items-center gap-2 max-sm:w-full max-sm:justify-between">
          {closed && <Badge tone="neutral">{m.acc_closed()}</Badge>}
          {switcher}
        </div>
      </Block>
      <Block>
        {view === "entries" && (
          <EntriesView
            key={month}
            {...{ unit, month, books }}
            canRecord={can.record}
            onOpen={(entry: BookEntry) => ask({ kind: "read", entry })}
            onOpening={() => ask({ kind: "opening" })}
          />
        )}
        {view === "finance" && <FinanceView {...{ unit, month, books }} />}
        {view === "accounts" && (
          <AccountsView
            {...{ unit, month, books }}
            canChange={can.setUp}
            onOpen={(id) => void openAccount(id)}
            onAsk={ask}
          />
        )}
      </Block>
      {dialogs}
    </Page>
  );
}

function JournalActions({
  can,
  calendar,
  month,
  today,
  onAsk,
}: {
  can: JournalAccess;
  calendar: OpenBooks["calendar"];
  month: string;
  today: string;
  onAsk: (step: JournalStep) => void;
}) {
  const closing = can.close ? monthToClose(calendar, today) : undefined;
  const reopens = can.reopen && calendar.closedThrough === monthDays(month).to;
  return (
    <>
      {reopens && (
        <Button onClick={() => onAsk({ kind: "reopen", through: monthDays(month).to })}>
          <LockOpenIcon aria-hidden />
          {m.acc_reopen()}
        </Button>
      )}
      {closing && (
        <Button onClick={() => onAsk({ kind: "close", through: closing })}>
          <LockIcon aria-hidden />
          {m.acc_close({ month: formatCalendarMonth(monthOf(closing)) })}
        </Button>
      )}
      {can.record && (
        <Button variant="primary" onClick={() => onAsk({ kind: "record" })}>
          <PlusIcon aria-hidden />
          {m.acc_record()}
        </Button>
      )}
    </>
  );
}
