import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { collectorRelations } from "~/lib/collector";
import { addDays } from "~/lib/week";

/** The server's own limits (0060 BR-003). */
const daysAhead = 90;
const longestPermit = 366;

/** Who may collect a child and on which days; `permitOf` reads the form back. */
export function CollectorFields({
  today,
  errors,
  changed,
}: {
  today: string;
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  const [several, setSeveral] = useState(false);
  const [first, setFirst] = useState(today);
  return (
    <>
      <Field label={m.collector_name()} hint={m.collector_name_hint()} error={errors.name}>
        <Input name="name" required maxLength={150} pattern=".*\S.*" title={m.form_required()} />
      </Field>
      <Field label={m.collector_relation()} error={errors.relationship}>
        <Select
          name="relationship"
          required
          placeholder={m.collector_relation_pick()}
          onValueChange={changed}
          options={Object.entries(collectorRelations).map(([value, label]) => ({
            value,
            label: label(),
          }))}
        />
      </Field>
      <Field label={m.collector_when()}>
        <ChoiceGroup
          className="grid grid-cols-2"
          value={several ? "days" : "today"}
          onValueChange={(value) => {
            setSeveral(value === "days");
            changed();
          }}
        >
          <ChoiceItem value="today">{m.collector_today()}</ChoiceItem>
          <ChoiceItem value="days">{m.collector_days()}</ChoiceItem>
        </ChoiceGroup>
      </Field>
      {several && (
        <div className="grid gap-5 sm:grid-cols-2">
          <Field label={m.leave_first()} error={errors.firstDay}>
            <DatePicker
              name="firstDay"
              required
              value={first}
              today={today}
              min={today}
              max={addDays(today, daysAhead)}
              onChange={(day) => {
                setFirst(day);
                changed();
              }}
            />
          </Field>
          <Field label={m.leave_last()} error={errors.lastDay}>
            <DatePicker
              // A later start also moves the end, so the two never cross.
              key={first}
              name="lastDay"
              required
              defaultValue={first}
              today={today}
              min={first}
              max={addDays(first, longestPermit - 1)}
              onChange={changed}
            />
          </Field>
        </div>
      )}
    </>
  );
}
