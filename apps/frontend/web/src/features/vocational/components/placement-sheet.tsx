import type { VocationalPlacementPage } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { vocationalApi } from "../hooks/vocational-api";
import { TermsFields, termsOf } from "./terms-fields";

/** Changes who follows and guides a pupil, the way of working or the last day (0066 FR-005). */
export function PlacementSheet({
  unit,
  placement,
  onSaved,
  onClose,
}: {
  unit: string;
  placement: VocationalPlacementPage;
  onSaved: () => void;
  onClose: () => void;
}) {
  const { starts, ends, today, name } = placement;
  return (
    <FormDialog
      title={m.voc_placement_change()}
      description={name}
      submit={m.voc_placement_change()}
      send={(_, form) =>
        vocationalApi.changePlacement(unit, placement, {
          ...termsOf(form),
          ends: formText(form, "ends"),
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.voc_ends()} error={errors.ends}>
            <DatePicker
              name="ends"
              required
              today={today}
              min={starts}
              defaultValue={ends}
              onChange={changed}
            />
          </Field>
          <TermsFields unit={unit} now={placement} errors={errors} onChange={changed} />
        </>
      )}
    </FormDialog>
  );
}
