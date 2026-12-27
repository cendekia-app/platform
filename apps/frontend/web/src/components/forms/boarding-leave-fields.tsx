import type { LeavePlan } from "@cendekia/api-client/boarding";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { companies, leaveKinds } from "~/lib/boarding-leave";
import { collectorRelations } from "~/lib/collector";
import { addDays } from "~/lib/week";

type Company = LeavePlan["company"];
type Errors = Readonly<Record<string, string>>;

/** The server's own limits (0063 BR-003). */
const daysAhead = 60;
const longestLeave = 30;

const optionsOf = (words: Record<string, () => string>) =>
  Object.entries(words).map(([value, label]) => ({ value, label: label() }));

/** What a leave is for, when, and who goes along; `planOf` reads the form back. */
export function BoardingLeaveFields({
  today,
  errors,
  changed,
  company,
  onCompany,
  withStaff = false,
}: {
  today: string;
  errors: Errors;
  changed: () => void;
  company: Company;
  onCompany: (company: Company) => void;
  /** Whether the school itself may take the child to a health facility. */
  withStaff?: boolean;
}) {
  const [medical, setMedical] = useState(false);
  const goWith = (next: Company) => {
    onCompany(next);
    changed();
  };
  return (
    <>
      <Field label={m.brd_kind()} error={errors.kind}>
        <Select
          name="kind"
          required
          placeholder={m.brd_kind_pick()}
          onValueChange={(kind) => {
            setMedical(kind === "medical");
            if (kind !== "medical" && company === "staff") onCompany("guardian");
            changed();
          }}
          options={optionsOf(leaveKinds)}
        />
      </Field>
      <Field label={m.brd_company()}>
        <ChoiceGroup
          className="grid sm:grid-cols-2"
          value={company}
          onValueChange={(next) => goWith(next as Company)}
        >
          {Object.entries(companies).map(([value, label]) => (
            <ChoiceItem key={value} value={value}>
              {label()}
            </ChoiceItem>
          ))}
          {withStaff && medical && <ChoiceItem value="staff">{m.brd_staff()}</ChoiceItem>}
        </ChoiceGroup>
      </Field>
      {company === "named" && <Companion errors={errors} changed={changed} />}
      <Days today={today} errors={errors} changed={changed} atOnce={company === "staff"} />
      <Field label={m.brd_reason()} hint={m.brd_reason_hint()} error={errors.reason}>
        <Input name="reason" required maxLength={300} pattern=".*\S.*" title={m.form_required()} />
      </Field>
    </>
  );
}

function Companion({ errors, changed }: { errors: Errors; changed: () => void }) {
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
          options={optionsOf(collectorRelations)}
        />
      </Field>
    </>
  );
}

function Days({
  today,
  errors,
  changed,
  atOnce,
}: {
  today: string;
  errors: Errors;
  changed: () => void;
  /** The pupil goes now, so nobody has to say when. */
  atOnce: boolean;
}) {
  const [picked, pick] = useState(today);
  const first = atOnce ? today : picked;
  return (
    <>
      {!atOnce && (
        <Field label={m.brd_begins()} error={errors.begins}>
          <DatePicker
            name="begins"
            required
            value={first}
            today={today}
            min={today}
            max={addDays(today, daysAhead)}
            onChange={(day) => {
              pick(day);
              changed();
            }}
          />
        </Field>
      )}
      <div className="grid gap-5 sm:grid-cols-[1fr_8rem] sm:gap-3">
        <Field label={m.brd_due_day()} error={errors.dueDay}>
          <DatePicker
            // A later start also moves the end, so the two never cross.
            key={first}
            name="dueDay"
            required
            defaultValue={first}
            today={today}
            min={first}
            max={addDays(first, longestLeave)}
            onChange={changed}
          />
        </Field>
        <Field label={m.brd_due_time()} error={errors.dueTime}>
          <Input name="dueTime" type="time" required defaultValue="17:00" />
        </Field>
      </div>
    </>
  );
}
