import { m } from "@cendekia/i18n/messages";
import { DateInput } from "@cendekia/ui/components/date-input";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Select } from "@cendekia/ui/components/select";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { type ReactNode, useState } from "react";

import type { FormErrors } from "~/components/forms/form-sheet";

import type { Register } from "../api/register";

export type ActionProps = {
  api: Register;
  today: string;
  done: (text: string) => void;
  close: () => void;
};

type Control = { name: string; label: string; errors: FormErrors };

export function TextField({
  name,
  label,
  errors,
  max = 100,
  optional = false,
  example,
  initial,
}: { initial?: string; max?: number; optional?: boolean; example?: string } & Control) {
  return (
    <Field label={label} hint={optional ? m.prc_optional() : undefined} error={errors[name]}>
      <Input
        name={name}
        maxLength={max}
        required={!optional}
        pattern=".*\S.*"
        title={m.form_required()}
        placeholder={example}
        defaultValue={initial}
      />
    </Field>
  );
}

export function Quantity({
  name,
  label,
  errors,
  min = 0,
  max = 100000,
  initial,
}: { min?: number; max?: number; initial?: number } & Control) {
  return (
    <Field label={label} error={errors[name]}>
      <Input
        type="number"
        inputMode="numeric"
        name={name}
        required
        min={min}
        max={max}
        step={1}
        defaultValue={initial}
      />
    </Field>
  );
}

export function Price({
  name,
  label,
  errors,
  initial = 0,
  onChange,
}: { initial?: number; onChange?: (v: number) => void } & Control) {
  const [amount, set] = useState(initial);
  return (
    <Field label={label} error={errors[name]}>
      <RupiahInput
        required
        name={name}
        value={amount}
        onValueChange={(v) => {
          set(v);
          onChange?.(v);
        }}
      />
    </Field>
  );
}

export function DateField({ name, label, errors, initial = "" }: Control & { initial?: string }) {
  const [value, set] = useState(initial);
  return (
    <Field label={label} error={errors[name]}>
      <DateInput name={name} value={value} onChange={set} required pattern="\d{2}/\d{2}/\d{4}" />
    </Field>
  );
}

export function Condition({ initial = "good" }: { initial?: string }) {
  return (
    <Field label={m.prc_condition()}>
      <Select
        name="condition"
        defaultValue={initial}
        options={[
          { value: "good", label: m.prc_good() },
          { value: "repair", label: m.prc_repair() },
          { value: "broken", label: m.prc_broken() },
        ]}
      />
    </Field>
  );
}

export function Fact({ label, children }: { label: string; children: ReactNode }) {
  if (children == null || children === "") return null;
  return (
    <div className="grid min-w-0 gap-1 text-sm wrap-anywhere">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="font-medium tabular-nums">{children}</dd>
    </div>
  );
}

export function Details({
  title,
  close,
  children,
  actions,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
  actions: ReactNode;
}) {
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) close();
      }}
    >
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle className="wrap-anywhere">{title}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="flex min-w-0 flex-col gap-5 text-sm wrap-anywhere">{children}</div>
        </SheetBody>
        {actions && <SheetFooter>{actions}</SheetFooter>}
      </SheetContent>
    </Sheet>
  );
}
