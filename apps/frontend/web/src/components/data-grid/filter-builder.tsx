import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Select } from "@cendekia/ui/components/select";
import { FilterChip } from "@cendekia/ui/components/toolbar";
import { cn } from "@cendekia/ui/lib/utils";
import { FunnelIcon } from "@heroicons/react/20/solid";
import { type Ref, useRef, useState } from "react";

import { describeRule, type FilterField, type FilterRule } from "./data-grid-model";

type Draft = Record<string, { a: string; b: string }>;
const ALL = "__all";

/** One draft value pair per field, read back from the rules already on. */
function toDraft(fields: FilterField[], rules: FilterRule[]): Draft {
  return Object.fromEntries(
    fields.map((f) => {
      const r = rules.find((x) => x.field === f.id);
      return [f.id, { a: r?.value ?? "", b: r?.value2 ?? "" }];
    }),
  );
}

/** Each filled field becomes one rule: a choice must match, text must appear, numbers and dates are a range. */
function toRules(fields: FilterField[], draft: Draft): FilterRule[] {
  return fields.flatMap((f): FilterRule[] => {
    const { a, b } = draft[f.id] ?? { a: "", b: "" };
    if (!a && !b) return [];
    if (f.kind === "option") return [{ id: f.id, field: f.id, op: "is", value: a }];
    if (f.kind === "text") return [{ id: f.id, field: f.id, op: "contains", value: a }];
    return [{ id: f.id, field: f.id, op: "between", value: a, value2: b }];
  });
}

function RangeField({
  field,
  value,
  onChange,
}: {
  field: FilterField;
  value: Draft[string];
  onChange: (patch: Partial<Draft[string]>) => void;
}) {
  const date = field.kind === "date";
  const type = date ? "date" : "number";
  const inputClass = date ? "@max-[13rem]:px-1.5" : undefined;
  return (
    <fieldset className="min-w-0">
      <legend className="mb-1.5 text-sm font-medium text-foreground">{field.label}</legend>
      <div
        className={cn("grid gap-2", date ? "grid-cols-1 @min-[22rem]:grid-cols-2" : "grid-cols-2")}
      >
        <Input
          aria-label={m.kit_filter_from_of({ field: field.label })}
          type={type}
          value={value.a}
          placeholder={m.kit_filter_from()}
          className={inputClass}
          onChange={(e) => onChange({ a: e.target.value })}
        />
        <Input
          aria-label={m.kit_filter_to_of({ field: field.label })}
          type={type}
          value={value.b}
          placeholder={m.kit_filter_to()}
          className={inputClass}
          onChange={(e) => onChange({ b: e.target.value })}
        />
      </div>
    </fieldset>
  );
}

/**
 * The compact filter panel stacks one control below each field label and applies all filled fields with one button.
 * An active filter appears beside the button as a chip that clears with one tap.
 */
export function FilterBuilder({
  fields,
  rules,
  onChange,
}: {
  fields: FilterField[];
  rules: FilterRule[];
  onChange: (rules: FilterRule[]) => void;
}) {
  const hasDates = fields.some((field) => field.kind === "date");
  const trigger = useRef<HTMLButtonElement>(null);
  const [open, setOpen] = useState(false);
  const [draft, setDraft] = useState<Draft>({});
  const active = rules.filter((r) => r.value !== "" || r.value2);
  const set = (id: string, patch: Partial<Draft[string]>) =>
    setDraft((d) => ({ ...d, [id]: { a: "", b: "", ...d[id], ...patch } }));
  const apply = () => {
    onChange(toRules(fields, draft));
    setOpen(false);
  };

  return (
    <>
      <Popover
        open={open}
        onOpenChange={(o) => {
          setOpen(o);
          if (o) setDraft(toDraft(fields, rules));
        }}
      >
        <FilterTrigger ref={trigger} count={active.length} />
        <PopoverContent
          align="end"
          className={cn(
            "w-80 max-w-(--radix-popover-content-available-width)",
            hasDates && "@container w-96 p-0",
          )}
        >
          <form
            onSubmit={(e) => {
              e.preventDefault();
              apply();
            }}
          >
            <div className="flex max-h-96 flex-col gap-4 overflow-y-auto p-4 @max-[13rem]:px-1.5">
              {fields.map((f) => {
                const v = draft[f.id] ?? { a: "", b: "" };
                if (f.kind === "date" || f.kind === "number")
                  return (
                    <RangeField
                      key={f.id}
                      field={f}
                      value={v}
                      onChange={(patch) => set(f.id, patch)}
                    />
                  );
                return (
                  <label key={f.id} className="flex flex-col gap-1.5">
                    <span className="text-sm font-medium text-foreground">{f.label}</span>
                    {f.kind === "option" ? (
                      <Select
                        aria-label={f.label}
                        value={v.a || ALL}
                        onValueChange={(x) => set(f.id, { a: x === ALL ? "" : x })}
                        options={[{ value: ALL, label: m.kit_filter_any() }, ...(f.options ?? [])]}
                      />
                    ) : (
                      <Input
                        aria-label={f.label}
                        value={v.a}
                        placeholder={m.kit_filter_contains()}
                        onChange={(e) => set(f.id, { a: e.target.value })}
                      />
                    )}
                  </label>
                );
              })}
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2 border-t px-4 py-3">
              <Button
                variant="ghost"
                onClick={() => {
                  setDraft(toDraft(fields, []));
                  onChange([]);
                  setOpen(false);
                }}
              >
                {m.kit_filter_reset()}
              </Button>
              <Button type="submit" variant="primary">
                {m.kit_filter_apply()}
              </Button>
            </div>
          </form>
        </PopoverContent>
      </Popover>
      {active.map((r) => {
        const f = fields.find((x) => x.id === r.field);
        if (!f) return null;
        return (
          <FilterChip
            key={r.id}
            label={f.label}
            value={describeRule(r, f)}
            onClear={(event) => {
              onChange(rules.filter((x) => x.id !== r.id));
              // The chip disappears. Restore keyboard and assistive-tech focus, not pointer focus.
              if (event.detail === 0) trigger.current?.focus();
            }}
          />
        );
      })}
    </>
  );
}

function FilterTrigger({ count, ref }: { count: number; ref: Ref<HTMLButtonElement> }) {
  return (
    <PopoverTrigger asChild>
      <Button ref={ref} className="@max-xs:aria-pressed:px-2" aria-pressed={count > 0 || undefined}>
        <FunnelIcon />
        {m.kit_filter()}
        {count > 0 && <span className="tabular">· {count}</span>}
      </Button>
    </PopoverTrigger>
  );
}
