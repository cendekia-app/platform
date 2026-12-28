import type { LibraryBook, LibraryCopy } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { libraryApi } from "../hooks/library-api";
import { copyStateLabel, copyStates } from "../model/book";

/** Records that a copy is lost, damaged, taken out of service or back on the shelf. */
export function CopySheet({
  unit,
  copy,
  onSaved,
  onClose,
}: {
  unit: string;
  copy: LibraryCopy;
  onSaved: (book: LibraryBook) => void;
  onClose: () => void;
}) {
  const out = copy.dueOn !== undefined;
  // A borrowed copy comes back at the desk. Here it can only turn out to be lost.
  const states = out ? copyStates.filter((state) => state === "lost") : copyStates;
  const [state, pick] = useState(out ? "lost" : copy.state);
  return (
    <FormDialog
      title={m.lib_copy({ code: copy.code })}
      submit={m.ofc_save()}
      send={() => libraryApi.saveCopy(unit, copy, state)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <Field label={m.lib_state()} hint={out ? m.lib_copy_out_hint() : undefined}>
          <ChoiceGroup
            value={state}
            onValueChange={(value) => {
              changed();
              pick(copyStates.find((known) => known === value) ?? state);
            }}
          >
            {states.map((value) => (
              <ChoiceItem key={value} value={value}>
                {copyStateLabel(value)}
              </ChoiceItem>
            ))}
          </ChoiceGroup>
        </Field>
      )}
    </FormDialog>
  );
}
