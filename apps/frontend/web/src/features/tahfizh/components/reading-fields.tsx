import type { ReadingBook } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";

import { quran, type ReadingDraft } from "../model/reading";
import { PassageFields } from "./passage-fields";

/** Which pages of which book, or which verses once the pupil reads the Quran itself. */
export function ReadingFields({
  value,
  onChange,
  books,
  errors,
}: {
  value: ReadingDraft;
  onChange: (value: ReadingDraft) => void;
  books: readonly ReadingBook[];
  errors: Readonly<Record<string, string>>;
}) {
  const open = books.filter(({ archived }) => !archived);
  const pages = open.find(({ id }) => id === value.book)?.pages;
  return (
    <>
      {open.length > 0 && (
        <Field label={m.thf_book()}>
          <Select
            value={value.book}
            onValueChange={(book) =>
              onChange({ ...value, book, first: undefined, last: undefined })
            }
            options={[
              ...open.map(({ id, name }) => ({ value: id, label: name })),
              { value: quran, label: m.hafalan_quran() },
            ]}
          />
        </Field>
      )}
      {pages === undefined ? (
        <PassageFields
          value={value.passage}
          errors={errors}
          onChange={(passage) => onChange({ ...value, passage })}
        />
      ) : (
        <div className="grid grid-cols-2 items-start gap-3">
          <PageField
            name="firstPage"
            label={m.thf_page_from()}
            most={pages}
            value={value.first}
            error={errors.firstPage}
            onChange={(first) => onChange({ ...value, first, last: first })}
          />
          <PageField
            name="lastPage"
            label={m.thf_page_to()}
            most={pages}
            value={value.last}
            error={errors.lastPage}
            onChange={(last) => onChange({ ...value, last })}
          />
        </div>
      )}
    </>
  );
}

export function PageField({
  name,
  label,
  most,
  value,
  error,
  onChange,
}: {
  name: string;
  label: string;
  most: number;
  value: number | undefined;
  error: string | undefined;
  onChange: (page: number | undefined) => void;
}) {
  return (
    <Field label={label} error={error}>
      <Input
        name={name}
        type="number"
        inputMode="numeric"
        min={1}
        max={most}
        required
        title={m.thf_page_max({ count: formatNumber(most) })}
        value={value ?? ""}
        onChange={({ target }) => onChange(target.value === "" ? undefined : Number(target.value))}
      />
    </Field>
  );
}
