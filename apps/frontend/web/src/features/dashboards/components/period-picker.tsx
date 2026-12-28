import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Calendar } from "@cendekia/ui/components/calendar";
import { Popover, PopoverContent, PopoverTrigger } from "@cendekia/ui/components/popover";
import { Switch } from "@cendekia/ui/components/switch";
import { longDate } from "@cendekia/ui/lib/calendar";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon, ChevronDownIcon } from "@heroicons/react/20/solid";
import { CalendarDaysIcon } from "@heroicons/react/24/outline";
import { useId, useState } from "react";

import { setPeriod, usePeriod } from "../hooks/use-period";
import { type PeriodKey, PERIODS, periodLabel, pickRangeDay } from "../model/period";
import { MAX_CUSTOM_PERIOD_DAYS, validateCustomRange } from "../model/period-range";

function CustomRange({
  today,
  onApply,
}: {
  today: string;
  onApply: (from: string, to: string) => void;
}) {
  const period = usePeriod();
  const [range, setRange] = useState({ from: period.from ?? "", to: period.to ?? "" });
  const { from, to } = range;
  const validation = validateCustomRange(from, to, today);
  const errorId = useId();
  const message =
    validation.error === "too-long"
      ? m.period_custom_too_long({ max: MAX_CUSTOM_PERIOD_DAYS })
      : validation.error === "invalid"
        ? m.period_custom_invalid()
        : null;
  return (
    <fieldset
      className="mt-1.5 flex min-w-0 flex-col gap-2 rounded-lg bg-subtle p-2.5"
      aria-invalid={message ? true : undefined}
      aria-describedby={message ? errorId : undefined}
    >
      <legend className="sr-only">{m.period_custom()}</legend>
      <Calendar
        range
        value={from || undefined}
        end={to || undefined}
        today={today}
        max={today}
        fitWidth
        className="mx-auto max-sm:-mx-2 max-sm:w-auto max-sm:max-w-none"
        onSelect={(d) => setRange(pickRangeDay(from, to, d))}
      />
      <div className="text-center text-xs text-muted-foreground tabular">
        {from ? `${longDate(from)} – ${to ? longDate(to) : "…"}` : m.period_pick_start()}
      </div>
      {message && (
        <p id={errorId} role="alert" className="text-sm text-destructive-ink">
          {message}
        </p>
      )}
      <Button
        variant="primary"
        size="sm"
        disabled={validation.error !== null}
        onClick={() => {
          if (validation.error === null) onApply(validation.current.from, validation.current.to);
        }}
      >
        <CheckIcon />
        {m.period_apply()}
      </Button>
    </fieldset>
  );
}

/**
 * School attendance trend selector: presets, a custom range, and an option to compare with the previous range.
 */
export function PeriodPicker({ today }: { today: string }) {
  const period = usePeriod();
  const [open, setOpen] = useState(false);
  const [custom, setCustom] = useState(period.key === "custom");
  const label = periodLabel(period);
  const changeOpen = (nextOpen: boolean) => {
    // The date draft is discarded on close. Reopen in the applied period's mode.
    if (nextOpen) setCustom(period.key === "custom");
    setOpen(nextOpen);
  };
  const pick = (key: PeriodKey) => {
    setCustom(key === "custom");
    if (key === "custom") return;
    setPeriod({ key, compare: period.compare });
    setOpen(false);
  };
  return (
    <Popover open={open} onOpenChange={changeOpen}>
      <PopoverTrigger asChild>
        <Button
          aria-label={m.period_button({ period: label })}
          wrap
          className="justify-start text-start"
        >
          <CalendarDaysIcon aria-hidden />
          <span className="min-w-0">
            <span className="block text-xs text-muted-foreground">{m.period_title()}</span>
            <span className="block text-sm">{label}</span>
          </span>
          <ChevronDownIcon className="-mr-1 text-faint-foreground" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-80 overscroll-contain p-0">
        <div className="p-1.5">
          <ul aria-label={m.period_title()} className="flex flex-col">
            {PERIODS.map((p) => {
              const on = custom ? p.key === "custom" : period.key === p.key;
              return (
                <li key={p.key}>
                  <button
                    type="button"
                    aria-pressed={on}
                    onClick={() => pick(p.key)}
                    className={cn(
                      "flex h-9 w-full items-center gap-2 rounded-md px-2.5 text-left text-sm transition-colors outline-none focus-visible:shadow-focus",
                      on ? "bg-primary-soft text-primary-ink" : "hover:bg-subtle",
                    )}
                  >
                    <span className="flex-1">{p.label()}</span>
                    {on && <CheckIcon aria-hidden className="size-4" />}
                  </button>
                </li>
              );
            })}
          </ul>
          {custom && (
            <CustomRange
              today={today}
              onApply={(from, to) => {
                setPeriod({ key: "custom", from, to, compare: period.compare });
                setOpen(false);
              }}
            />
          )}
          <div className="mt-1.5 flex min-h-10 items-center justify-between gap-3 border-t border-border px-2.5 pt-1.5 text-sm">
            <span>{m.period_compare()}</span>
            <Switch
              checked={period.compare}
              onCheckedChange={(compare) => setPeriod({ ...period, compare })}
              aria-label={m.period_compare()}
            />
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
