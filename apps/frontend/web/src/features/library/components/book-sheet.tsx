import type { LibraryBook, LibraryBookForm } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { libraryApi } from "../hooks/library-api";
import { CopiesFields, copiesIn } from "./copies-fields";

/** Records a title with its copies, or changes what is written about it. */
export function BookSheet({
  unit,
  one,
  onSaved,
  onClose,
}: {
  unit: string;
  one?: LibraryBook;
  onSaved: (book: LibraryBook) => void;
  onClose: () => void;
}) {
  const [lendable, lend] = useState(one?.lendable ?? true);
  return (
    <FormDialog
      title={one ? m.lib_book_edit() : m.lib_book_add()}
      submit={m.ofc_save()}
      send={async (key, form) => {
        const year = Number(formText(form, "year"));
        const body: LibraryBookForm = {
          title: formText(form, "title"),
          authors: formText(form, "authors"),
          publisher: formText(form, "publisher"),
          isbn: formText(form, "isbn"),
          callNumber: formText(form, "callNumber"),
          subject: formText(form, "subject"),
          lendable,
          ...(year ? { year } : {}),
        };
        return one
          ? libraryApi.saveBook(unit, one, body)
          : libraryApi.addBook(unit, key, { ...body, copies: copiesIn(form) });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.lib_title()} error={errors.title}>
            <Input
              name="title"
              required
              maxLength={300}
              pattern=".*\S.*"
              defaultValue={one?.title}
            />
          </Field>
          <Field label={m.lib_authors()} hint={m.lib_authors_hint()}>
            <Input name="authors" maxLength={300} defaultValue={one?.authors} />
          </Field>
          <div className="grid gap-5 sm:grid-cols-[2fr_1fr]">
            <Field label={m.lib_publisher()}>
              <Input name="publisher" maxLength={150} defaultValue={one?.publisher} />
            </Field>
            <Field label={m.lib_year()} error={errors.year}>
              <Input
                name="year"
                inputMode="numeric"
                pattern="[12]\d{3}"
                maxLength={4}
                defaultValue={one?.year}
              />
            </Field>
          </div>
          <div className="grid gap-5 sm:grid-cols-2">
            <Field label={m.lib_call_number()}>
              <Input
                name="callNumber"
                maxLength={50}
                placeholder="813 HIR l"
                defaultValue={one?.callNumber}
              />
            </Field>
            <Field label={m.lib_isbn()}>
              <Input name="isbn" maxLength={32} defaultValue={one?.isbn} />
            </Field>
          </div>
          <Field label={m.lib_subject()}>
            <Input
              name="subject"
              maxLength={200}
              placeholder={m.lib_subject_example()}
              defaultValue={one?.subject}
            />
          </Field>
          {!one && <CopiesFields {...{ errors, changed }} />}
          <Check
            label={m.lib_lendable()}
            checked={lendable}
            onChange={(next) => {
              changed();
              lend(next);
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
