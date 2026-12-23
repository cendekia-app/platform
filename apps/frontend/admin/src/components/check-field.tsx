import { Checkbox } from "@cendekia/ui/components/checkbox";
import { type ReactNode, useId } from "react";

/** A yes or no beside its sentence; `error` shows under it when a required one was left empty. */
export function CheckField({
  name,
  label,
  error,
  ...props
}: {
  name: string;
  label: ReactNode;
  error?: string;
  required?: boolean;
  value?: string;
  defaultChecked?: boolean;
  checked?: boolean;
  onCheckedChange?: (checked: boolean) => void;
}) {
  const id = useId();
  return (
    <div className="flex flex-col gap-1">
      <label className="flex min-h-9 items-center gap-3 text-sm pointer-coarse:min-h-11">
        <Checkbox
          name={name}
          {...props}
          onCheckedChange={(state) => props.onCheckedChange?.(state === true)}
          aria-invalid={!!error}
          aria-describedby={error ? id : undefined}
        />
        {label}
      </label>
      {error && (
        <p id={id} role="alert" className="text-sm text-destructive-ink">
          {error}
        </p>
      )}
    </div>
  );
}
