import type {
  DecideYearRolloverRequest,
  DecideYearRolloverRequestReason,
  RolloverClass,
  RolloverStudent,
  YearRollover,
} from "@cendekia/api-client/roster";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { rolloverApi } from "../hooks/rollover-api";
import { likelyTarget, outcomesOf, targetsFor, type Outcome } from "../model/plan";
import { ReferenceField } from "./reference-field";

const outcomeWords: Record<Outcome, () => string> = {
  promote: m.roll_promoted,
  repeat: m.roll_repeated,
  graduate: m.roll_graduated,
};

const reasons: { value: DecideYearRolloverRequestReason; label: () => string }[] = [
  { value: "school_decision", label: m.roll_reason_school_decision },
  { value: "continued_learning", label: m.roll_reason_continued_learning },
  { value: "attendance", label: m.roll_reason_attendance },
];

/** One decision for the pupils it names. It asks only what that decision needs. */
export function DecisionForm({
  unit,
  plan,
  row,
  students,
  whole,
  onSaved,
  onClose,
}: {
  unit: string;
  plan: YearRollover;
  row: RolloverClass;
  students: RolloverStudent[];
  /** The decision covers the class, pupils who join before it is saved included. */
  whole: boolean;
  onSaved: (plan: YearRollover) => void;
  onClose: () => void;
}) {
  const only = students.length === 1 ? students[0] : undefined;
  const [today] = useState(() => formatIsoDate(new Date()));
  const [chosen, choose] = useState<Outcome | undefined>(only?.outcome);
  const [goal, aim] = useState<string | undefined>(only?.targetClassGroupId);
  const [reason, give] = useState<DecideYearRolloverRequestReason | undefined>(only?.reason);
  const next = useQuery({
    queryKey: ["rollover", unit, "targets", plan.targetYearId],
    queryFn: () => rolloverApi.targets(unit, plan.targetYearId),
    gcTime: 0,
  });
  const { groups = [], grades = [] } = next.data ?? {};
  const outcomes = outcomesOf(row, grades);
  const outcome = settledOn(chosen, outcomes);
  const targets = targetsFor(outcome, row, groups, grades);
  const target = targets.find(({ id }) => id === goal)?.id ?? likelyTarget(row, targets);

  async function send(_: string, form: FormData) {
    if (next.error) throw new FormError(errorMessage(next.error));
    if (outcome !== "graduate" && !target) throw new FormError(m.roll_decide_target_needed());
    if (outcome === "repeat" && !reason) throw new FormError(m.roll_decide_reason_needed());
    const body: DecideYearRolloverRequest = {
      ...(whole
        ? { sourceClassGroupId: row.classGroupId }
        : { studentIds: students.map(({ studentId }) => studentId) }),
      outcome,
      ...(outcome === "graduate"
        ? { graduatesOn: text(form, "graduatesOn"), decisionReference: text(form, "reference") }
        : { targetClassGroupId: target }),
      ...(outcome === "repeat" ? { reason, decisionReference: text(form, "reference") } : {}),
    };
    return rolloverApi.decide(unit, plan, body);
  }

  return (
    <FormDialog
      title={only?.studentName ?? titleOf(row, students.length)}
      description={plan.status === "submitted" ? m.roll_decide_resubmit() : undefined}
      submit={m.roll_decide_save()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {outcomes.length > 1 && (
            <OutcomeField
              outcomes={outcomes}
              value={outcome}
              onChange={(value) => {
                changed();
                choose(value);
              }}
            />
          )}
          {outcome !== "graduate" && (
            <Field
              label={m.roll_decide_target()}
              hint={next.data && !targets.length ? m.roll_decide_no_target() : undefined}
            >
              <Select
                placeholder={m.search_select_prompt()}
                disabled={!targets.length}
                value={target ?? ""}
                onValueChange={(value) => {
                  changed();
                  aim(value);
                }}
                options={targets.map(({ id, name }) => ({ value: id, label: name }))}
              />
            </Field>
          )}
          {outcome === "repeat" && (
            <ReasonField
              value={reason}
              onChange={(value) => {
                changed();
                give(value);
              }}
            />
          )}
          {outcome === "graduate" && (
            <Field label={m.roll_decide_graduated()} error={errors.graduatesOn}>
              <DatePicker
                name="graduatesOn"
                required
                max={today}
                defaultValue={only?.graduatesOn ?? ""}
                onChange={changed}
              />
            </Field>
          )}
          {outcome !== "promote" && (
            <ReferenceField
              name="reference"
              label={outcome === "graduate" ? m.roll_open_reference() : m.roll_decide_reference()}
              defaultValue={only?.decisionReference}
              error={errors.reference}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

function OutcomeField({
  outcomes,
  value,
  onChange,
}: {
  outcomes: Outcome[];
  value: Outcome;
  onChange: (outcome: Outcome) => void;
}) {
  return (
    <Field label={m.roll_decision()}>
      <ChoiceGroup value={value} onValueChange={(next) => onChange(next as Outcome)}>
        {outcomes.map((each) => (
          <ChoiceItem key={each} value={each}>
            {outcomeWords[each]()}
          </ChoiceItem>
        ))}
      </ChoiceGroup>
    </Field>
  );
}

function ReasonField({
  value,
  onChange,
}: {
  value: DecideYearRolloverRequestReason | undefined;
  onChange: (reason: DecideYearRolloverRequestReason) => void;
}) {
  return (
    <Field label={m.roll_decide_reason()}>
      <Select
        placeholder={m.search_select_prompt()}
        value={value ?? ""}
        onValueChange={(next) => onChange(next as DecideYearRolloverRequestReason)}
        options={reasons.map((each) => ({ value: each.value, label: each.label() }))}
      />
    </Field>
  );
}

/** The chosen outcome while the class still allows it, otherwise its usual one. */
const settledOn = (chosen: Outcome | undefined, outcomes: Outcome[]): Outcome =>
  chosen && outcomes.includes(chosen) ? chosen : (outcomes[0] ?? "promote");

const titleOf = (row: RolloverClass, n: number) =>
  row.classGroupId ? m.roll_decide_title({ n, name: row.name }) : m.roll_decide_title_loose({ n });

const text = (form: FormData, name: string) => {
  const value = form.get(name);
  return typeof value === "string" ? value.trim() : "";
};
