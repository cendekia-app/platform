import type { Assignment, AssignmentSent } from "@cendekia/api-client/learning";
import { m } from "@cendekia/i18n/messages";
import { useState } from "react";

import { BookFields, type BookKind } from "~/components/forms/book-fields";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { learningApi } from "../hooks/learning-api";

/** Puts the scores of a class in the grade book as one assessment; sending again updates the same one. */
export function SendSheet({
  unit,
  assignment,
  onSent,
  onClose,
}: {
  unit: string;
  assignment: Assignment;
  onSent: (sent: AssignmentSent) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<BookKind>("topic");
  return (
    <FormDialog
      title={m.exm_send()}
      description={m.lrn_send_about({ title: assignment.title })}
      submit={m.exm_send()}
      send={(_, form) =>
        learningApi.send(unit, assignment, { kind, weight: Number(formText(form, "weight")) })
      }
      onSaved={onSent}
      onClose={onClose}
    >
      {(errors, changed) => (
        <BookFields
          kind={kind}
          error={errors.weight}
          onKind={(value) => {
            changed();
            setKind(value);
          }}
        />
      )}
    </FormDialog>
  );
}
