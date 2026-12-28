import type { LibraryCopiesForm } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { formText } from "~/lib/form-text";

const most = 100;

/** The copies as `CopiesFields` holds them. */
export function copiesIn(form: FormData): LibraryCopiesForm {
  const codes = formText(form, "codes")
    .split(/[\s,;]+/)
    .filter(Boolean);
  return codes.length ? { codes } : { count: Number(formText(form, "count")) };
}

/** How many copies get a new code, or the codes that are on the books already. */
export function CopiesFields({
  errors,
  changed,
}: {
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  const [own, setOwn] = useState(false);
  const [count, setCount] = useState(1);
  return (
    <>
      <Field label={m.lib_codes()}>
        <Segmented<"new" | "own">
          fill
          label={m.lib_codes()}
          value={own ? "own" : "new"}
          onChange={(next) => {
            changed();
            setOwn(next === "own");
          }}
          options={[
            { value: "new", label: m.lib_codes_new() },
            { value: "own", label: m.lib_codes_own() },
          ]}
        />
      </Field>
      {own ? (
        <Field label={m.lib_codes_list()} hint={m.lib_codes_hint()} error={errors.codes}>
          <Textarea name="codes" required rows={4} className="font-mono" />
        </Field>
      ) : (
        <Field label={m.lib_copies_count()}>
          <NumberInput
            name="count"
            className="w-36"
            min={1}
            max={most}
            value={count}
            onValueChange={(next) => {
              changed();
              setCount(next);
            }}
          />
        </Field>
      )}
    </>
  );
}
