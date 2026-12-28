import type { MealGroup } from "@cendekia/api-client/meals";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";

import { FormDialog } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { meals } from "../api/services";
import { allowance, total } from "../model/portions";
import { Counts, describe, type Edit, portions, when } from "./fields";

export function HandOver({ unit, service, group, close, done }: Edit & { group: MealGroup }) {
  const { planned, max } = allowance(service, group);
  const label = group.served ? m.mls_correct() : m.mls_give();
  return (
    <FormDialog
      title={label}
      submit={label}
      onClose={close}
      onSaved={() => done(m.mls_handed())}
      send={(key, f) =>
        meals(unit).change(service, key, {
          kind: "distribute",
          body: { group: group.group, served: portions(f, "serve"), checked: f.has("confirm") },
        })
      }
    >
      {(errors, changed) => (
        <>
          <strong className="wrap-anywhere">{group.name}</strong>
          <p>
            {m.mls_plan()} / {describe(planned)}
          </p>
          {total(max) < total(planned) && <p role="alert">{m.mls_shortage()}</p>}
          <Counts
            label={m.mls_served()}
            prefix="serve"
            initial={group.served ?? max}
            max={max}
            errors={errors}
          />
          <p className="text-sm text-muted-foreground">{m.mls_zero()}</p>
          <label className="flex min-h-11 items-center gap-3 text-sm">
            <Checkbox name="confirm" required onCheckedChange={changed} />
            {m.mls_verify()}
          </label>
          {errors.confirm && (
            <p role="alert" className="text-sm text-destructive-ink">
              {errors.confirm}
            </p>
          )}
        </>
      )}
    </FormDialog>
  );
}

export function Close({ unit, service, close, done, kind }: Edit & { kind: "cancel" | "finish" }) {
  const finish = kind === "finish";
  const label = finish ? m.mls_finish() : m.mls_cancel();
  return (
    <FormDialog
      title={label}
      submit={label}
      onClose={close}
      onSaved={() => done(finish ? m.mls_finished() : m.mls_cancelled_done())}
      send={(key, f) =>
        meals(unit).change(
          service,
          key,
          finish
            ? {
                kind: "finish",
                body: { returns: formText(f, "returns"), followUp: formText(f, "followUp") },
              }
            : { kind: "cancel", body: { reason: formText(f, "reason") } },
        )
      }
    >
      {(errors) => (
        <>
          <strong>{when(service.plan)}</strong>
          <p className="wrap-anywhere">{service.plan.menu}</p>
          {finish ? (
            <>
              <p>{m.mls_finish_hint()}</p>
              <Field label={m.mls_returns()} error={errors.returns}>
                <Input name="returns" required maxLength={240} />
              </Field>
              <Field label={m.mls_follow()} hint={m.mls_privacy()} error={errors.followUp}>
                <Input name="followUp" required maxLength={400} />
              </Field>
            </>
          ) : (
            <Field label={m.mls_reason()} error={errors.reason}>
              <Input name="reason" required maxLength={240} />
            </Field>
          )}
        </>
      )}
    </FormDialog>
  );
}
