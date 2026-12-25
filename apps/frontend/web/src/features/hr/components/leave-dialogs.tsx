import type { StaffLeave } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { hrApi } from "../hooks/hr-api";
import { daysText, kindLabel, stateLabel, stateTone } from "../model/leave";
import { period } from "../model/period";
import { DetailSheet } from "./detail-sheet";

type Decision = "approved" | "declined" | "revoked";
type Step = Decision | "withdrawn";
const said: Record<Step, () => string> = {
  approved: m.hr_approved,
  declined: m.hr_declined,
  revoked: m.hr_revoked,
  withdrawn: m.hr_withdrawn,
};

/** One request in full, and then the step the reader takes with it. */
export function LeaveDialogs({
  unit,
  leave,
  foundation,
  onDone,
  onClose,
}: {
  unit: string;
  leave: StaffLeave;
  /** The reader writes down what the foundation decided, so an approval says who that was. */
  foundation: boolean;
  onDone: (message: string) => void;
  onClose: () => void;
}) {
  const [step, take] = useState<Step>();
  if (!step) return <LeaveDetail leave={leave} onStep={take} onClose={onClose} />;
  const done = () => onDone(said[step]());
  const about = m.hr_approve_about({
    name: leave.name || kindLabel[leave.kind](),
    period: period(leave.startsOn, leave.endsOn),
  });
  if (step === "withdrawn")
    return (
      <AskDialog
        title={m.hr_withdraw_title()}
        about={m.hr_withdraw_about()}
        action={m.hr_withdraw()}
        send={() => hrApi.withdraw(unit, leave)}
        onDone={done}
        onClose={onClose}
      />
    );
  if (step === "approved" && !foundation)
    return (
      <AskDialog
        title={m.hr_approve_title()}
        about={about}
        action={m.hr_approve()}
        send={() => hrApi.decide(unit, leave, step)}
        onDone={done}
        onClose={onClose}
      />
    );
  return <NoteSheet {...{ unit, leave, step, about }} onDone={done} onClose={onClose} />;
}

function LeaveDetail({
  leave,
  onStep,
  onClose,
}: {
  leave: StaffLeave;
  onStep: (step: Step) => void;
  onClose: () => void;
}) {
  const waits = leave.state === "requested";
  return (
    <DetailSheet
      title={leave.name || kindLabel[leave.kind]()}
      items={[
        {
          label: m.hr_state(),
          value: <Badge tone={stateTone[leave.state]}>{stateLabel[leave.state]()}</Badge>,
        },
        { label: m.hr_kind(), value: kindLabel[leave.kind]() },
        { label: m.hr_period(), value: period(leave.startsOn, leave.endsOn) },
        { label: m.hr_length(), value: daysText(leave.days) },
        { label: m.hr_reason(), value: leave.reason },
        { label: m.hr_substitute(), value: leave.substitute || "–" },
        ...(leave.note ? [{ label: m.hr_note(), value: leave.note }] : []),
      ]}
      actions={
        (leave.canWithdraw || leave.canDecide) && (
          <>
            {leave.canWithdraw && (
              <Button onClick={() => onStep("withdrawn")}>{m.hr_withdraw()}</Button>
            )}
            {leave.canDecide && !waits && (
              <Button onClick={() => onStep("revoked")}>{m.hr_revoke()}</Button>
            )}
            {leave.canDecide && waits && (
              <>
                <Button onClick={() => onStep("declined")}>{m.hr_decline()}</Button>
                <Button variant="primary" onClick={() => onStep("approved")}>
                  {m.hr_approve()}
                </Button>
              </>
            )}
          </>
        )
      }
      onClose={onClose}
    />
  );
}

const noted: Record<Decision, { title: () => string; action: () => string }> = {
  approved: { title: m.hr_approve_title, action: m.hr_approve },
  declined: { title: m.hr_decline_title, action: m.hr_decline },
  revoked: { title: m.hr_revoke_title, action: m.hr_revoke },
};

/** A decision with words: why not, or who in the foundation said yes. */
function NoteSheet({
  unit,
  leave,
  step,
  about,
  onDone,
  onClose,
}: {
  unit: string;
  leave: StaffLeave;
  step: Decision;
  about: string;
  onDone: () => void;
  onClose: () => void;
}) {
  const approves = step === "approved";
  return (
    <FormDialog
      title={noted[step].title()}
      description={about}
      submit={noted[step].action()}
      send={(_, form) => hrApi.decide(unit, leave, step, formText(form, "note"))}
      onSaved={onDone}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={approves ? m.hr_note_foundation() : m.hr_reason()} error={errors.note}>
          <Input
            name="note"
            required
            maxLength={300}
            pattern=".*\S.*"
            placeholder={approves ? m.hr_note_foundation_example() : m.hr_note_example()}
          />
        </Field>
      )}
    </FormDialog>
  );
}
