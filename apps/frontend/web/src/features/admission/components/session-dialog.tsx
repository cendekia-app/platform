import type { Intake, SelectionSession, SessionPlan } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { Check } from "~/components/forms/check";
import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";

import { stepKeys, stepsApi } from "../hooks/steps-api";
import { text } from "../model/form";
import { stepName, type StepKind } from "../model/steps";

const nobody = "none";

/** Plans one session of a step, or moves it. The children in it stay. */
export function SessionDialog({
  unit,
  wave,
  session,
  step: first,
  online,
  onSaved,
  onClose,
}: {
  unit: string;
  wave: Pick<Intake, "id" | "opensOn" | "steps">;
  /** The session to change; without one a new session is planned. */
  session?: SelectionSession;
  /** The step that most needs a session. */
  step?: StepKind | undefined;
  /** Families follow their application online, so they may choose. */
  online: boolean;
  onSaved: (session: SelectionSession) => void;
  onClose: () => void;
}) {
  const steps = wave.steps ?? [];
  const [step, setStep] = useState<StepKind | undefined>(session?.step ?? first ?? steps[0]?.kind);
  const [examiner, setExaminer] = useState(session?.examinerId ?? nobody);
  const [picks, setPicks] = useState(!!session?.familyPicks);
  const staff = useQuery({
    queryKey: stepKeys.staff(unit),
    queryFn: () => stepsApi.staff(unit),
  });
  const known = staff.data?.map(({ id, fullName }) => ({ value: id, label: fullName })) ?? [];
  // Somebody who left the school since still stands on the session they were named for.
  const before = session?.examinerId && !known.some(({ value }) => value === session.examinerId);
  return (
    <FormDialog
      title={session ? m.adm_session_edit() : m.adm_session_add()}
      submit={m.adm_session_save()}
      send={async (key, form) => {
        const plan: SessionPlan = {
          day: text(form, "day"),
          startsAt: text(form, "startsAt"),
          endsAt: text(form, "endsAt"),
          place: text(form, "place"),
          room: Number(text(form, "room")),
          familyPicks: picks,
          ...(examiner === nobody ? {} : { examinerId: examiner }),
        };
        if (plan.endsAt <= plan.startsAt) throw new FormError(m.adm_session_ends_early());
        if (session) return stepsApi.change(unit, session, plan);
        if (!step) throw new FormError(m.adm_session_step());
        return stepsApi.create(unit, key, wave.id, { ...plan, step });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!session && (
            <Field label={m.adm_session_step()}>
              <Select
                value={step ?? ""}
                onValueChange={(value) => {
                  changed();
                  setStep(value as StepKind);
                }}
                options={steps.map(({ kind }) => ({ value: kind, label: stepName(kind) }))}
              />
            </Field>
          )}
          <TimeAndPlace {...{ session, errors, changed }} opensOn={wave.opensOn} />
          <Field label={m.adm_session_examiner()} hint={m.adm_session_examiner_hint()}>
            <Select
              value={examiner}
              onValueChange={(value) => {
                changed();
                setExaminer(value);
              }}
              options={[
                { value: nobody, label: m.adm_session_examiner_none() },
                ...(before
                  ? [{ value: session.examinerId!, label: session.examinerName ?? "-" }]
                  : []),
                ...known,
              ]}
            />
          </Field>
          {(online || picks) && (
            <Check
              label={m.adm_session_family()}
              checked={picks}
              onChange={(next) => {
                changed();
                setPicks(next);
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

function TimeAndPlace({
  session,
  opensOn,
  errors,
  changed,
}: {
  session: SelectionSession | undefined;
  opensOn: string;
  errors: FormErrors;
  changed: () => void;
}) {
  return (
    <>
      <Field label={m.adm_session_day()} error={errors.day}>
        <DatePicker
          name="day"
          required
          min={opensOn}
          defaultValue={session?.day}
          onChange={changed}
        />
      </Field>
      <div className="grid grid-cols-2 gap-4">
        <Field label={m.adm_session_starts()} error={errors.startsAt}>
          <Input name="startsAt" type="time" required defaultValue={session?.startsAt} />
        </Field>
        <Field label={m.adm_session_ends()} error={errors.endsAt}>
          <Input name="endsAt" type="time" required defaultValue={session?.endsAt} />
        </Field>
      </div>
      <div className="grid gap-5 sm:grid-cols-2 sm:gap-4">
        <Field label={m.adm_session_place()} error={errors.place}>
          <Input
            name="place"
            required
            maxLength={120}
            placeholder={m.adm_session_place_example()}
            defaultValue={session?.place}
          />
        </Field>
        <Field label={m.adm_session_room()} error={errors.room}>
          <Input
            name="room"
            required
            inputMode="numeric"
            maxLength={4}
            pattern="[1-9][0-9]{0,2}|1000"
            title={m.adm_session_room_invalid()}
            defaultValue={session?.room}
          />
        </Field>
      </div>
    </>
  );
}
