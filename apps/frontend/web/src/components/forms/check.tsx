import { Checkbox } from "@cendekia/ui/components/checkbox";

/** One yes-or-no choice whose whole line can be tapped. */
export function Check({
  label,
  checked,
  onChange,
}: {
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}) {
  return (
    <label className="flex min-h-9 items-center gap-3 text-sm pointer-coarse:min-h-11">
      <Checkbox checked={checked} onCheckedChange={(value) => onChange(value === true)} />
      {label}
    </label>
  );
}
