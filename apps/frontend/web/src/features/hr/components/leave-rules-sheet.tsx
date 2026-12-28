import type { StaffLeaveRules } from "@cendekia/api-client/hr";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import {
  SheetBody,
  Sheet,
  SheetContent,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";

import { hrApi, keys } from "../hooks/hr-api";

type Props = { unit: string; onSaved: () => void; onClose: () => void };

/** How much annual leave the school gives. The least is what the law asks for. */
export function LeaveRulesSheet({ unit, onSaved, onClose }: Props) {
  const query = useQuery({
    queryKey: keys.rules(unit),
    queryFn: () => hrApi.rules(unit),
    // The form starts from what is saved now.
    gcTime: 0,
  });
  if (query.data) return <RulesForm {...{ unit, onSaved, onClose }} rules={query.data} />;
  return (
    <Sheet open onOpenChange={(open) => !open && onClose()}>
      <SheetContent aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>{m.hr_rules()}</SheetTitle>
        </SheetHeader>
        <SheetBody>
          <ListState query={query} explain={errorMessage}>
            {() => null}
          </ListState>
        </SheetBody>
      </SheetContent>
    </Sheet>
  );
}

function RulesForm({ unit, rules, onSaved, onClose }: Props & { rules: StaffLeaveRules }) {
  const [annualDays, setDays] = useState(rules.annualDays);
  const [afterMonths, setMonths] = useState(rules.afterMonths);
  return (
    <FormDialog
      title={m.hr_rules()}
      submit={m.hr_save()}
      send={() => hrApi.saveRules(unit, rules.version, { annualDays, afterMonths })}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <Field label={m.hr_annual_days()}>
            <NumberInput
              className="w-36"
              min={12}
              max={60}
              value={annualDays}
              onValueChange={(next) => {
                changed();
                setDays(next);
              }}
            />
          </Field>
          <Field label={m.hr_after_months()}>
            <NumberInput
              className="w-36"
              min={0}
              max={12}
              value={afterMonths}
              onValueChange={(next) => {
                changed();
                setMonths(next);
              }}
            />
          </Field>
        </>
      )}
    </FormDialog>
  );
}
