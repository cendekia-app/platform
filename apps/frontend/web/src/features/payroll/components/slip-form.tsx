import type { PayComponent, PayRun, PaySlip } from "@cendekia/api-client/payroll";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { NumberInput } from "@cendekia/ui/components/number-input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Select } from "@cendekia/ui/components/select";
import { TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { Check } from "~/components/forms/check";
import { FormSheet } from "~/components/forms/form-sheet";

import { payApi } from "../hooks/pay-api";
import { linesOf, newLine, slipForm, type LineDraft } from "../model/slip-draft";

/** Changes one slip of a draft: a holiday allowance, other lessons, or the last month somebody works. */
export function SlipForm({
  unit,
  run,
  slip,
  components,
  onSaved,
  onClose,
}: {
  unit: string;
  run: PayRun;
  slip: PaySlip;
  components: readonly PayComponent[];
  onSaved: (run: PayRun) => void;
  onClose: () => void;
}) {
  const [lines, setLines] = useState(() => linesOf(slip));
  const [final, setFinal] = useState(slip.final);
  const free = components.filter(
    ({ id, archived }) => !archived && lines.every(({ componentId }) => componentId !== id),
  );
  return (
    <FormSheet
      wide
      title={m.pay_edit_slip_of({ name: slip.name })}
      submit={m.pay_save()}
      send={() => payApi.saveSlip(unit, run, slip.staffId, slipForm(final, lines))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => {
        const edit = (next: LineDraft[]) => {
          changed();
          setLines(next);
        };
        return (
          <>
            <ul className="flex flex-col gap-4">
              {lines.map((line) => (
                <SlipLine
                  key={line.componentId}
                  line={line}
                  onChange={(next) =>
                    edit(lines.map((one) => (one.componentId === line.componentId ? next : one)))
                  }
                  onRemove={() =>
                    edit(lines.filter(({ componentId }) => componentId !== line.componentId))
                  }
                />
              ))}
            </ul>
            {free.length > 0 && (
              <Field label={m.pay_add_line()}>
                <Select
                  value=""
                  placeholder={m.pay_pick_component()}
                  options={free.map(({ id, name }) => ({ value: id, label: name }))}
                  onValueChange={(id) => {
                    const picked = free.find((one) => one.id === id);
                    if (picked) edit([...lines, newLine(picked)]);
                  }}
                />
              </Field>
            )}
            <Check
              label={m.pay_final()}
              checked={final}
              onChange={(next) => {
                changed();
                setFinal(next);
              }}
            />
          </>
        );
      }}
    </FormSheet>
  );
}

function SlipLine({
  line,
  onChange,
  onRemove,
}: {
  line: LineDraft;
  onChange: (line: LineDraft) => void;
  onRemove: () => void;
}) {
  const lesson = line.kind === "lesson";
  return (
    <li aria-label={line.name} className="flex flex-wrap items-end gap-2">
      {lesson && (
        <Field label={m.pay_lessons_of({ name: line.name })}>
          <NumberInput
            max={500}
            value={line.lessons}
            onValueChange={(lessons) => onChange({ ...line, lessons })}
          />
        </Field>
      )}
      <Field label={lesson ? m.pay_per_lesson() : line.name} className="min-w-40 flex-1">
        <RupiahInput
          value={line.amount}
          onValueChange={(amount) => onChange({ ...line, amount })}
        />
      </Field>
      {line.kind === "variable" && (
        <Segmented<"more" | "less">
          label={m.pay_direction_of({ name: line.name })}
          value={line.less ? "less" : "more"}
          onChange={(next) => onChange({ ...line, less: next === "less" })}
          options={[
            { value: "more", label: m.pay_more() },
            { value: "less", label: m.pay_less() },
          ]}
        />
      )}
      <Button
        variant="ghost"
        size="icon"
        aria-label={m.pay_remove_line({ name: line.name })}
        onClick={onRemove}
      >
        <TrashIcon aria-hidden />
      </Button>
    </li>
  );
}
