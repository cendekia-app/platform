import { formatIsoDate } from "@cendekia/i18n";
import { CalendarDaysIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { useEffect, useId, useRef, useState } from "react";

import { longDate } from "../lib/calendar";
import { cn } from "../lib/utils";
import { Calendar } from "./calendar";
import { useFieldControl } from "./field";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";

/**
 * Date field: reads back "9 Desember 2026" and opens the calendar in a popover.
 * Value is ISO "YYYY-MM-DD"; empty string when cleared. Inside a Field it takes its label, hint and error from there.
 * With a `name` it takes part in its form like an Input: it is sent, checked (`required`, `min`, `max`) and reset.
 */
export function DatePicker({
  value: controlled,
  defaultValue = "",
  onChange,
  name,
  required,
  label,
  placeholder = "Pilih tanggal",
  min,
  max,
  today: given,
  className,
  clearable,
  disabled,
  invalid,
  size,
}: {
  value?: string;
  defaultValue?: string;
  onChange?: (date: string) => void;
  name?: string;
  required?: boolean;
  /** The field's name; leave it out inside a Field. */
  label?: string;
  placeholder?: string;
  min?: string;
  max?: string;
  today?: string;
  className?: string;
  clearable?: boolean;
  disabled?: boolean;
  invalid?: boolean;
  size?: "md" | "lg";
}) {
  const [now] = useState(() => formatIsoDate(new Date()));
  const today = given ?? now;
  const [open, setOpen] = useState(false);
  const [own, setOwn] = useState(defaultValue);
  const value = controlled ?? own;
  const pick = (date: string) => {
    setOwn(date);
    onChange?.(date);
  };
  const trigger = useRef<HTMLButtonElement>(null);
  const twin = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const form = twin.current?.form;
    const reset = () => setOwn(defaultValue);
    form?.addEventListener("reset", reset);
    return () => form?.removeEventListener("reset", reset);
  }, [defaultValue]);
  const readBack = useId();
  const control = useFieldControl({
    "aria-describedby": value ? readBack : undefined,
    "aria-invalid": invalid || undefined,
  });
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <div
        className={cn(
          "group relative flex h-9 items-center rounded-sm bg-card text-sm shadow-control transition-shadow focus-within:shadow-focus pointer-coarse:h-11",
          size === "lg" && "h-10",
          open && "shadow-focus",
          control["aria-invalid"]
            ? "shadow-danger-ring focus-within:shadow-danger-ring"
            : !open && "not-focus-within:hover:shadow-control-hover",
          disabled && "cursor-not-allowed bg-subtle opacity-60",
          className,
        )}
      >
        <PopoverTrigger asChild>
          <button
            ref={trigger}
            type="button"
            {...control}
            aria-label={label}
            aria-haspopup="dialog"
            disabled={disabled}
            className="flex h-full min-w-0 flex-1 items-center gap-2 px-3 text-left outline-none disabled:cursor-not-allowed"
          >
            <CalendarDaysIcon
              className={cn(
                "size-4 shrink-0 transition-colors",
                open ? "text-primary" : "text-faint-foreground",
              )}
              aria-hidden
            />
            <span
              id={readBack}
              className={cn(
                "min-w-0 flex-1 truncate",
                value ? "text-foreground tabular" : "text-faint-foreground",
              )}
            >
              {value ? longDate(value) : placeholder}
            </span>
          </button>
        </PopoverTrigger>
        {name && (
          <input
            ref={twin}
            type="date"
            name={name}
            value={value}
            onChange={(event) => pick(event.target.value)}
            required={required}
            min={min}
            max={max}
            disabled={disabled}
            tabIndex={-1}
            // The browser focuses the control it refuses; the person needs the one they can see.
            onFocus={() => trigger.current?.focus()}
            aria-hidden="true"
            className="pointer-events-none absolute size-px opacity-0"
          />
        )}
        {clearable && value && !disabled && (
          <button
            type="button"
            aria-label={["Hapus", label].filter(Boolean).join(" ")}
            onClick={() => pick("")}
            className="mr-2 grid size-6 place-items-center rounded-xs text-faint-foreground transition-colors outline-none hover:bg-muted hover:text-foreground focus-visible:shadow-focus [&_svg]:size-3.5"
          >
            <XMarkIcon />
          </button>
        )}
      </div>
      <PopoverContent align="start">
        <div className="p-3">
          <Calendar
            value={value || undefined}
            today={today}
            min={min}
            max={max}
            onSelect={(d) => {
              pick(d);
              setOpen(false);
            }}
          />
        </div>
      </PopoverContent>
    </Popover>
  );
}
