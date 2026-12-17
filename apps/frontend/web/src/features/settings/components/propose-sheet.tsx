import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetHeader,
  SheetBody,
  SheetFooter,
  SheetDescription,
} from "@cendekia/ui/components/sheet";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import type { Policy } from "../model/settings-repository";
import type { Action } from "../model/simulate-policy";

export function ProposeSheet({
  policy,
  today,
  decide,
  close,
  submit,
}: {
  policy: Policy;
  today: string;
  decide: boolean;
  close: () => void;
  submit: (action: Action) => void;
}) {
  const [value, setValue] = useState("");
  const [from, setFrom] = useState("");
  const [reason, setReason] = useState("");
  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) close();
      }}
    >
      <SheetContent>
        <SheetHeader>
          <SheetTitle>{policy.label}</SheetTitle>
          <SheetDescription>{m.settings_demo()}</SheetDescription>
        </SheetHeader>
        <SheetBody className="flex flex-col gap-4">
          <dl className="flex flex-wrap gap-3 rounded-xl bg-subtle p-4">
            {[
              [m.settings_current(), policy.value],
              [m.settings_effective(), policy.effective],
            ].map(([label, text]) => (
              <div key={label} className="flex-1 basis-28">
                <dt className="text-sm text-muted-foreground">{label}</dt>
                <dd className="font-semibold tabular">{text}</dd>
              </div>
            ))}
          </dl>
          <Field label={m.settings_new_value()}>
            <Input value={value} onChange={(e) => setValue(e.target.value)} />
          </Field>
          <Field label={m.settings_from()}>
            <DatePicker
              label={m.settings_from()}
              min={today}
              today={today}
              value={from}
              onChange={setFrom}
            />
          </Field>
          <Field optional label={m.settings_reason()}>
            <Textarea rows={3} value={reason} onChange={(e) => setReason(e.target.value)} />
          </Field>
        </SheetBody>
        <SheetFooter className="flex-wrap">
          <Button variant="ghost" onClick={close}>
            {m.settings_cancel()}
          </Button>
          <Button
            variant="primary"
            disabled={!value.trim() || from < today}
            onClick={() =>
              submit({
                kind: decide ? "edit" : "propose",
                change: m.settings_change({
                  value: value.trim(),
                  date: formatDate(new Date(from), { month: "short" }),
                }),
                reason,
              })
            }
          >
            {decide ? m.settings_save() : m.settings_submit()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}
