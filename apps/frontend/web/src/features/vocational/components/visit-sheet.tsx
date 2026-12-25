import type {
  PlacementVisit,
  PlacementVisitWay,
  VocationalPlacementPage,
} from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormDialog } from "~/components/forms/form-sheet";
import { shortDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { visitWays } from "~/lib/vocational";

import { vocationalApi } from "../hooks/vocational-api";

const ways = Object.entries(visitWays).map(([value, label]) => ({ value, label: label() }));

/** Records how the school followed a pupil on a day, or corrects that day (0066 FR-008). */
export function VisitSheet({
  unit,
  placement,
  visit,
  onSaved,
  onClose,
}: {
  unit: string;
  placement: VocationalPlacementPage;
  visit?: PlacementVisit;
  onSaved: () => void;
  onClose: () => void;
}) {
  const { id, starts, ends, today, name } = placement;
  const last = ends < today ? ends : today;
  return (
    <FormDialog
      title={m.voc_visit_record()}
      description={visit ? `${name}, ${shortDay(visit.day)}` : name}
      submit={m.voc_visit_save()}
      send={(_, form) =>
        vocationalApi.visit(unit, id, visit?.day ?? formText(form, "day"), {
          way: formText(form, "way") as PlacementVisitWay,
          note: formText(form, "note"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!visit && (
            <Field label={m.voc_visit_day()} hint={m.voc_visit_day_hint()} error={errors.day}>
              <DatePicker
                name="day"
                required
                today={today}
                defaultValue={last}
                min={starts}
                max={last}
                onChange={changed}
              />
            </Field>
          )}
          <Field label={m.voc_visit_way()} error={errors.way}>
            <Select
              name="way"
              required
              defaultValue={visit?.way ?? "visit"}
              options={ways}
              onValueChange={changed}
            />
          </Field>
          <Field label={m.voc_visit_note()} hint={m.voc_visit_note_hint()} error={errors.note}>
            <Textarea name="note" required maxLength={1000} defaultValue={visit?.note} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
