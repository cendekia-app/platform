import type {
  Contribution,
  ContributionList,
  UnitOfFoundation,
  UnitTransfer,
} from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";

import { ReasonDialog } from "~/components/forms/reason-dialog";

import { transfersApi } from "../hooks/transfers-api";
import type { TransferAccess } from "../model/access";
import { undoable, type Owed } from "../model/transfers";
import { AskContributionDialog } from "./ask-contribution-dialog";
import { ContributionSheet } from "./contribution-sheet";
import { EndContributionDialog } from "./end-contribution-dialog";
import { ReceiveDialog } from "./receive-dialog";
import { SendDialog } from "./send-dialog";
import { TransferSheet } from "./transfer-sheet";
import type { OpenBooks } from "./with-books";

export type TransferStep =
  | { kind: "send"; owed?: Owed }
  | { kind: "receive" | "refuse" | "read" | "undo"; transfer: UnitTransfer }
  | { kind: "ask" }
  | { kind: "contribution" | "end"; one: Contribution };

const undoWords = {
  cancel: {
    title: m.acc_move_cancel,
    about: m.acc_move_cancel_about,
    done: m.acc_move_cancelled,
  },
  receipt: { title: m.acc_move_undo, about: m.acc_move_undo_about, done: m.acc_move_undone },
  refusal: {
    title: m.acc_move_undo_refusal,
    about: m.acc_move_undo_refusal_about,
    done: m.acc_move_undone_refusal,
  },
};

/** The form, the question or the record of one step on the transfers page. */
export function TransferDialogs({
  unit,
  books,
  units,
  asked,
  can,
  step,
  onAsk,
  onDone,
  onClose,
}: {
  unit: string;
  books: OpenBooks;
  units: readonly UnitOfFoundation[];
  asked: ContributionList;
  can: TransferAccess;
  step: TransferStep;
  onAsk: (step: TransferStep) => void;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const shared = { unit, onClose };
  switch (step.kind) {
    case "send":
      return (
        <SendDialog
          {...{ ...shared, books, units }}
          owed={step.owed}
          onSaved={({ other: { name } }) => onDone(m.acc_move_sent({ name }))}
        />
      );
    case "receive":
      return (
        <ReceiveDialog
          {...{ ...shared, books }}
          transfer={step.transfer}
          onSaved={({ other: { name } }) => onDone(m.acc_move_received({ name }))}
        />
      );
    case "refuse": {
      const { name } = step.transfer.other;
      return (
        <ReasonDialog
          title={m.acc_move_refuse_title({ name })}
          about={m.acc_move_refuse_about({ name })}
          action={m.acc_move_refuse()}
          example={m.acc_move_refuse_example()}
          send={(why) => transfersApi.refuse(unit, step.transfer, why)}
          onDone={() => onDone(m.acc_move_refused({ name }))}
          onClose={onClose}
        />
      );
    }
    case "read":
      return (
        <TransferSheet
          transfer={step.transfer}
          onUndo={can.record ? () => onAsk({ kind: "undo", transfer: step.transfer }) : undefined}
          onClose={onClose}
        />
      );
    case "undo": {
      const words = undoWords[undoable(step.transfer) ?? "cancel"];
      return (
        <ReasonDialog
          title={words.title()}
          about={words.about()}
          action={words.title()}
          example={m.acc_cancel_example()}
          send={(why) => transfersApi.takeBack(unit, step.transfer, why)}
          onDone={() => onDone(words.done())}
          onClose={onClose}
        />
      );
    }
    case "ask":
      return (
        <AskContributionDialog
          {...shared}
          schools={asked.schools}
          today={asked.today}
          onSaved={({ other: { name } }) => onDone(m.acc_due_saved({ name }))}
        />
      );
    case "contribution":
      return (
        <ContributionSheet
          one={step.one}
          today={asked.today}
          onEnd={can.ask && !step.one.out ? () => onAsk({ kind: "end", one: step.one }) : undefined}
          onClose={onClose}
        />
      );
    case "end":
    default:
      return (
        <EndContributionDialog
          {...shared}
          one={step.one}
          today={asked.today}
          onSaved={() => onDone(m.acc_due_ended())}
        />
      );
  }
}
