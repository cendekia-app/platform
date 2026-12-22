import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { useId } from "react";

import { denominationLabel, optionLabel, weekdayLabel } from "../model/policy-text";
import type { Policy, PolicyValue } from "../model/settings-repository";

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

/** The control for a policy's type (spec 0010 UX-002). */
export function PolicyControl({
  policy,
  draft,
  onChange,
  error,
  disabled,
}: {
  policy: Policy;
  draft: PolicyValue;
  onChange: (value: PolicyValue) => void;
  error?: string;
  disabled: boolean;
}) {
  const label = m.settings_new_value();
  const c = policy.constraints;
  switch (policy.type) {
    case "choices":
      return (
        <Checks
          legend={label}
          error={error}
          disabled={disabled}
          options={(c.options ?? []).map((o) => ({
            key: o,
            label: optionLabel(o),
            checked: draft.choices?.includes(o) ?? false,
          }))}
          onToggle={(key, on) =>
            onChange({ choices: toggle(draft.choices ?? [], key, on, (a, b) => a === b) })
          }
        />
      );
    case "weekdays":
      return (
        <Checks
          legend={label}
          error={error}
          disabled={disabled}
          options={[1, 2, 3, 4, 5, 6, 7].map((d) => ({
            key: String(d),
            label: weekdayLabel(d),
            checked: draft.weekdays?.includes(d) ?? false,
          }))}
          onToggle={(key, on) =>
            onChange({
              weekdays: toggle(draft.weekdays ?? [], Number(key), on, (a, b) => a === b).sort(
                (a, b) => a - b,
              ),
            })
          }
        />
      );
    case "denominations": {
      const chosen = draft.denominations ?? [];
      // shortcut: a unit cannot add a face value outside the list, add an input when a school needs one.
      const all = [
        ...cash,
        ...(policy.value.denominations ?? []).filter(
          (d) => !cash.some((x) => x.value === d.value && x.form === d.form),
        ),
      ];
      return (
        <Checks
          legend={label}
          error={error}
          disabled={disabled}
          options={all.map((d) => ({
            key: `${d.form}:${d.value}`,
            label: denominationLabel(d),
            checked: chosen.some((x) => x.value === d.value && x.form === d.form),
          }))}
          onToggle={(key, on) => {
            const item = all.find((d) => `${d.form}:${d.value}` === key)!;
            onChange({
              denominations: toggle(
                chosen,
                item,
                on,
                (a, b) => a.value === b.value && a.form === b.form,
              ),
            });
          }}
        />
      );
    }
    case "amount_limit":
      return (
        <div className="flex flex-col gap-2">
          <Field label={label} error={error}>
            <RupiahInput
              value={draft.amount ?? 0}
              disabled={disabled || draft.noLimit}
              onValueChange={(amount) => onChange({ amount: amount || undefined })}
            />
          </Field>
          {c.noLimitAllowed && (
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
    case "boolean":
      return (
        <Field label={label} error={error}>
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
    case "time_of_day":
      return (
        <Field label={label} hint={m.policy_time_hint()} error={error}>
          <Input
            type="time"
            step={300}
            value={draft.timeOfDay ?? ""}
            disabled={disabled}
            onChange={(e) => onChange({ timeOfDay: e.target.value })}
          />
        </Field>
      );
    default:
      return (
        <Field label={label} hint={m.policy_days_hint()} error={error}>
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
}
