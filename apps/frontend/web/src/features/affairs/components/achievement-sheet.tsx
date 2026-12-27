import { type Achievement, AchievementField, AchievementLevel } from "@cendekia/api-client/affairs";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { affairsApi } from "../hooks/affairs-api";
import { fields, levels } from "../model/achievement";
import { PupilsField } from "./pupil-fields";

const levelOptions = () =>
  Object.values(AchievementLevel).map((value) => ({ value, label: levels[value]() }));
const fieldOptions = () =>
  Object.values(AchievementField).map((value) => ({ value, label: fields[value]() }));

/** Records an achievement of one pupil or a team, or changes it. */
export function AchievementSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: Achievement;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [level, setLevel] = useState(one?.level);
  const [field, setField] = useState(one?.field);
  const [studentIds, choose] = useState(() => one?.pupils.map(({ pupil }) => pupil.id) ?? []);
  return (
    <FormDialog
      title={one ? m.aff_ach_edit() : m.aff_ach_add()}
      submit={m.aff_ach_save()}
      send={async (key, form) => {
        if (!level || !field) throw new FormError(m.aff_ach_choose());
        if (!studentIds.length) throw new FormError(m.aff_choose_some());
        const body = {
          title: formText(form, "title"),
          organiser: formText(form, "organiser"),
          achievedOn: formText(form, "achievedOn"),
          level,
          field,
          studentIds,
        };
        return one
          ? affairsApi.saveAchievement(unit, one, body)
          : affairsApi.addAchievement(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.aff_ach_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={150}
              pattern=".*\S.*"
              placeholder={m.aff_ach_title_example()}
              defaultValue={one?.title}
            />
          </Field>
          <Field label={m.aff_ach_organiser()}>
            <Input name="organiser" maxLength={150} defaultValue={one?.organiser} />
          </Field>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.aff_ach_level()}>
              <Select
                value={level ?? ""}
                placeholder={m.aff_pick()}
                options={levelOptions()}
                onValueChange={(value) => {
                  changed();
                  setLevel(Object.values(AchievementLevel).find((known) => known === value));
                }}
              />
            </Field>
            <Field label={m.aff_ach_field()}>
              <Select
                value={field ?? ""}
                placeholder={m.aff_pick()}
                options={fieldOptions()}
                onValueChange={(value) => {
                  changed();
                  setField(Object.values(AchievementField).find((known) => known === value));
                }}
              />
            </Field>
          </div>
          <Field label={m.aff_date()} error={errors.achievedOn}>
            <DatePicker
              name="achievedOn"
              required
              max={today}
              defaultValue={one?.achievedOn ?? today}
              onChange={changed}
            />
          </Field>
          <PupilsField
            unit={unit}
            value={studentIds}
            onChange={(ids) => {
              changed();
              choose(ids);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
