import { cn } from "@cendekia/ui/lib/utils";

/** One of a few answers with one press; pressing it again takes it back, because an answer may stay open. */
export function TapChoice<T extends string>({
  label,
  of,
  options,
  value,
  onChange,
}: {
  label: string;
  /** Whom it is about, for a screen reader, where a page repeats the question; alone it reads as a field. */
  of?: string;
  options: readonly { value: T; label: string }[];
  value: T | undefined;
  onChange: (value: T | undefined) => void;
}) {
  return (
    <fieldset className="min-w-0">
      <legend
        className={cn("mb-1.5", of ? "text-xs text-muted-foreground" : "text-sm font-medium")}
      >
        {label}
        {of && <span className="sr-only"> {of}</span>}
      </legend>
      <div className="grid auto-cols-fr grid-flow-col gap-0.5 rounded-md bg-muted p-0.5 ring-hairline">
        {options.map((option) => {
          const picked = option.value === value;
          return (
            <button
              key={option.value}
              type="button"
              aria-pressed={picked}
              onClick={() => onChange(picked ? undefined : option.value)}
              className={cn(
                "min-h-8 rounded-sm px-1 text-sm font-medium text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:shadow-focus pointer-coarse:min-h-11",
                picked && "bg-primary-soft text-primary-ink shadow-control hover:text-primary-ink",
              )}
            >
              {option.label}
            </button>
          );
        })}
      </div>
    </fieldset>
  );
}
