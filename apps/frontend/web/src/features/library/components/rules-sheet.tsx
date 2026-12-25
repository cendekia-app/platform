import type { LendingAllowance, LendingRules } from "@cendekia/api-client/library";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { toast } from "sonner";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";

import { keys, libraryApi } from "../hooks/library-api";

/** How many books pupils and staff may have, for how long, and how often they may extend. */
export function RulesSheet({ unit, onClose }: { unit: string; onClose: () => void }) {
  const query = useQuery({
    queryKey: keys.rules(unit),
    queryFn: () => libraryApi.rules(unit),
    // The form starts from what is saved now.
    gcTime: 0,
  });
  if (query.data) return <RulesForm {...{ unit, onClose }} rules={query.data} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.lib_rules()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </SheetBody>
        <SheetFooter>
          <Button className="sm:ml-auto" onClick={onClose}>
            {m.lib_close()}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  );
}

type Reader = "pupils" | "staff";

function RulesForm({
  unit,
  rules,
  onClose,
}: {
  unit: string;
  rules: LendingRules;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const [draft, setDraft] = useState({ pupils: rules.pupils, staff: rules.staff });
  const set = (who: Reader, next: LendingAllowance) =>
    setDraft((before) => Object.assign({}, before, { [who]: next }));
  return (
    <FormDialog
      title={m.lib_rules()}
      submit={m.ofc_save()}
      send={() => libraryApi.saveRules(unit, rules.version, draft)}
      onSaved={() => {
        void client.invalidateQueries({ queryKey: ["library", unit] });
        toast.success(m.lib_rules_saved());
        onClose();
      }}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          {(["pupils", "staff"] as const).map((who) => (
            <Allowance
              key={who}
              title={who === "pupils" ? m.aff_pupil() : m.lib_staff()}
              value={draft[who]}
              onChange={(next) => {
                changed();
                set(who, next);
              }}
            />
          ))}
        </>
      )}
    </FormDialog>
  );
}

const limits = [
  { part: "books", label: m.lib_rule_books, min: 1, max: 50 },
  { part: "days", label: m.lib_rule_days, min: 1, max: 365 },
  { part: "renewals", label: m.lib_rule_renewals, min: 0, max: 10 },
] as const;

function Allowance({
  title,
  value,
  onChange,
}: {
  title: string;
  value: LendingAllowance;
  onChange: (value: LendingAllowance) => void;
}) {
  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-3 text-sm font-semibold">{title}</legend>
      {limits.map(({ part, label, min, max }) => (
        <Field key={part} label={label()}>
          <NumberInput
            className="w-36"
            {...{ min, max }}
            value={value[part]}
            onValueChange={(next) => onChange({ ...value, [part]: next })}
          />
        </Field>
      ))}
    </fieldset>
  );
}
