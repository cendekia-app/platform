import type { Graduation, GraduationForm } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { CheckList } from "~/components/forms/check-list";
import { FormDialog } from "~/components/forms/form-sheet";
import { useSchoolYear } from "~/hooks/use-school-year";

import { keys, officeApi } from "../hooks/office-api";
import { usualDay, yearOn } from "../model/graduation";
import { toForm } from "../model/marks";

/** The day of the decision and the classes it is about: how a graduation starts, and how its draft is corrected. */
export function SetupSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: Graduation;
  onSaved: (g: Graduation) => void;
  onClose: () => void;
}) {
  const years = useSchoolYear(unit, null);
  const [typed, setDay] = useState(one?.decidedOn);
  const [picked, pick] = useState<readonly string[] | undefined>(one?.classIds);
  const day = typed ?? (years.year ? usualDay(years.year) : "");
  const year = yearOn(years.items, day);
  const classes = useQuery({
    queryKey: keys.classes(unit, year?.id ?? ""),
    queryFn: () => officeApi.classes(unit, year?.id ?? ""),
    enabled: !!year,
  });
  const offered = classes.data ?? [];
  // Until somebody chooses, the last grade is the one that graduates.
  const wanted = picked ?? offered.filter(({ last }) => last).map(({ id }) => id);
  const chosen = offered.filter(({ id }) => wanted.includes(id)).map(({ id }) => id);
  const failure = years.query.error ?? classes.error;
  return (
    <FormDialog
      title={one ? m.ofc_setup_edit() : m.ofc_graduation_add()}
      submit={one ? m.ofc_save() : m.ofc_graduation_start()}
      send={async (key) => {
        if (!year) throw new FormError(m.ofc_no_year());
        if (!chosen.length) throw new FormError(m.ofc_pick_class());
        const base: GraduationForm = one
          ? toForm(one, {})
          : { decidedOn: day, classIds: [], subjects: [], pupils: [] };
        const body = { ...base, decidedOn: day, classIds: chosen };
        return one
          ? officeApi.saveGraduation(unit, one, body)
          : officeApi.addGraduation(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.ofc_decided_on()} error={errors.decidedOn} hint={m.ofc_decided_hint()}>
            <DatePicker
              name="decidedOn"
              required
              value={day}
              onChange={(next) => {
                changed();
                setDay(next);
              }}
            />
          </Field>
          {failure ? (
            <p role="alert" className="text-sm text-destructive-ink">
              {errorMessage(failure)}
            </p>
          ) : years.query.data && day && !year ? (
            <p className="text-sm text-warning-ink">{m.ofc_no_year()}</p>
          ) : (
            year && (
              <CheckList
                label={m.ofc_classes_of({ year: year.name })}
                options={offered.map(({ id, name }) => ({ value: id, label: name }))}
                value={chosen}
                onChange={(ids) => {
                  changed();
                  pick(ids);
                }}
              />
            )
          )}
        </>
      )}
    </FormDialog>
  );
}
