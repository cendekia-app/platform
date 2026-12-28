import type { BoardingNamed, HealthVisitForm } from "@cendekia/api-client/boarding";
import { formatIsoDate, formatTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { outcomes } from "~/lib/health-visit";
import { addDays } from "~/lib/week";

import { boardingApi, keys } from "../hooks/boarding-api";
import { AllergyNotice } from "./allergy-notice";

type Outcome = HealthVisitForm["outcome"];

/** The server's own limits (0063 BR-007). */
const daysBack = 7;
const longestRest = 30;

/** Records a visit. What the post knows about the pupil stands above the form (0063 UX-003). */
export function VisitSheet({
  unit,
  residents,
  student: given = "",
  onSaved,
  onClose,
}: {
  unit: string;
  residents: readonly BoardingNamed[];
  student?: string;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [now] = useState(() => new Date());
  const [student, pick] = useState(given);
  const [outcome, setOutcome] = useState<Outcome>("well");
  const known = useQuery({
    queryKey: keys.health(unit, student),
    queryFn: () => boardingApi.health(unit, student),
    enabled: student !== "",
    gcTime: 0,
  });
  return (
    <FormDialog
      title={m.hps_new()}
      submit={m.hps_new()}
      send={(key, form) => boardingApi.visit(unit, key, visitOf(form, student, outcome))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.lvo_pupil()} error={errors.studentId}>
            <SearchSelect
              name="studentId"
              required
              placeholder={m.hps_pupil_pick()}
              defaultValue={given || undefined}
              onValueChange={(id) => {
                pick(id);
                changed();
              }}
              options={residents.map(({ id, name }) => ({ value: id, label: name }))}
            />
          </Field>
          {student && (
            <ListState query={known} explain={errorMessage}>
              {({ note }) => (
                <>
                  <AllergyNotice note={note} />
                  <When now={now} errors={errors} changed={changed} />
                  <Field label={m.hpo_complaint()} error={errors.complaint}>
                    <Textarea name="complaint" required rows={2} maxLength={500} />
                  </Field>
                  <Field label={m.hpo_care()} error={errors.care}>
                    <Textarea name="care" required rows={2} maxLength={500} />
                  </Field>
                  <Field
                    label={m.hpo_medicine()}
                    optional
                    hint={m.hps_medicine_hint()}
                    error={errors.medicine}
                  >
                    <Input name="medicine" maxLength={300} />
                  </Field>
                  <Field label={m.hpo_result()}>
                    <ChoiceGroup
                      value={outcome}
                      onValueChange={(next) => {
                        setOutcome(next as Outcome);
                        changed();
                      }}
                    >
                      {Object.entries(outcomes).map(([value, { name }]) => (
                        <ChoiceItem key={value} value={value}>
                          {name()}
                        </ChoiceItem>
                      ))}
                    </ChoiceGroup>
                  </Field>
                  {outcome === "referred" && (
                    <Field label={m.hps_facility()} error={errors.facility}>
                      <Input
                        name="facility"
                        required
                        maxLength={150}
                        placeholder={m.hps_facility_example()}
                      />
                    </Field>
                  )}
                  {outcome === "rest" && (
                    <Field label={m.hps_rest_until()} error={errors.restUntil}>
                      <DatePicker
                        name="restUntil"
                        required
                        defaultValue={formatIsoDate(now)}
                        min={formatIsoDate(now)}
                        max={addDays(formatIsoDate(now), longestRest - daysBack)}
                        onChange={changed}
                      />
                    </Field>
                  )}
                </>
              )}
            </ListState>
          )}
        </>
      )}
    </FormDialog>
  );
}

function When({
  now,
  errors,
  changed,
}: {
  now: Date;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  const today = formatIsoDate(now);
  return (
    <div className="grid gap-5 sm:grid-cols-[1fr_8rem] sm:gap-3">
      <Field label={m.hps_day()} error={errors.day}>
        <DatePicker
          name="day"
          required
          defaultValue={today}
          min={addDays(today, -daysBack)}
          max={today}
          onChange={changed}
        />
      </Field>
      <Field label={m.hps_hour()} error={errors.time}>
        <Input
          name="time"
          type="time"
          required
          defaultValue={formatTime(now).slice(0, 5).replace(".", ":")}
        />
      </Field>
    </div>
  );
}

function visitOf(form: FormData, studentId: string, outcome: Outcome): HealthVisitForm {
  const restUntil = formText(form, "restUntil");
  return {
    studentId,
    visitedAt: `${formText(form, "day")}T${formText(form, "time")}:00+07:00`,
    complaint: formText(form, "complaint"),
    care: formText(form, "care"),
    medicine: formText(form, "medicine"),
    outcome,
    ...(restUntil ? { restUntil } : {}),
    facility: formText(form, "facility"),
  };
}
