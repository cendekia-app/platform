import type { Letter } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";

import { AskDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";

import { officeApi } from "../hooks/office-api";
import { LetterSheet } from "./letter-sheet";

export type LetterStep = "edit" | "submit" | "issue" | "return" | "void" | "discard";

/** The form or the question of one step of a letter. */
export function LetterDialogs({
  unit,
  letter,
  step,
  onDone,
  onDiscarded,
  onClose,
}: {
  unit: string;
  letter: Letter;
  step: LetterStep;
  onDone: (message: string, next: Letter) => void;
  onDiscarded: () => void;
  onClose: () => void;
}) {
  const done = (message: () => string) => (next: Letter) => onDone(message(), next);
  switch (step) {
    case "edit":
      return <LetterSheet {...{ unit, onClose }} one={letter} onSaved={done(m.ofc_letter_saved)} />;
    case "submit":
      return (
        <AskDialog
          title={m.ofc_submit_ask()}
          about={m.ofc_submit_about()}
          action={m.ofc_submit()}
          send={() => officeApi.submitLetter(unit, letter)}
          onDone={done(m.ofc_submitted)}
          onClose={onClose}
        />
      );
    case "issue":
      return (
        <AskDialog
          title={m.ofc_issue_ask()}
          about={m.ofc_issue_about()}
          action={m.ofc_issue()}
          send={() => officeApi.issueLetter(unit, letter)}
          onDone={(next) => onDone(m.ofc_issued({ number: next.number ?? "" }), next)}
          onClose={onClose}
        />
      );
    case "return":
      return (
        <ReasonDialog
          title={m.ofc_return()}
          about={m.ofc_return_about()}
          action={m.ofc_return()}
          example={m.ofc_return_example()}
          send={(why) => officeApi.returnLetter(unit, letter, why)}
          onDone={done(m.ofc_returned)}
          onClose={onClose}
        />
      );
    case "void":
      return (
        <ReasonDialog
          title={m.ofc_void()}
          about={m.ofc_void_about()}
          action={m.ofc_void()}
          example={m.ofc_void_example()}
          send={(why) => officeApi.voidLetter(unit, letter, why)}
          onDone={done(m.ofc_voided)}
          onClose={onClose}
        />
      );
    case "discard":
      return (
        <AskDialog
          title={m.ofc_discard_ask()}
          about={m.ofc_discard_about()}
          action={m.ofc_discard()}
          send={() => officeApi.discardLetter(unit, letter)}
          onDone={onDiscarded}
          onClose={onClose}
        />
      );
  }
  return step satisfies never;
}
