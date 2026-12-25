import type { SelectionStep } from "@cendekia/api-client/admission";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Input } from "@cendekia/ui/components/input";
import { useId } from "react";

import { stepKinds, stepName, type StepKind } from "../model/steps";

/** What a child goes through before the decision, and how much each mark counts where a score decides (0059 FR-014). */
export function StepsField({
  steps,
  scored,
  untested,
  onChange,
}: {
  steps: readonly SelectionStep[];
  scored: boolean;
  /** The law keeps tests and marks away from this grade (0059 FR-015). */
  untested: boolean;
  onChange: (steps: SelectionStep[]) => void;
}) {
  const hint = useId();
  const toggle = (kind: StepKind, on: boolean) =>
    onChange(on ? [...steps, { kind }] : steps.filter((step) => step.kind !== kind));
  const weigh = (kind: StepKind, typed: string) => {
    const weight = Math.min(100, Number(typed.replace(/\D/g, "")));
    onChange(steps.map((step) => (step.kind === kind ? { kind, weight } : step)));
  };
  return (
    <fieldset className="flex min-w-0 flex-col gap-2" aria-describedby={hint}>
      <legend className="mb-1 text-sm font-medium">{m.adm_steps()}</legend>
      <p id={hint} className="text-sm text-muted-foreground">
        {scored ? m.adm_steps_weight_hint() : m.adm_steps_hint()}
      </p>
      <ul className="divide-y rounded-lg border text-sm">
        {stepKinds.map((kind) => {
          const forbidden = untested && kind === "written_test";
          const step = forbidden ? undefined : steps.find((one) => one.kind === kind);
          const name = stepName(kind);
          return (
            <li key={kind} className="flex min-h-12 items-center gap-3 px-4 py-1.5">
              <label className="flex min-h-9 min-w-0 flex-1 cursor-pointer items-center gap-3 has-disabled:cursor-not-allowed">
                <Checkbox
                  checked={!!step}
                  disabled={forbidden}
                  onCheckedChange={(on) => toggle(kind, on === true)}
                />
                <span className="min-w-0">
                  <span className="block font-medium">{name}</span>
                  {forbidden && (
                    <span className="block text-muted-foreground">{m.adm_steps_untested()}</span>
                  )}
                </span>
              </label>
              {step && scored && (
                <label className="flex shrink-0 items-center gap-2 text-muted-foreground">
                  <span aria-hidden>{m.adm_weight()}</span>
                  <Input
                    className="w-16 text-right"
                    aria-label={m.adm_weight_of({ step: name })}
                    inputMode="numeric"
                    maxLength={3}
                    value={step.weight || ""}
                    placeholder="0"
                    onChange={(event) => weigh(kind, event.target.value)}
                  />
                </label>
              )}
            </li>
          );
        })}
      </ul>
    </fieldset>
  );
}
