import type { AuditFinding, FoundationAudit } from "@cendekia/api-client/consolidation";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { ReasonDialog } from "~/components/forms/reason-dialog";
import { formText } from "~/lib/form-text";

import { governanceApi as api } from "../hooks/governance-api";
import type { Governed } from "../model/reader";
import { AuditForm } from "./audit-form";
import { FindingForm } from "./finding-form";

/** `write` is the work of the office, `answer` that of the school. */
export type AuditCan = { write: boolean; answer: boolean };

export type AuditStep =
  | { kind: "plan" }
  | { kind: "change" | "find" | "close"; audit: FoundationAudit }
  | {
      kind: "edit" | "send" | "answer" | "accept" | "return" | "withdraw";
      audit: FoundationAudit;
      finding: AuditFinding;
    };

/** The form or the question of one step in an audit. */
export function AuditDialogs({
  step,
  data: { schools, today },
  unit,
  onDone,
  onClose,
}: {
  step: AuditStep;
  data: Governed<FoundationAudit>;
  unit: string;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const shared = { unit, today, onClose };
  switch (step.kind) {
    case "plan":
      return <AuditForm {...{ ...shared, schools }} onSaved={() => onDone(m.gov_audit_saved())} />;
    case "change":
      return (
        <AuditForm
          {...{ ...shared, schools }}
          audit={step.audit}
          onSaved={() => onDone(m.gov_audit_saved())}
        />
      );
    case "close":
      return (
        <TextDialog
          title={m.gov_audit_close()}
          about={m.gov_audit_close_about()}
          label={m.gov_audit_conclusion()}
          example={m.gov_audit_conclusion_example()}
          limit={5000}
          send={(text) => api.closeAudit(unit, step.audit, text)}
          onDone={() => onDone(m.gov_audit_closed_done())}
          onClose={onClose}
        />
      );
    case "find":
      return (
        <FindingForm
          {...shared}
          audit={step.audit.id}
          onSaved={() => onDone(m.gov_finding_saved())}
        />
      );
    case "edit":
      return (
        <FindingForm
          {...shared}
          audit={step.audit.id}
          finding={step.finding}
          onSaved={() => onDone(m.gov_finding_saved())}
        />
      );
    case "send":
      return (
        <AskDialog
          title={m.gov_finding_send_title({ school: step.audit.schoolName })}
          about={m.gov_finding_send_about()}
          action={m.gov_finding_send()}
          send={() => api.sendFinding(unit, step.finding)}
          onDone={() => onDone(m.gov_finding_sent())}
          onClose={onClose}
        />
      );
    case "answer":
      return (
        <TextDialog
          title={m.gov_finding_answer_act()}
          about={m.gov_finding_answer_about()}
          label={m.gov_finding_answer_label()}
          example={m.gov_finding_answer_example()}
          limit={3000}
          send={(text) => api.answerFinding(unit, step.finding, text)}
          onDone={() => onDone(m.gov_finding_answer_sent())}
          onClose={onClose}
        />
      );
    case "accept":
      return (
        <AskDialog
          title={m.gov_finding_accept_title()}
          about={m.gov_finding_accept_about({ title: step.finding.title })}
          action={m.gov_finding_accept()}
          send={() => api.decideFinding(unit, step.finding, true)}
          onDone={() => onDone(m.gov_finding_accepted())}
          onClose={onClose}
        />
      );
    case "return":
      return (
        <ReasonDialog
          title={m.gov_finding_return()}
          about={m.gov_finding_return_about()}
          action={m.gov_finding_return()}
          example={m.gov_finding_return_example()}
          send={(reason) => api.decideFinding(unit, step.finding, false, reason)}
          onDone={() => onDone(m.gov_finding_returned_done())}
          onClose={onClose}
        />
      );
    case "withdraw":
      return (
        <ReasonDialog
          title={m.gov_finding_withdraw()}
          about={
            step.finding.state === "draft"
              ? m.gov_finding_drop_about()
              : m.gov_finding_withdraw_about()
          }
          action={m.gov_finding_withdraw()}
          example={m.gov_finding_withdraw_example()}
          send={(reason) => api.withdrawFinding(unit, step.finding, reason)}
          onDone={() => onDone(m.gov_finding_withdrawn())}
          onClose={onClose}
        />
      );
  }
}

/** One longer text that the other side will read. */
function TextDialog<T>({
  title,
  about,
  label,
  example,
  limit,
  send,
  onDone,
  onClose,
}: {
  title: string;
  about: string;
  label: string;
  example: string;
  limit: number;
  send: (text: string) => Promise<T>;
  onDone: () => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={title}
      description={about}
      submit={title}
      send={(_, form) => send(formText(form, "text"))}
      onSaved={onDone}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={label} error={errors.text}>
          <Textarea
            name="text"
            required
            maxLength={limit}
            className="min-h-32"
            placeholder={example}
          />
        </Field>
      )}
    </FormDialog>
  );
}
