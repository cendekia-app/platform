import type { SchoolYear } from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";

export function YearSelect({
  items,
  value,
  disabled,
  onChange,
}: {
  items: readonly SchoolYear[];
  value: string;
  disabled?: boolean;
  onChange: (id: string) => void;
}) {
  return (
    <Select
      aria-label={m.tch_year()}
      className="w-40"
      value={value}
      {...(disabled ? { disabled } : {})}
      onValueChange={onChange}
      options={items.map(({ id, name }) => ({ value: id, label: name }))}
    />
  );
}
