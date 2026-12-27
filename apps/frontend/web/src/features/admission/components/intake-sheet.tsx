import type { Intake, IntakeDocumentsItem, IntakeOrder } from "@cendekia/api-client/admission";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { CheckList } from "~/components/forms/check-list";
import { FormSheet } from "~/components/forms/form-sheet";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { admissionApi } from "../hooks/admission-api";
import { text } from "../model/form";
import { documentKeys, documents, orders } from "../model/intake";

/** The operator prepares a wave: for whom, when, how many seats and in what order. */
export function IntakeSheet({
  unit,
  wave,
  onSaved,
  onClose,
}: {
  unit: string;
  /** The draft to change; without one a new wave is made. */
  wave?: Intake;
  onSaved: (wave: Intake) => void;
  onClose: () => void;
}) {
  const [seen, setSeen] = useState<IntakeDocumentsItem[]>(
    wave?.documents ?? ["birth_certificate", "family_card"],
  );
  const [gradeId, setGrade] = useState(wave?.gradeLevelId ?? "");
  const [order, setOrder] = useState<IntakeOrder>(wave?.order ?? "registered");
  const [now] = useState(() => new Date());
  const today = formatIsoDate(now, {
    timeZone: asTimeZone(useQuery(unitZoneQuery(unit)).data),
  });
  const choices = useQuery({
    queryKey: ["admission", unit, "choices"],
    queryFn: () => admissionApi.choices(unit),
  });
  // The first grade level is never ranked by a score (FR-001).
  const first = choices.data?.grades[0]?.id === gradeId;
  const ranking = first && order === "score" ? "registered" : order;
  return (
    <FormSheet
      wide
      title={wave ? m.adm_wave_edit() : m.adm_prepare()}
      description={m.adm_prepare_about()}
      submit={wave ? m.adm_save() : m.adm_prepare_submit()}
      send={(key, form) => {
        const plan = {
          name: text(form, "name"),
          schoolYearId: text(form, "schoolYearId"),
          gradeLevelId: text(form, "gradeLevelId"),
          opensOn: text(form, "opensOn"),
          endsOn: text(form, "endsOn"),
          seats: Number(text(form, "seats")),
          order: ranking,
          documents: seen,
        };
        return wave ? admissionApi.change(unit, wave, plan) : admissionApi.prepare(unit, key, plan);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <ListState
          query={choices}
          explain={errorMessage}
          empty={
            choices.data && (!choices.data.years.length || !choices.data.grades.length) ? (
              <p className="text-sm text-muted-foreground">{m.adm_no_structure()}</p>
            ) : undefined
          }
        >
          {({ years, grades }) => (
            <>
              <PlanFields
                wave={wave}
                choices={{ years, grades }}
                gradeId={gradeId}
                onGrade={setGrade}
                errors={errors}
                changed={changed}
                today={today}
              />
              <OrderField
                first={first}
                order={ranking}
                onChange={(next) => {
                  changed();
                  setOrder(next);
                }}
              />
              <CheckList
                label={m.adm_documents()}
                options={documentKeys.map((key) => ({ value: key, label: documents[key]() }))}
                value={seen}
                onChange={(next) => {
                  changed();
                  setSeen(documentKeys.filter((key) => next.includes(key)));
                }}
              />
            </>
          )}
        </ListState>
      )}
    </FormSheet>
  );
}

function PlanFields({
  wave,
  choices: { years, grades },
  gradeId,
  onGrade,
  errors,
  changed,
  today,
}: {
  wave: Intake | undefined;
  choices: Awaited<ReturnType<typeof admissionApi.choices>>;
  gradeId: string;
  onGrade: (id: string) => void;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
  today: string;
}) {
  const [opensOn, setOpensOn] = useState(wave?.opensOn ?? "");
  return (
    <>
      <Field label={m.adm_wave_name()} error={errors.name}>
        <Input
          name="name"
          required
          maxLength={80}
          placeholder={m.adm_wave_name_example()}
          defaultValue={wave?.name}
        />
      </Field>
      <div className="grid gap-5 sm:grid-cols-2">
        <Field label={m.adm_year()} error={errors.schoolYearId}>
          <Select
            name="schoolYearId"
            required
            defaultValue={wave?.schoolYearId ?? years[0]?.id}
            onValueChange={changed}
            options={years.map(({ id, name }) => ({ value: id, label: name }))}
          />
        </Field>
        <Field label={m.adm_grade()} error={errors.gradeLevelId}>
          <Select
            name="gradeLevelId"
            required
            placeholder={m.adm_grade_pick()}
            value={gradeId}
            onValueChange={(id) => {
              changed();
              onGrade(id);
            }}
            options={grades.map(({ id, name }) => ({ value: id, label: name }))}
          />
        </Field>
        <Field label={m.adm_opens_on()} error={errors.opensOn}>
          <DatePicker
            name="opensOn"
            required
            value={opensOn}
            onChange={(date) => {
              changed();
              setOpensOn(date);
            }}
          />
        </Field>
        <Field label={m.adm_ends_on()} error={errors.endsOn}>
          <DatePicker
            name="endsOn"
            required
            min={opensOn > today ? opensOn : today}
            defaultValue={wave?.endsOn}
            onChange={changed}
          />
        </Field>
        <Field label={m.adm_seats()} error={errors.seats}>
          <Input
            name="seats"
            required
            inputMode="numeric"
            maxLength={4}
            pattern="[1-9][0-9]{0,2}|1[0-9]{3}|2000"
            title={m.adm_seats_invalid()}
            defaultValue={wave?.seats}
          />
        </Field>
      </div>
    </>
  );
}

function OrderField({
  first,
  order,
  onChange,
}: {
  first: boolean;
  order: IntakeOrder;
  onChange: (order: IntakeOrder) => void;
}) {
  return (
    <Field label={m.adm_order()}>
      <ChoiceGroup value={order} onValueChange={(value) => onChange(value as IntakeOrder)}>
        {(Object.keys(orders) as IntakeOrder[]).map((key) => (
          <ChoiceItem key={key} value={key} disabled={first && key === "score"}>
            <span className="block font-medium">{orders[key].label()}</span>
            <span className="block text-muted-foreground">
              {first && key === "score" ? m.adm_order_score_first() : orders[key].hint()}
            </span>
          </ChoiceItem>
        ))}
      </ChoiceGroup>
    </Field>
  );
}
