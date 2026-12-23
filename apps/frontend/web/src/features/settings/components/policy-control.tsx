import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { type ReactNode, useId } from "react";

import { denominationLabel, optionLabel, weekdayLabel } from "../model/policy-text";
import type { Policy, PolicyValue } from "../model/settings-repository";

type Denomination = NonNullable<PolicyValue["denominations"]>[number];

// Indonesia's notes and coins in use; a unit switches off the ones it does not take.
const cash = [
  ...[100000, 50000, 20000, 10000, 5000, 2000, 1000].map((value) => ({
    value,
    form: "note" as const,
  })),
  ...[1000, 500, 200, 100].map((value) => ({ value, form: "coin" as const })),
];

function Checks({
  legend,
  error,
  options,
  onToggle,
  disabled,
}: {
  legend: string;
  error?: string;
  options: { key: string; label: string; checked: boolean }[];
  onToggle: (key: string, checked: boolean) => void;
  disabled: boolean;
}) {
  const id = useId();
  return (
    <fieldset aria-describedby={error ? `${id}-error` : undefined} className="min-w-0">
      <legend className="mb-1 text-sm font-semibold">{legend}</legend>
      <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
        {options.map((o) => (
          <label key={o.key} className="flex min-h-9 items-center gap-3 pointer-coarse:min-h-11">
            <Checkbox
              checked={o.checked}
              disabled={disabled}
              aria-invalid={error ? true : undefined}
              onCheckedChange={(checked) => onToggle(o.key, checked === true)}
            />
            <span className="text-sm">{o.label}</span>
          </label>
        ))}
      </div>
      {error && (
        <p id={`${id}-error`} role="alert" className="text-danger-ink mt-1 text-sm">
          {error}
        </p>
      )}
    </fieldset>
  );
}

const toggle = <T,>(list: T[], item: T, on: boolean, same: (a: T, b: T) => boolean) =>
  on ? [...list.filter((x) => !same(x, item)), item] : list.filter((x) => !same(x, item));

interface ControlProps {
  policy: Policy;
  draft: PolicyValue;
  onChange: (value: PolicyValue) => void;
  error?: string;
  disabled: boolean;
}

const equal = <T,>(a: T, b: T) => a === b;
const sameCash = (a: Denomination, b: Denomination) => a.value === b.value && a.form === b.form;

function ChoicesControl({ policy, draft, onChange, error, disabled }: ControlProps) {
  return (
    <Checks
      legend={m.settings_new_value()}
      error={error}
      disabled={disabled}
      options={(policy.constraints.options ?? []).map((o) => ({
        key: o,
        label: optionLabel(o),
        checked: draft.choices?.includes(o) ?? false,
      }))}
      onToggle={(key, on) => onChange({ choices: toggle(draft.choices ?? [], key, on, equal) })}
    />
  );
}

function WeekdaysControl({ draft, onChange, error, disabled }: ControlProps) {
  return (
    <Checks
      legend={m.settings_new_value()}
      error={error}
      disabled={disabled}
      options={[1, 2, 3, 4, 5, 6, 7].map((d) => ({
        key: String(d),
        label: weekdayLabel(d),
        checked: draft.weekdays?.includes(d) ?? false,
      }))}
      onToggle={(key, on) => {
        const days = toggle(draft.weekdays ?? [], Number(key), on, equal);
        onChange({ weekdays: days.toSorted((a, b) => a - b) });
      }}
    />
  );
}

function DenominationsControl({ policy, draft, onChange, error, disabled }: ControlProps) {
  const chosen = draft.denominations ?? [];
  // shortcut: a unit cannot add a face value outside the list, add an input when a school needs one.
  const all = [
    ...cash,
    ...(policy.value.denominations ?? []).filter((d) => !cash.some((x) => sameCash(x, d))),
  ];
  return (
    <Checks
      legend={m.settings_new_value()}
      error={error}
      disabled={disabled}
      options={all.map((d) => ({
        key: `${d.form}:${d.value}`,
        label: denominationLabel(d),
        checked: chosen.some((x) => sameCash(x, d)),
      }))}
      onToggle={(key, on) => {
        const item = all.find((d) => `${d.form}:${d.value}` === key)!;
        onChange({ denominations: toggle(chosen, item, on, sameCash) });
      }}
    />
  );
}

function AmountControl({ policy, draft, onChange, error, disabled }: ControlProps) {
  return (
    <div className="flex flex-col gap-2">
      <Field label={m.settings_new_value()} error={error}>
        <RupiahInput
          value={draft.amount ?? 0}
          disabled={disabled || draft.noLimit}
          onValueChange={(amount) => onChange({ amount: amount || undefined })}
        />
      </Field>
      {policy.constraints.noLimitAllowed && (
        <label className="flex min-h-9 items-center gap-3 pointer-coarse:min-h-11">
          <Checkbox
            checked={draft.noLimit ?? false}
            disabled={disabled}
            onCheckedChange={(on) => onChange(on === true ? { noLimit: true } : {})}
          />
          <span className="text-sm">{m.policy_no_limit()}</span>
        </label>
      )}
    </div>
  );
}

function BooleanControl({ draft, onChange, error, disabled }: ControlProps) {
  return (
    <Field label={m.settings_new_value()} error={error}>
      <ChoiceGroup
        value={draft.boolean === undefined ? "" : String(draft.boolean)}
        disabled={disabled}
        onValueChange={(v) => onChange({ boolean: v === "true" })}
      >
        <ChoiceItem value="true">{m.policy_yes()}</ChoiceItem>
        <ChoiceItem value="false">{m.policy_no()}</ChoiceItem>
      </ChoiceGroup>
    </Field>
  );
}

function TimeControl({ draft, onChange, error, disabled }: ControlProps) {
  return (
    <Field label={m.settings_new_value()} hint={m.policy_time_hint()} error={error}>
      <Input
        type="time"
        step={300}
        value={draft.timeOfDay ?? ""}
        disabled={disabled}
        onChange={(e) => onChange({ timeOfDay: e.target.value })}
      />
    </Field>
  );
}

function IntegerControl({ draft, onChange, error, disabled }: ControlProps) {
  return (
    <Field label={m.settings_new_value()} hint={m.policy_days_hint()} error={error}>
      <Input
        type="text"
        inputMode="numeric"
        value={draft.integer === undefined ? "" : String(draft.integer)}
        disabled={disabled}
        onChange={(e) => {
          const digits = e.target.value.replace(/\D/g, "").slice(0, 4);
          onChange({ integer: digits ? Number(digits) : undefined });
        }}
      />
    </Field>
  );
}

const controls: Partial<Record<Policy["type"], (props: ControlProps) => ReactNode>> = {
  choices: ChoicesControl,
  weekdays: WeekdaysControl,
  denominations: DenominationsControl,
  amount_limit: AmountControl,
  boolean: BooleanControl,
  time_of_day: TimeControl,
};

/** The control for a policy's type (spec 0010 UX-002). */
export function PolicyControl(props: ControlProps) {
  const Control = controls[props.policy.type] ?? IntegerControl;
  return <Control {...props} />;
}
