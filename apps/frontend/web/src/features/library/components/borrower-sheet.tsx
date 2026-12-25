import type { LibraryBorrowerRef } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { usePeople } from "../hooks/use-people";

type Kind = LibraryBorrowerRef["kind"];

/** Finds a borrower without a card: a pupil by class, or somebody who works at the school. */
export function BorrowerSheet({
  unit,
  onPick,
  onClose,
}: {
  unit: string;
  onPick: (borrower: LibraryBorrowerRef) => void;
  onClose: () => void;
}) {
  const [kind, setKind] = useState<Kind>("student");
  const [classId, setClass] = useState("");
  const [id, pick] = useState("");
  const { classes, staff, pupils, failure } = usePeople(unit, classId);
  const pupil = kind === "student";
  const people = pupil ? pupils : staff;
  return (
    <FormDialog
      title={m.lib_find_borrower()}
      submit={m.lib_choose()}
      send={async () => {
        if (!id) throw new FormError(m.lib_choose_first());
        return { kind, id };
      }}
      onSaved={onPick}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <Segmented<Kind>
            fill
            label={m.lib_borrower()}
            value={kind}
            onChange={(next) => {
              changed();
              setKind(next);
              pick("");
            }}
            options={[
              { value: "student", label: m.aff_pupil() },
              { value: "staff", label: m.lib_staff() },
            ]}
          />
          {pupil && (
            <Field label={m.aff_class()}>
              <Select
                value={classId}
                onValueChange={(next) => {
                  changed();
                  setClass(next);
                  pick("");
                }}
                placeholder={m.aff_pick_class()}
                options={classes.map((one) => ({ value: one.id, label: one.name }))}
              />
            </Field>
          )}
          <Field label={m.lib_name()}>
            <SearchSelect
              disabled={pupil && !classId}
              placeholder={m.lib_pick_name()}
              value={id}
              onValueChange={(next) => {
                changed();
                pick(next);
              }}
              options={people.map((one) => ({ value: one.id, label: one.name, hint: one.nis }))}
            />
          </Field>
          {failure && (
            <p role="alert" className="text-sm text-destructive-ink">
              {errorMessage(failure)}
            </p>
          )}
        </>
      )}
    </FormDialog>
  );
}
