import { formatIsoDate } from "@cendekia/i18n";
import { CalendarDaysIcon, XMarkIcon } from "@heroicons/react/20/solid";
import { type ComponentProps, useEffect, useId, useRef, useState } from "react";

import { longDate } from "../lib/calendar";
import { cn } from "../lib/utils";
import { Calendar } from "./calendar";
import { useFieldControl } from "./field";
import { Popover, PopoverContent, PopoverTrigger } from "./popover";

type DatePickerProps = {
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
};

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
}: DatePickerProps) {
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
  const readBack = useId();
  const control = useFieldControl({
    "aria-describedby": value && !label ? readBack : undefined,
    "aria-invalid": invalid || undefined,
  });
  return (
    <Popover open={open} onOpenChange={setOpen}>
      <div
        className={cn(frame({ open, invalid: control["aria-invalid"], disabled, size }), className)}
      >
        <PopoverTrigger asChild>
          <button
            ref={trigger}
            type="button"
            {...control}
            aria-label={label && [label, value ? longDate(value) : placeholder].join(": ")}
            aria-haspopup="dialog"
            disabled={disabled}
            className="flex h-full min-w-0 flex-1 items-center gap-2 px-3 text-left outline-none disabled:cursor-not-allowed"
          >
            <Face id={readBack} value={value} placeholder={placeholder} open={open} />
          </button>
        </PopoverTrigger>
        {name && (
          <FormTwin
            name={name}
            value={value}
            onChange={(event) => pick(event.target.value)}
            required={required}
            min={min}
            max={max}
            disabled={disabled}
            defaultValue={defaultValue}
            onReset={setOwn}
            // The browser focuses the control it refuses; the person needs the one they can see.
            onFocus={() => trigger.current?.focus()}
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

type Frame = Pick<DatePickerProps, "disabled" | "size"> & {
  open: boolean;
  invalid: ReturnType<typeof useFieldControl>["aria-invalid"];
};
const frame = ({ open, invalid, disabled, size }: Frame) =>
  cn(
    "group relative flex h-9 items-center rounded-sm bg-card text-sm shadow-control transition-shadow focus-within:shadow-focus pointer-coarse:h-11",
    size === "lg" && "h-10",
    open && "shadow-focus",
    invalid
      ? "shadow-danger-ring focus-within:shadow-danger-ring"
      : !open && "not-focus-within:hover:shadow-control-hover",
    disabled && "cursor-not-allowed bg-subtle opacity-60",
  );

function Face({
  id,
  value,
  placeholder,
  open,
}: {
  id: string;
  value: string;
  placeholder: string;
  open: boolean;
}) {
  return (
    <>
      <CalendarDaysIcon
        className={cn(
          "size-4 shrink-0 transition-colors",
          open ? "text-primary" : "text-faint-foreground",
        )}
        aria-hidden
      />
      <span
        id={id}
        className={cn(
          "min-w-0 flex-1 truncate",
          value ? "text-foreground tabular" : "text-faint-foreground",
        )}
      >
        {value ? longDate(value) : placeholder}
      </span>
    </>
  );
}

/** The date as the form knows it: a native input that is sent, checked and reset, but never shown. */
function FormTwin({
  value,
  defaultValue,
  onReset,
  ...props
}: Omit<ComponentProps<"input">, "value" | "defaultValue" | "onReset"> & {
  value: string;
  defaultValue: string;
  onReset: (value: string) => void;
}) {
  const twin = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const form = twin.current?.form;
    const reset = () => onReset(defaultValue);
    form?.addEventListener("reset", reset);
    return () => form?.removeEventListener("reset", reset);
  }, [defaultValue, onReset]);
  return (
    <input
      {...props}
      ref={twin}
      type="date"
      value={value}
      tabIndex={-1}
      aria-hidden="true"
      className="pointer-events-none absolute size-px opacity-0"
    />
  );
}
