import type { CanteenStall } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { canteenApi } from "../hooks/canteen-api";
import { StaffPicker } from "./staff-picker";

/** Adds a stall or changes one: its name, who runs it and who sells there (0070 FR-009). */
export function StallDialog({
  unit,
  stall,
  canHaveOutside,
  onSaved,
  onClose,
}: {
  unit: string;
  stall?: CanteenStall;
  /** Stalls of outside sellers are open for this school (0070 BR-006). */
  canHaveOutside: boolean;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [cashiers, setCashiers] = useState(stall?.cashiers ?? []);
  const [outside, setOutside] = useState(stall?.outside ?? false);
  const [closing, close] = useState(false);
  const formOf = (name: string) => ({
    name,
    outside,
    cashierIds: cashiers.map(({ id }) => id),
  });
  return (
    <FormDialog<unknown>
      title={stall ? m.cnt_stall_change() : m.cnt_stall_new()}
      submit={m.cnt_stall_save()}
      send={(_, form) => {
        const saved = formOf(formText(form, "name"));
        return stall
          ? canteenApi.saveStall(unit, stall, { ...saved, archived: false })
          : canteenApi.addStall(unit, saved);
      }}
      onSaved={() => onSaved(m.cnt_stall_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.cnt_stall_name()} error={errors.name}>
            <Input
              name="name"
              required
              maxLength={100}
              pattern=".*\S.*"
              title={m.form_required()}
              placeholder={m.cnt_stall_example()}
              defaultValue={stall?.name}
            />
          </Field>
          {(canHaveOutside || outside) && (
            <Field label={m.cnt_stall_run_by()}>
              <ChoiceGroup
                value={outside ? "outside" : "school"}
                onValueChange={(next) => {
                  setOutside(next === "outside");
                  changed();
                }}
              >
                <ChoiceItem value="school">{m.cnt_stall_school()}</ChoiceItem>
                <ChoiceItem value="outside">{m.cnt_stall_outside()}</ChoiceItem>
              </ChoiceGroup>
            </Field>
          )}
          <StaffPicker
            unit={unit}
            label={m.cnt_cashiers()}
            hint={m.cnt_cashiers_hint()}
            picked={cashiers}
            onChange={(next) => {
              setCashiers(next);
              changed();
            }}
          />
          {stall && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => close(true)}
            >
              {m.cnt_stall_close()}
            </Button>
          )}
          {stall && closing && (
            <AskDialog
              title={m.cnt_stall_close_ask({ name: stall.name })}
              about={m.cnt_stall_close_about()}
              action={m.cnt_stall_close()}
              send={() =>
                canteenApi.saveStall(unit, stall, {
                  name: stall.name,
                  outside: stall.outside,
                  cashierIds: stall.cashiers.map(({ id }) => id),
                  archived: true,
                })
              }
              onDone={() => onSaved(m.cnt_stall_closed())}
              onClose={() => close(false)}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}
