import type { CoopYear } from "@cendekia/api-client/coop";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { coopApi } from "../hooks/coop-api";
import {
  firstLines,
  linesFrom,
  newFund,
  type PartLine,
  partsOf,
  percentText,
  permilleOf,
  sumOf,
} from "../model/division";

/** The parts the members' meeting decided, with what each comes to while it is typed (0071 UX-004). */
export function DivisionDialog({
  unit,
  year,
  result: { result, profit },
  onSaved,
  onClose,
}: {
  unit: string;
  year: number;
  result: CoopYear;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const [lines, setLines] = useState(() => (profit ? linesFrom(profit.parts) : firstLines()));
  const sum = sumOf(lines);
  return (
    <FormDialog
      title={m.cps_divide_of({ year: String(year) })}
      description={m.cps_divide_about({ amount: formatRupiah(result) })}
      submit={m.cps_divide_save()}
      send={async () => coopApi.prepare(unit, year, { parts: partsOf(lines) })}
      onSaved={() => onSaved(m.cps_divided())}
      onClose={onClose}
    >
      {(_, changed) => {
        const set = (next: PartLine[]) => {
          setLines(next);
          changed();
        };
        const change = (line: PartLine) =>
          set(lines.map((one) => (one.key === line.key ? line : one)));
        return (
          <>
            <ul className="flex flex-col gap-3">
              {lines.map((line, index) => (
                <Part
                  key={line.key}
                  line={line}
                  place={index + 1}
                  amount={Math.floor((result * (permilleOf(line.percent) ?? 0)) / 1000)}
                  onChange={change}
                  onRemove={() => set(lines.filter(({ key }) => key !== line.key))}
                />
              ))}
            </ul>
            <Button
              className="self-start pointer-coarse:min-h-11"
              disabled={lines.length >= 12}
              onClick={() => set([...lines, newFund()])}
            >
              <PlusIcon aria-hidden />
              {m.cps_part_add()}
            </Button>
            <p
              aria-live="polite"
              className="flex items-baseline justify-between gap-3 border-t pt-4 text-sm"
            >
              <span className="text-muted-foreground">{m.cps_part_total()}</span>
              <span className="text-lg font-semibold tabular">
                {m.cps_percent({ percent: percentText(sum) })}
              </span>
            </p>
          </>
        );
      }}
    </FormDialog>
  );
}

const hints = {
  savings: m.cps_part_savings_hint,
  purchases: m.cps_part_purchases_hint,
  fund: undefined,
} as const;

function Part({
  line,
  place,
  amount,
  onChange,
  onRemove,
}: {
  line: PartLine;
  place: number;
  /** What the part comes to, before the last rupiah is settled. */
  amount: number;
  onChange: (line: PartLine) => void;
  onRemove: () => void;
}) {
  const { kind, name, percent } = line;
  const called = name || m.cps_part_number({ count: String(place) });
  const hint = hints[kind];
  return (
    <li className="grid grid-cols-[minmax(0,1fr)_5.5rem_auto] items-start gap-x-2 gap-y-1">
      <Input
        aria-label={m.cps_part_name({ count: String(place) })}
        maxLength={60}
        value={name}
        onChange={(event) => onChange({ ...line, name: event.target.value })}
      />
      <div className="relative">
        <Input
          inputMode="decimal"
          autoComplete="off"
          aria-label={m.cps_part_percent({ name: called })}
          className="pr-8 text-right tabular"
          maxLength={5}
          value={percent}
          onChange={(event) => onChange({ ...line, percent: event.target.value })}
        />
        <span
          aria-hidden
          className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted-foreground"
        >
          %
        </span>
      </div>
      <Button
        size="icon"
        variant="ghost"
        className="pointer-coarse:size-11"
        aria-label={m.cnt_item_remove({ name: called })}
        onClick={onRemove}
      >
        <TrashIcon aria-hidden />
      </Button>
      <span className="text-sm text-muted-foreground">{hint?.()}</span>
      <span className="col-span-2 pr-11 text-right text-sm text-muted-foreground tabular">
        {amount > 0 && formatRupiah(amount)}
      </span>
    </li>
  );
}
