import type { BookAccount, BookEntry, BookFund } from "@cendekia/api-client/accounting";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { AskDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";

import { booksApi } from "../hooks/books-api";
import { monthOf } from "../model/months";
import { AccountSheet } from "./account-sheet";
import { EntryReader } from "./entry-reader";
import { FundSheet } from "./fund-sheet";
import { LinesSheet } from "./lines-sheet";
import { MoveSheet } from "./move-sheet";
import type { OpenBooks } from "./with-books";

export type JournalStep =
  | { kind: "record" | "general" | "opening" }
  | { kind: "read" | "cancel"; entry: BookEntry }
  | { kind: "close" | "reopen"; through: string }
  | { kind: "account"; one?: BookAccount }
  | { kind: "fund"; one?: BookFund };

/** The form or the question of one step in the journal. */
export function JournalDialogs({
  unit,
  books,
  step,
  canCancel,
  onAsk,
  onDone,
  onClose,
}: {
  unit: string;
  books: OpenBooks;
  step: JournalStep;
  canCancel: boolean;
  onAsk: (step: JournalStep) => void;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const { calendar } = books;
  switch (step.kind) {
    case "record":
      return (
        <MoveSheet
          {...{ unit, books, onClose }}
          onGeneral={() => onAsk({ kind: "general" })}
          onSaved={({ number }) => onDone(m.acc_recorded({ number }))}
        />
      );
    case "general":
    case "opening":
      return (
        <LinesSheet
          key={step.kind}
          {...{ unit, books, onClose }}
          opening={step.kind === "opening"}
          onSaved={({ number }) => onDone(m.acc_recorded({ number }))}
        />
      );
    case "read":
      return (
        <EntryReader
          {...{ books, onClose }}
          entry={step.entry}
          onCancel={canCancel ? () => onAsk({ kind: "cancel", entry: step.entry }) : undefined}
        />
      );
    case "cancel":
      return (
        <ReasonDialog
          title={m.acc_cancel({ number: step.entry.number })}
          about={m.acc_cancel_about()}
          action={m.acc_cancel_action()}
          example={m.acc_cancel_example()}
          send={(why, key) => booksApi.cancel(unit, key, step.entry.id, why)}
          onDone={({ number }) => onDone(m.acc_cancelled({ number }))}
          onClose={onClose}
        />
      );
    case "close": {
      const month = formatCalendarMonth(monthOf(step.through));
      return (
        <AskDialog
          title={m.acc_close_ask({ month })}
          about={m.acc_close_about()}
          action={m.acc_close({ month })}
          send={() => booksApi.close(unit, calendar.version, step.through)}
          onDone={() => onDone(m.acc_closed_done({ month }))}
          onClose={onClose}
        />
      );
    }
    case "reopen": {
      const month = formatCalendarMonth(monthOf(step.through));
      return (
        <ReasonDialog
          title={m.acc_reopen_ask({ month })}
          about={m.acc_reopen_about()}
          action={m.acc_reopen()}
          example={m.acc_reopen_example()}
          send={(why) => booksApi.reopen(unit, calendar.version, why)}
          onDone={() => onDone(m.acc_reopened({ month }))}
          onClose={onClose}
        />
      );
    }
    case "account":
      return (
        <AccountSheet
          {...{ unit, onClose }}
          one={step.one}
          onSaved={() => onDone(m.acc_account_saved())}
        />
      );
    case "fund":
    default:
      return (
        <FundSheet
          {...{ unit, onClose }}
          one={step.one}
          onSaved={() => onDone(m.acc_fund_saved())}
        />
      );
  }
}
