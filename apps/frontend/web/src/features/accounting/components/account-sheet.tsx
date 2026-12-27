import type { BookAccount, BookAccountLine } from "@cendekia/api-client/accounting";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { booksApi } from "../hooks/books-api";
import { lineLabel, lines } from "../model/words";

/** Adds an account or changes one. The line decides where it stands in the statements. */
export function AccountSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: BookAccount;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [archived, archive] = useState(one?.archived ?? false);
  return (
    <FormDialog
      title={one ? m.acc_account_edit() : m.acc_account_add()}
      submit={m.acc_save()}
      send={(key, form) => {
        const body = {
          code: formText(form, "code"),
          name: formText(form, "name"),
          line: (one?.fromFinance ? one.line : formText(form, "line")) as BookAccountLine,
          archived,
        };
        return one ? booksApi.saveAccount(unit, one, body) : booksApi.addAccount(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.acc_account_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              placeholder={m.acc_account_example()}
              defaultValue={one?.name}
            />
          </Field>
          <Field label={m.acc_code()} error={errors.code} hint={m.acc_code_hint()}>
            <Input
              name="code"
              required
              inputMode="numeric"
              minLength={3}
              maxLength={8}
              pattern="[0-9]{3,8}"
              title={m.acc_code_hint()}
              defaultValue={one?.code}
            />
          </Field>
          <Field
            label={m.acc_line()}
            error={errors.line}
            hint={one?.fromFinance ? m.acc_line_fixed_hint() : m.acc_line_hint()}
          >
            <SearchSelect
              name="line"
              required
              disabled={one?.fromFinance}
              defaultValue={one?.line}
              options={lines.map((value) => ({ value, label: lineLabel[value]() }))}
            />
          </Field>
          {one && !one.fromFinance && (
            <Check
              label={m.acc_archive()}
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
