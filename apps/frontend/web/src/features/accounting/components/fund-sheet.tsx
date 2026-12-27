import type { BookFund } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { booksApi } from "../hooks/books-api";

/** Adds a fund, or renames one. Whether its giver limits it is settled when it is made. */
export function FundSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: BookFund;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [use, setUse] = useState<"free" | "restricted">("restricted");
  const [archived, archive] = useState(one?.archived ?? false);
  return (
    <FormDialog
      title={one ? m.acc_fund_edit() : m.acc_fund_add()}
      description={m.acc_fund_about()}
      submit={m.acc_save()}
      send={(key, form) => {
        const name = formText(form, "name");
        return one
          ? booksApi.saveFund(unit, one, { name, archived })
          : booksApi.addFund(unit, key, { name, restricted: use === "restricted" });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.acc_fund_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.acc_fund_example()}
              defaultValue={one?.name}
            />
          </Field>
          {!one && (
            <Field label={m.acc_fund_use()} hint={m.acc_fund_use_hint()}>
              <Segmented
                fill
                label={m.acc_fund_use()}
                value={use}
                onChange={(next) => {
                  changed();
                  setUse(next);
                }}
                options={[
                  { value: "restricted", label: m.acc_restricted_short() },
                  { value: "free", label: m.acc_free_short() },
                ]}
              />
            </Field>
          )}
          {one && !one.general && (
            <Check
              label={m.acc_fund_archive()}
              checked={archived}
              onChange={(next) => {
                changed();
                archive(next);
              }}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
