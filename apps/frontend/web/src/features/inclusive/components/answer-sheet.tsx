import type { PlanGuardian, StudentPlan } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FormError, problemCode } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { GuardianWordFields, type WordVia } from "~/components/forms/guardian-word-fields";
import { formText } from "~/lib/form-text";

import { inclusiveApi, keys } from "../hooks/inclusive-api";

/** Writes down what a verified guardian answered in a talk (0064 FR-006). */
export function AnswerSheet({
  unit,
  plan,
  guardians,
  onSaved,
  onClose,
}: {
  unit: string;
  plan: StudentPlan;
  guardians: readonly PlanGuardian[];
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [agreed, setAgreed] = useState(true);
  const [via, setVia] = useState<WordVia>("in_person");
  return (
    <FormDialog
      title={m.inc_answer()}
      description={m.inc_answer_hint()}
      submit={m.inc_answer_save()}
      send={(_, form) =>
        inclusiveApi
          .answer(unit, plan.id, {
            version: plan.version,
            guardianId: formText(form, "guardianId"),
            agreed,
            via,
            note: formText(form, "note"),
          })
          .catch((error: unknown) => {
            if (problemCode(error) !== "plan-moved-on") throw error;
            void client.invalidateQueries({ queryKey: keys.all(unit) });
            throw new FormError(m.inc_stale());
          })
      }
      onSaved={() => onSaved(agreed ? m.lpl_agreed() : m.inc_answer_returned())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <GuardianWordFields
            label={m.inc_answer_who()}
            guardians={guardians}
            via={via}
            onVia={setVia}
            error={errors.guardianId}
            changed={changed}
          />
          <Field label={m.inc_answer_what()}>
            <ChoiceGroup
              className="grid grid-cols-2"
              value={agreed ? "yes" : "no"}
              onValueChange={(next) => {
                setAgreed(next === "yes");
                changed();
              }}
            >
              <ChoiceItem value="yes">{m.lpl_agree()}</ChoiceItem>
              <ChoiceItem value="no">{m.lpl_talk()}</ChoiceItem>
            </ChoiceGroup>
          </Field>
          {!agreed && (
            <Field label={m.lpl_talk_note()} error={errors.note}>
              <Textarea name="note" required maxLength={500} />
            </Field>
          )}
        </>
      )}
    </FormDialog>
  );
}
