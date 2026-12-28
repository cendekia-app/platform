import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";

import { collectorRelations } from "~/lib/collector";

import type { FormErrors } from "./form-sheet";

/** Who takes a boarder along, and the name of somebody the guardian names; `companyOf` reads the form back. */
export function CompanyFields<T extends string>({
  label,
  words,
  company,
  onCompany,
  errors,
  changed,
}: {
  label: string;
  words: Readonly<Partial<Record<T, () => string>>>;
  company: T;
  onCompany: (company: T) => void;
  errors: FormErrors;
  changed: () => void;
}) {
  return (
    <>
      <Field label={label}>
        <ChoiceGroup
          className="grid sm:grid-cols-2"
          value={company}
          onValueChange={(next) => onCompany(next as T)}
        >
          {Object.entries<(() => string) | undefined>(words).map(
            ([value, word]) =>
              word && (
                <ChoiceItem key={value} value={value}>
                  {word()}
                </ChoiceItem>
              ),
          )}
        </ChoiceGroup>
      </Field>
      {company === "named" && <Companion errors={errors} changed={changed} />}
    </>
  );
}

function Companion({ errors, changed }: { errors: FormErrors; changed: () => void }) {
  return (
    <>
      <Field label={m.collector_name()} hint={m.brd_named_hint()} error={errors.companionName}>
        <Input
          name="companionName"
          required
          maxLength={150}
          pattern=".*\S.*"
          title={m.form_required()}
        />
      </Field>
      <Field label={m.collector_relation()} error={errors.companionRelationship}>
        <Select
          name="companionRelationship"
          required
          placeholder={m.collector_relation_pick()}
          onValueChange={changed}
          options={Object.entries(collectorRelations).map(([value, name]) => ({
            value,
            label: name(),
          }))}
        />
      </Field>
    </>
  );
}
