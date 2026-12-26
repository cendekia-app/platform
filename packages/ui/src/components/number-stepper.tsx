import { MinusIcon, PlusIcon } from "@heroicons/react/20/solid";

import { cn } from "../lib/utils";

/**
 * Whole-number counter: minus, the number, plus, in one compact control for counts that move one at a time
 * (notes in a cash drawer, copies, seats). Anything but digits is ignored and the value is clamped to `[min, max]`.
 */
export function NumberStepper({
  value,
  onValueChange,
  label,
  min = 0,
  max,
  disabled,
  className,
}: {
  value: number;
  onValueChange: (value: number) => void;
  label: string;
  min?: number;
  max?: number;
  disabled?: boolean;
  className?: string;
}) {
  const clamp = (n: number) => Math.max(min, max === undefined ? n : Math.min(max, n));
  const stepClass =
    "grid size-7 pointer-coarse:size-11 shrink-0 place-items-center rounded-xs text-muted-foreground outline-none transition-colors enabled:hover:bg-subtle enabled:hover:text-foreground enabled:active:translate-y-px focus-visible:shadow-focus disabled:cursor-not-allowed disabled:opacity-40 [&_svg]:size-3.5";

  return (
    <fieldset
      aria-label={label}
      className={cn(
        "m-0 flex items-center rounded-sm border-0 bg-card p-0.5 shadow-control transition-shadow focus-within:shadow-focus",
        disabled
          ? "cursor-not-allowed bg-subtle opacity-60"
          : "not-focus-within:hover:shadow-control-hover",
        className,
      )}
    >
      <legend className="sr-only">{label}</legend>
      <button
        type="button"
        aria-label="Kurangi"
        disabled={disabled || value <= min}
        onClick={() => onValueChange(clamp(value - 1))}
        className={stepClass}
      >
        <MinusIcon />
      </button>
      <input
        inputMode="numeric"
        autoComplete="off"
        aria-label={label}
        disabled={disabled}
        value={value}
        onChange={(e) => onValueChange(clamp(Number(e.target.value.replace(/\D/g, "")) || 0))}
        onKeyDown={(e) => {
          if (e.key === "ArrowUp") {
            e.preventDefault();
            onValueChange(clamp(value + 1));
          }
          if (e.key === "ArrowDown") {
            e.preventDefault();
            onValueChange(clamp(value - 1));
          }
        }}
        className="w-9 bg-transparent text-center text-sm font-medium tabular outline-none disabled:cursor-not-allowed"
      />
      <button
        type="button"
        aria-label="Tambah"
        disabled={disabled || (max !== undefined && value >= max)}
        onClick={() => onValueChange(clamp(value + 1))}
        className={stepClass}
      >
        <PlusIcon />
      </button>
    </fieldset>
  );
}
