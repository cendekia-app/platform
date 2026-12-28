import type { GateBook, GateRow, GateSaved } from "@cendekia/api-client/security";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { SearchSelect } from "@cendekia/ui/components/search-select";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormDialog, type FormErrors } from "~/components/forms/form-sheet";

import { gate } from "../api/book";
import { type Action, passCode } from "../model/register";
import { Attest, Permit } from "./permission";

export const label = {
  duty: m.sec_add_duty,
  visit: m.sec_add_visit,
  leave: m.sec_add_leave,
  incident: m.sec_add_incident,
  finish: m.sec_finish,
  collect: m.sec_collect,
  cancel: m.sec_cancel,
  revoke: m.sec_revoke,
  resolve: m.sec_resolve,
};
export const saved = {
  duty: m.sec_duty_saved,
  cancel: m.sec_cancel_saved,
  visit: m.sec_visit_saved,
  finish: m.sec_finish_saved,
  incident: m.sec_incident_saved,
  resolve: m.sec_resolve_saved,
  leave: m.sec_leave_saved,
  revoke: m.sec_revoke_saved,
  collect: m.sec_collect_saved,
};
export const purpose = {
  meeting: m.sec_meeting,
  delivery: m.sec_delivery,
  service: m.sec_service,
  other: m.sec_other,
};
export const category = {
  hazard: m.sec_hazard,
  access: m.sec_access,
  damage: m.sec_damage,
  other: m.sec_other,
};
export const person = (book: GateBook, id: string) =>
  book.officers.find((p) => p.id === id)?.name ?? m.sec_officer_unknown();
const options = (labels: Record<string, () => string>) =>
  Object.entries(labels).map(([value, name]) => ({ value, label: name() }));
type Fields = { errors: FormErrors; changed: () => void; book: GateBook };
function Duty({ errors, changed, book }: Fields) {
  const [late, set] = useState(false);
  return (
    <>
      <Field label={m.sec_officer()} hint={m.sec_duty_hint()} error={errors.officerId}>
        <SearchSelect
          name="officerId"
          required
          options={book.officers
            .filter((p) => p.eligible)
            .map((p) => ({ value: p.id, label: p.name }))}
          onValueChange={changed}
        />
      </Field>
      <Field label={m.sec_day()} error={errors.day}>
        <DatePicker
          name="day"
          today={book.today}
          min={book.today}
          defaultValue={book.today}
          onChange={changed}
          required
        />
      </Field>
      <div className="grid grid-cols-2 gap-3">
        <Field label={m.sec_start()} error={errors.start}>
          <Input type="time" required name="start" />
        </Field>
        <Field label={m.sec_end()} error={!late && errors.end}>
          <Input type="time" disabled={late} required={!late} name="end" />
        </Field>
      </div>
      <label className="flex min-h-11 items-center gap-3 text-sm">
        <Checkbox
          name="late"
          checked={late}
          onCheckedChange={(v) => {
            set(v === true);
            changed();
          }}
        />
        {m.sec_late()}
      </label>
    </>
  );
}
function Visit({ errors, changed, book }: Fields) {
  return (
    <>
      <Field label={m.sec_name()} error={errors.name} hint={m.sec_name_hint()}>
        <Input required name="name" maxLength={120} />
      </Field>
      <Field label={m.sec_host()} error={errors.hostId}>
        <SearchSelect
          required
          name="hostId"
          options={book.officers.map((p) => ({ value: p.id, label: p.name }))}
          onValueChange={changed}
        />
      </Field>
      <Field label={m.sec_purpose()} error={errors.purpose}>
        <Select options={options(purpose)} name="purpose" required onValueChange={changed} />
      </Field>
      <Attest text={m.sec_expected()} error={errors.confirm} change={changed} />
    </>
  );
}
function Incident({ errors, changed }: Fields) {
  return (
    <>
      <p className="text-sm">{m.sec_incident_hint()}</p>
      <Field label={m.sec_category()} error={errors.category}>
        <Select required name="category" options={options(category)} onValueChange={changed} />
      </Field>
      <Field label={m.sec_place()} error={errors.place}>
        <Input name="place" maxLength={100} required />
      </Field>
      <Field label={m.sec_action()} error={errors.action}>
        <Input name="action" maxLength={500} required />
      </Field>
    </>
  );
}
function Decision({
  action,
  row,
  errors,
  changed,
  book,
}: Fields & { action: Action; row: GateRow }) {
  const e = row.record;
  switch (action) {
    case "collect":
      return (
        <>
          <p className="font-medium">{row.student}</p>
          <p className="text-sm">
            {m.sec_allowed()} <strong>{row.name}</strong>
          </p>
          <Field label={m.sec_original()} hint={m.sec_collect_hint()} error={errors.name}>
            <Input name="name" required maxLength={120} />
          </Field>
          <Attest text={m.sec_id_seen()} error={errors.confirm} change={changed} />
        </>
      );
    case "cancel":
      return (
        <>
          <strong>{person(book, e.duty!.officerId)}</strong>
          <p>{m.sec_stop_shift()}</p>
        </>
      );
    case "revoke":
      return (
        <>
          <strong>{row.student}</strong>
          <p>{m.sec_withdraw()}</p>
        </>
      );
    case "finish":
      return (
        <>
          <strong>{row.name ?? passCode(e)}</strong>
          <p>{m.sec_exit_hint()}</p>
        </>
      );
    default:
      return (
        <>
          <strong>{e.incident?.place}</strong>
          <p>{e.incident?.action}</p>
          <Field label={m.sec_follow_up()} error={errors.followUp}>
            <Input required name="followUp" maxLength={500} />
          </Field>
        </>
      );
  }
}
export function EntryDialog({
  action,
  row,
  book,
  unit,
  close,
  done,
}: {
  action: Action;
  row?: GateRow;
  book: GateBook;
  unit: string;
  close: () => void;
  done: (saved: GateSaved) => void;
}) {
  if (action === "leave")
    return <Permit unit={unit} today={book.today} onClose={close} onSaved={done} />;
  return (
    <FormDialog
      title={label[action]()}
      submit={label[action]()}
      onClose={close}
      onSaved={done}
      send={(key, form) => gate(unit).send(action, key, form, row?.record)}
    >
      {(errors, changed) => {
        const fields = { errors, changed, book };
        if (action === "duty") return <Duty {...fields} />;
        if (action === "visit") return <Visit {...fields} />;
        if (action === "incident") return <Incident {...fields} />;
        return row && <Decision {...fields} row={row} action={action} />;
      }}
    </FormDialog>
  );
}
