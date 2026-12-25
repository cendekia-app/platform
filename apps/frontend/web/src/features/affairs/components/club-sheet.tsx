import type { Club, ClubUpdate } from "@cendekia/api-client/affairs";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";
import { dayName, weekdays } from "~/lib/week";

import { affairsApi, keys } from "../hooks/affairs-api";

/** Adds a club, or changes its coach, hours or place. */
export function ClubSheet({
  unit,
  club,
  onSaved,
  onClose,
}: {
  unit: string;
  club?: Club;
  onSaved: (club: Club) => void;
  onClose: () => void;
}) {
  const staff = useQuery({ queryKey: keys.staff(unit), queryFn: () => affairsApi.staff(unit) });
  const [weekday, setDay] = useState(club?.weekday);
  const [archived, archive] = useState(club?.archived ?? false);
  return (
    <FormDialog
      title={club ? m.aff_club_edit() : m.aff_club_add()}
      submit={m.aff_club_save()}
      send={async (key, form) => {
        if (!weekday) throw new FormError(m.aff_club_day_pick());
        const body: Omit<ClubUpdate, "archived"> = {
          name: formText(form, "name"),
          coachId: formText(form, "coachId"),
          weekday,
          startsAt: formText(form, "startsAt"),
          endsAt: formText(form, "endsAt"),
          place: formText(form, "place"),
        };
        if (body.endsAt <= body.startsAt) throw new FormError(m.aff_club_ends_early());
        return club
          ? affairsApi.saveClub(unit, club, { ...body, archived })
          : affairsApi.addClub(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.aff_club_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={60}
              pattern=".*\S.*"
              placeholder={m.aff_club_name_example()}
              defaultValue={club?.name}
            />
          </Field>
          <Field
            label={m.aff_club_coach()}
            error={errors.coachId ?? (staff.error ? errorMessage(staff.error) : undefined)}
          >
            <SearchSelect
              name="coachId"
              required
              disabled={!staff.data}
              defaultValue={club?.coachId}
              onValueChange={changed}
              options={(staff.data ?? []).map(({ id, name }) => ({ value: id, label: name }))}
            />
          </Field>
          <Field label={m.aff_club_day()}>
            <Select
              value={weekday ? String(weekday) : ""}
              placeholder={m.aff_club_day_pick()}
              options={weekdays.map((day) => ({ value: String(day), label: dayName(day) }))}
              onValueChange={(day) => {
                changed();
                setDay(Number(day));
              }}
            />
          </Field>
          <div className="grid grid-cols-2 gap-5">
            <Field label={m.aff_club_starts()} error={errors.startsAt}>
              <Input name="startsAt" type="time" required defaultValue={club?.startsAt} />
            </Field>
            <Field label={m.aff_club_ends()} error={errors.endsAt}>
              <Input name="endsAt" type="time" required defaultValue={club?.endsAt} />
            </Field>
          </div>
          <Field label={m.aff_club_place()}>
            <Input name="place" maxLength={100} defaultValue={club?.place} />
          </Field>
          {club && (
            <Check
              label={m.aff_club_archive()}
              checked={archived}
              onChange={(on) => {
                changed();
                archive(on);
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
