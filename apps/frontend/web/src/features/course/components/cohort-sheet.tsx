import type { CourseCohort } from "@cendekia/api-client/course";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { programmeKinds } from "~/lib/course";
import { formText } from "~/lib/form-text";

import { courseApi, keys } from "../hooks/course-api";
import { wholeNumber } from "../model/forms";

/** Opens a group for a programme, or changes one; its programme stays (0065 FR-003). */
export function CohortSheet({
  unit,
  cohort,
  onSaved,
  onClose,
}: {
  unit: string;
  cohort?: CourseCohort;
  onSaved: (id: string) => void;
  onClose: () => void;
}) {
  const [starts, setStarts] = useState(cohort?.starts ?? "");
  const [ends, setEnds] = useState(cohort?.ends ?? "");
  const save = async (_: string, form: FormData) => {
    const places = formText(form, "places");
    const days = {
      name: formText(form, "name"),
      starts,
      ...(ends && { ends }),
      ...(places && { places: wholeNumber(form, "places") }),
    };
    if (!cohort)
      return (
        await courseApi.openCohort(unit, { ...days, programmeId: formText(form, "programmeId") })
      ).id;
    await courseApi.changeCohort(unit, cohort, days);
    return cohort.id;
  };
  const title = cohort ? m.crs_cohort_change() : m.crs_cohort_new();
  return (
    <FormDialog title={title} submit={title} send={save} onSaved={onSaved} onClose={onClose}>
      {(errors, changed) => (
        <>
          {!cohort && <ProgrammeField unit={unit} error={errors.programmeId} onChange={changed} />}
          <Field label={m.crs_cohort_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={120}
              pattern=".*\S.*"
              placeholder={m.crs_cohort_name_example()}
              defaultValue={cohort?.name}
            />
          </Field>
          <Field label={m.crs_starts()} error={errors.starts}>
            <DatePicker
              name="starts"
              required
              defaultValue={cohort?.starts}
              onChange={(day) => {
                setStarts(day);
                changed();
              }}
            />
          </Field>
          <Field label={m.crs_ends()} hint={m.crs_ends_hint()} error={errors.ends}>
            <DatePicker
              name="ends"
              clearable
              defaultValue={cohort?.ends}
              min={starts || undefined}
              onChange={(day) => {
                setEnds(day);
                changed();
              }}
            />
          </Field>
          <Field label={m.crs_places()} hint={m.crs_places_hint()} error={errors.places}>
            <Input
              name="places"
              type="number"
              inputMode="numeric"
              min={1}
              max={500}
              title={m.crs_places_invalid()}
              className="w-28"
              defaultValue={cohort?.places}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function ProgrammeField({
  unit,
  error,
  onChange,
}: {
  unit: string;
  error?: string;
  onChange: () => void;
}) {
  const programmes = useQuery({
    queryKey: keys.programmes(unit),
    queryFn: () => courseApi.programmes(unit),
  });
  const open = programmes.data?.items.filter(({ archived }) => !archived);
  return (
    <ListState
      query={programmes}
      explain={errorMessage}
      empty={
        open?.length === 0 ? (
          <p className="text-sm text-muted-foreground">{m.crs_programme_first()}</p>
        ) : undefined
      }
    >
      {() => (
        <Field label={m.crs_programme()} error={error}>
          <SearchSelect
            name="programmeId"
            required
            placeholder={m.crs_programme_pick()}
            onValueChange={onChange}
            options={(open ?? []).map(({ id, name, kind }) => ({
              value: id,
              label: name,
              hint: programmeKinds[kind](),
            }))}
          />
        </Field>
      )}
    </ListState>
  );
}
