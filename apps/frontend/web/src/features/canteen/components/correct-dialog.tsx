import type { PocketMovement } from "@cendekia/api-client/canteen";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormDialog } from "~/components/forms/form-sheet";
import { momentText } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { pocketKinds } from "~/lib/pocket-money";

import { canteenApi } from "../hooks/canteen-api";

/** Asks somebody else to reverse a wrong record (0070 FR-008). */
export function CorrectDialog({
  unit,
  movement: { id, kind, amount, recordedAt },
  onSaved,
  onClose,
}: {
  unit: string;
  movement: PocketMovement;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.cnt_correct()}
      description={m.cnt_correct_about({
        what: pocketKinds[kind](),
        amount: formatRupiah(amount),
        when: momentText(recordedAt),
      })}
      submit={m.cnt_correct_send()}
      send={(_, form) => canteenApi.askCorrection(unit, id, formText(form, "reason"))}
      onSaved={() => onSaved(m.cnt_correct_sent())}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.cnt_correct_why()} error={errors.reason} hint={m.cnt_correct_hint()}>
          <Textarea
            name="reason"
            required
            rows={3}
            minLength={10}
            maxLength={300}
            title={m.cnt_correct_short()}
            placeholder={m.cnt_correct_example()}
          />
        </Field>
      )}
    </FormDialog>
  );
}
