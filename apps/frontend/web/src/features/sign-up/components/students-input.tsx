import { m } from "@cendekia/i18n/messages";
import { Input } from "@cendekia/ui/components/input";

import { type DraftUnit, studentCount } from "../model/draft";

/** How many students a school has, checked while it is typed. */
export function StudentsInput({
  unit,
  onChange,
}: {
  unit: DraftUnit;
  onChange: (unit: DraftUnit) => void;
}) {
  return (
    <Input
      name={`students-${unit.key}`}
      required
      inputMode="numeric"
      maxLength={7}
      pattern="[1-9][0-9.]*"
      title={m.signup_students_wrong()}
      className="tabular"
      value={unit.students}
      onChange={(event) => {
        const { value } = event.target;
        event.target.setCustomValidity(
          !value || studentCount(value) ? "" : m.signup_students_wrong(),
        );
        onChange({ ...unit, students: value });
      }}
    />
  );
}
