import type { MealPlan, MealService, Portions } from "@cendekia/api-client/meals";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import type { FormErrors } from "~/components/forms/form-sheet";
import { shortDay } from "~/lib/day-text";

export const slotText: Record<MealPlan["slot"], () => string> = {
  dawn: m.mls_dawn,
  breakfast: m.mls_breakfast,
  lunch: m.mls_lunch,
  snack: m.mls_snack,
  iftar: m.mls_iftar,
  dinner: m.mls_dinner,
};
export const sourceText = (plan: MealPlan) =>
  plan.source === "kitchen" ? m.mls_kitchen() : m.mls_mbg() + " / " + plan.supplier;
export const when = (plan: MealPlan) => slotText[plan.slot]() + " / " + shortDay(plan.day);
export const describe = (p: Portions) =>
  m.mls_portion_text({ regular: formatNumber(p.regular), special: formatNumber(p.special) });
export type Edit = {
  unit: string;
  service: MealService;
  done: (message: string) => void;
  close: () => void;
};
export function Counts({
  label,
  prefix,
  errors,
  initial,
  max,
  update,
}: {
  label: string;
  prefix: string;
  errors: FormErrors;
  initial?: Portions;
  max?: Portions;
  update?: (key: keyof Portions, n: number) => void;
}) {
  return (
    <fieldset className="grid grid-cols-2 gap-3">
      <legend className="mb-2 text-sm font-semibold">{label}</legend>
      {(["regular", "special"] as const).map((k) => (
        <Field
          key={k}
          label={k === "regular" ? m.mls_regular() : m.mls_special()}
          error={errors[prefix + k]}
        >
          <Input
            name={prefix + k}
            type="number"
            inputMode="numeric"
            min={0}
            max={max?.[k] ?? 100000}
            required
            defaultValue={initial?.[k]}
            onChange={(e) => update?.(k, Number(e.currentTarget.value))}
          />
        </Field>
      ))}
    </fieldset>
  );
}
export const portions = (form: FormData, prefix: string): Portions => ({
  regular: Number(form.get(prefix + "regular")),
  special: Number(form.get(prefix + "special")),
});
