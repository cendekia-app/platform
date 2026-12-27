import { m } from "@cendekia/i18n/messages";
import { Select } from "@cendekia/ui/components/select";

import type { Semester } from "../model/semester";

export function SemesterSelect({
  items,
  value,
  onChange,
}: {
  items: readonly Semester[];
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <Select
      aria-label={m.grd_semester()}
      className="w-56"
      value={value}
      onValueChange={onChange}
      options={items.map(({ id, name }) => ({ value: id, label: name }))}
    />
  );
}
