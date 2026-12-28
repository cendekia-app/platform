import type { CanteenStall } from "@cendekia/api-client/canteen";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Input } from "@cendekia/ui/components/input";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { canteenApi } from "../hooks/canteen-api";
import { linesFrom, type MenuLine, menuOf, newLine } from "../model/menu";

/** What a stall sells and for how much (0070 FR-009). A purchase keeps the price it was made at. */
export function MenuDialog({
  unit,
  stall,
  onSaved,
  onClose,
}: {
  unit: string;
  stall: CanteenStall;
  onSaved: () => void;
  onClose: () => void;
}) {
  const [lines, setLines] = useState(() => linesFrom(stall.menu));
  return (
    <FormDialog
      wide
      title={m.cnt_menu_of({ name: stall.name })}
      description={m.cnt_menu_about()}
      submit={m.cnt_menu_save()}
      send={async () => canteenApi.saveMenu(unit, stall, menuOf(lines))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => {
        const set = (next: MenuLine[]) => {
          setLines(next);
          changed();
        };
        return (
          <>
            <ul className="flex flex-col gap-3">
              {lines.map((line) => (
                <MenuRow
                  key={line.key}
                  line={line}
                  onChange={(next) => set(lines.map((one) => (one.key === next.key ? next : one)))}
                  onRemove={() => set(lines.filter(({ key }) => key !== line.key))}
                />
              ))}
            </ul>
            <Button
              className="self-start pointer-coarse:min-h-11"
              disabled={lines.length >= 200}
              onClick={() => set([...lines, newLine()])}
            >
              <PlusIcon aria-hidden />
              {m.cnt_menu_add()}
            </Button>
          </>
        );
      }}
    </FormDialog>
  );
}

function MenuRow({
  line,
  onChange,
  onRemove,
}: {
  line: MenuLine;
  onChange: (line: MenuLine) => void;
  onRemove: () => void;
}) {
  const { name, price, learning } = line;
  const called = name || m.cnt_menu_new();
  return (
    <li className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-2 sm:grid-cols-[minmax(0,1fr)_9rem_auto_auto]">
      <Input
        aria-label={m.cnt_item_name()}
        placeholder={m.cnt_item_example()}
        maxLength={60}
        value={name}
        onChange={(event) => onChange({ ...line, name: event.target.value })}
      />
      <RupiahInput
        aria-label={m.cnt_item_price({ name: called })}
        className="w-36"
        value={price}
        onValueChange={(next) => onChange({ ...line, price: Math.min(next, 10_000_000) })}
      />
      <label className="flex min-h-9 items-center gap-2 text-sm pointer-coarse:min-h-11">
        <Checkbox
          checked={learning}
          onCheckedChange={(next) => onChange({ ...line, learning: next === true })}
        />
        {m.pkt_learning()}
      </label>
      <Button
        size="icon"
        variant="ghost"
        className="justify-self-end pointer-coarse:size-11"
        aria-label={m.cnt_item_remove({ name: called })}
        onClick={onRemove}
      >
        <TrashIcon aria-hidden />
      </Button>
    </li>
  );
}
