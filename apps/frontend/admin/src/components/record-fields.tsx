import { levelInfo } from "@cendekia/core/organization";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";

import { useDirectory } from "~/lib/directory";

/** Chooses a foundation by name. */
export function FoundationField({
  error,
  value,
  onValueChange,
}: {
  error?: string;
  value?: string;
  onValueChange?: (id: string) => void;
}) {
  const { foundations } = useDirectory();
  return (
    <Field label={m.console_foundation()} error={error}>
      <SearchSelect
        name="foundationId"
        required
        value={value}
        onValueChange={onValueChange}
        placeholder={m.console_pick_foundation()}
        options={foundations.map(({ id, name }) => ({ value: id, label: name }))}
      />
    </Field>
  );
}

/** Chooses a school by name, from one foundation or, without one, from all of them. */
export function UnitField({
  foundation,
  error,
  optional,
  value,
  onValueChange,
  disabled,
}: {
  foundation?: string;
  error?: string;
  optional?: boolean;
  value?: string;
  onValueChange?: (id: string) => void;
  disabled?: boolean;
}) {
  const { units, nameOf } = useDirectory();
  const shown = foundation ? units.filter((unit) => unit.foundationId === foundation) : units;
  return (
    <Field label={m.console_unit()} error={error} optional={optional}>
      <SearchSelect
        key={foundation}
        name="unitId"
        required={!optional}
        disabled={disabled}
        value={value}
        onValueChange={onValueChange}
        placeholder={m.console_pick_unit()}
        options={shown.map((unit) => ({
          value: unit.id,
          label: unit.name,
          hint: foundation ? levelInfo(unit.level).label : nameOf(unit.foundationId),
        }))}
      />
    </Field>
  );
}

/** A labelled choice from a fixed set of words. */
export function ChoiceField<T extends string>({
  label,
  name,
  words,
  error,
  defaultValue,
}: {
  label: string;
  name: string;
  words: Record<T, () => string>;
  error?: string;
  defaultValue?: T;
}) {
  return (
    <Field label={label} error={error}>
      <Select
        name={name}
        required
        defaultValue={defaultValue}
        placeholder={m.group_prompt()}
        options={Object.entries<() => string>(words).map(([value, word]) => ({
          value,
          label: word(),
        }))}
      />
    </Field>
  );
}
