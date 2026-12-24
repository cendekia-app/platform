import { Checkbox } from "@cendekia/ui/components/checkbox";
import { cn } from "@cendekia/ui/lib/utils";
import { useId } from "react";

type Option = { value: string; label: string };

/** Several choices at once, as tappable tiles in a grid. */
export function CheckList({
  label,
  options,
  value,
  onChange,
  error,
}: {
  label: string;
  options: Option[];
  value: readonly string[];
  onChange: (value: string[]) => void;
  error?: string;
}) {
  const id = useId();
  return (
    <fieldset
      className="flex min-w-0 flex-col gap-1.5"
      aria-describedby={error ? `${id}-error` : undefined}
    >
      <legend className="mb-1.5 text-sm font-medium">{label}</legend>
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
        {options.map((option) => {
          const picked = value.includes(option.value);
          return (
            <label
              key={option.value}
              className={cn(
                "flex min-h-11 cursor-pointer items-center gap-2.5 rounded-md bg-card px-3 py-2 text-sm shadow-control transition-shadow hover:shadow-control-hover",
                picked && "bg-primary-soft text-primary-ink shadow-selected",
              )}
            >
              <Checkbox
                checked={picked}
                onCheckedChange={(on) =>
                  onChange(
                    on === true
                      ? [...value, option.value]
                      : value.filter((item) => item !== option.value),
                  )
                }
              />
              <span className="min-w-0 wrap-break-word">{option.label}</span>
            </label>
          );
        })}
      </div>
      {error && (
        <p id={`${id}-error`} role="alert" className="text-sm text-destructive-ink">
          {error}
        </p>
      )}
    </fieldset>
  );
}
