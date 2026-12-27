import type { Graduation } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";

import { AskDialog, MissingDialog } from "~/components/forms/ask-dialog";
import { ReasonDialog } from "~/components/forms/reason-dialog";

import { officeApi } from "../hooks/office-api";
import { missingLines } from "../model/graduation";
import type { GraduateDrafts } from "../model/marks";
import { AveragesSheet } from "./averages-sheet";
import { MarksImport } from "./marks-import";
import { SetupSheet } from "./setup-sheet";
import { SubjectsSheet } from "./subjects-sheet";

export type GraduationStep =
  | "setup"
  | "subjects"
  | "fill"
  | "import"
  | "missing"
  | "submit"
  | "issue"
  | "return";

/** The form or the question of one step. */
export function GraduationDialogs({
  unit,
  g,
  step,
  onBring,
  onDone,
  onClose,
}: {
  unit: string;
  g: Graduation;
  step: GraduationStep;
  onBring: (drafts: GraduateDrafts) => void;
  onDone: (message: string, next: Graduation) => void;
  onClose: () => void;
}) {
  const done = (message: () => string) => (next: Graduation) => onDone(message(), next);
  const issued = g.state === "issued";
  switch (step) {
    case "setup":
      return <SetupSheet {...{ unit, onClose }} one={g} onSaved={done(m.ofc_graduation_saved)} />;
    case "subjects":
      return <SubjectsSheet {...{ unit, g, onClose }} onSaved={done(m.ofc_subjects_saved)} />;
    case "fill":
      return <AveragesSheet {...{ unit, g, onClose }} onSaved={done(m.ofc_filled)} />;
    case "import":
      return g.subjects.length ? (
        <MarksImport {...{ g, onBring, onClose }} />
      ) : (
        <MissingDialog
          title={m.ofc_missing_subjects()}
          lines={[m.ofc_missing_subjects_how()]}
          onClose={onClose}
        />
      );
    case "missing":
      return <MissingDialog title={m.ofc_incomplete()} lines={missingLines(g)} onClose={onClose} />;
    case "submit":
      return (
        <AskDialog
          title={m.ofc_submit_ask()}
          about={m.ofc_submit_about()}
          action={m.ofc_submit()}
          send={() => officeApi.submitGraduation(unit, g)}
          onDone={done(m.ofc_submitted)}
          onClose={onClose}
        />
      );
    case "issue":
      return (
        <AskDialog
          title={m.ofc_graduation_issue_ask()}
          about={m.ofc_graduation_issue_about()}
          action={m.ofc_issue()}
          send={() => officeApi.issueGraduation(unit, g)}
          onDone={done(m.ofc_graduation_issued)}
          onClose={onClose}
        />
      );
    case "return":
      return (
        <ReasonDialog
          title={issued ? m.ofc_reopen() : m.ofc_return()}
          about={issued ? m.ofc_reopen_about() : m.ofc_return_about()}
          action={issued ? m.ofc_reopen() : m.ofc_return()}
          example={issued ? m.ofc_reopen_example() : m.ofc_return_example()}
          send={(why) => officeApi.returnGraduation(unit, g, why)}
          onDone={done(issued ? m.ofc_reopened : m.ofc_returned)}
          onClose={onClose}
        />
      );
  }
  return step satisfies never;
}
