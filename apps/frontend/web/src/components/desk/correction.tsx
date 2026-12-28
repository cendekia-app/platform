import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

type State = "asked" | "approved" | "refused";

const standings = {
  asked: { name: m.cnt_correction_asked, tone: "warning" },
  approved: { name: m.cnt_correction_done, tone: "neutral" },
  refused: { name: m.cnt_correction_refused, tone: "neutral" },
} as const;

/** What became of the last request to correct a record of money. */
export const CorrectionBadge = ({ state }: { state: State }) => (
  <Badge tone={standings[state].tone}>{standings[state].name()}</Badge>
);

/** Asks for the correction of a record, where that is still possible. */
export const CorrectButton = ({ onPress }: { onPress: () => void }) => (
  <Button size="sm" className="pointer-coarse:min-h-11" onClick={onPress}>
    {m.cnt_correct()}
  </Button>
);

/** Asks somebody else to reverse a wrong record of money (0070 FR-008, 0071 FR-009). */
export function CorrectDialog({
  about,
  send,
  onSaved,
  onClose,
}: {
  /** Which record. */
  about: string;
  send: (reason: string) => Promise<unknown>;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  return (
    <FormDialog
      title={m.cnt_correct()}
      description={about}
      submit={m.cnt_correct_send()}
      send={(_, form) => send(formText(form, "reason"))}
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
