import { CalendarDaysIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { useState } from "react";

import { longDate } from "../lib/calendar";
import { cn } from "../lib/utils";
import { Calendar } from "./calendar";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";

/**
 * Date field: reads back "9 Desember 2026" and opens the calendar in a popover.
 * Value is ISO "YYYY-MM-DD"; empty string when cleared.
 */
export function DatePicker({
  value,
  onChange,
  label,
  placeholder = "Pilih tanggal",
  min,
  max,
  today,
  className,
  clearable,
  disabled,
  invalid,
  size,
}: {
  value: string;
  onChange: (date: string) => void;
  label: string;
  placeholder?: string;
  min?: string;
  max?: string;
  today: string;
  className?: string;
  clearable?: boolean;
  disabled?: boolean;
  invalid?: boolean;
  size?: "md" | "lg";
}) {
  const [open, setOpen] = useState(false);
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <div
        className={cn(
          "group relative flex h-9 items-center rounded-sm bg-card text-sm shadow-control transition-shadow focus-within:shadow-focus pointer-coarse:h-11",
          size === "lg" && "h-10",
          open && "shadow-focus",
          invalid
            ? "shadow-danger-ring focus-within:shadow-danger-ring"
            : !open && "not-focus-within:hover:shadow-control-hover",
          disabled && "cursor-not-allowed bg-subtle opacity-60",
          className,
        )}
      >
        <PopoverTrigger asChild>
          <button
            type="button"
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
              className={cn(
                "min-w-0 flex-1 truncate",
                value ? "text-foreground tabular" : "text-faint-foreground",
              )}
            >
              {value ? longDate(value) : placeholder}
            </span>
          </button>
        </PopoverTrigger>
        {clearable && value && !disabled && (
          <button
            type="button"
            aria-label={`Hapus ${label}`}
            onClick={() => onChange("")}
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
              onChange(d);
              setOpen(false);
            }}
          />
        </div>
      </PopoverContent>
    </Popover>
  );
}
