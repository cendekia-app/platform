import type { MealReceipt } from "@cendekia/api-client/meals";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { useState } from "react";

import { StepDialog } from "~/components/forms/step-dialog";
import { formText } from "~/lib/form-text";

import { meals } from "../api/services";
import { statement, subtract, total, zero } from "../model/portions";
import { Counts, describe, type Edit, portions, sourceText, when } from "./fields";

export function Receipt({ unit, service, done, close }: Edit) {
  const { plan } = service;
  const planned = statement(service).planned;
  const [arrived, setArrived] = useState(zero),
    [rejected, setRejected] = useState(zero),
    [decision, choose] = useState("");
  const accepted = subtract(arrived, rejected);
  const entry = (f: FormData): MealReceipt => ({
    arrived: portions(f, "in"),
    rejected: portions(f, "out"),
    check: decision === "pass" ? "pass" : "stop",
    time: formText(f, "time"),
    reference: formText(f, "reference"),
    packaging: formText(f, "packaging"),
    notes: formText(f, "notes"),
  });
  return (
    <StepDialog
      title={m.mls_receive()}
      submit={m.mls_receipt()}
      onClose={close}
      onSaved={() => done(m.mls_checked())}
      send={(key, f) => meals(unit).change(service, key, { kind: "receive", body: entry(f) })}
      steps={[
        {
          key: "counts",
          label: m.mls_portion(),
          missing: () =>
            accepted.regular < 0 || accepted.special < 0 ? m.mls_field_return() : undefined,
          fields: (errors) => (
            <>
              <strong className="wrap-anywhere">{sourceText(plan)}</strong>
              <p>
                {m.mls_plan()} / {describe(planned)}
              </p>
              <Counts
                label={m.mls_arrived()}
                prefix="in"
                errors={errors}
                update={(key, n) => setArrived((p) => ({ ...p, [key]: n }))}
              />
              <Counts
                label={m.mls_rejected()}
                prefix="out"
                errors={errors}
                initial={zero}
                max={arrived}
                update={(key, n) => setRejected((p) => ({ ...p, [key]: n }))}
              />
              <p className="text-sm text-muted-foreground">{m.mls_reject_hint()}</p>
            </>
          ),
        },
        {
          key: "check",
          label: m.mls_check(),
          missing: () =>
            !decision
              ? m.mls_decision()
              : decision === "pass" && !total(accepted)
                ? m.mls_no_accepted()
                : undefined,
          fields: (errors, change) => (
            <>
              <Field label={m.mls_at()} error={errors.time}>
                <Input type="time" name="time" required />
              </Field>
              {plan.source === "mbg" && (
                <Field label={m.mls_note()} error={errors.reference}>
                  <Input name="reference" maxLength={100} required />
                </Field>
              )}
              <Field label={m.mls_condition()} error={errors.packaging}>
                <Input name="packaging" maxLength={120} required />
              </Field>
              <Field label={m.mls_notes()} hint={m.mls_notes_hint()} error={errors.notes}>
                <Input name="notes" maxLength={400} required />
              </Field>
              <Field label={m.mls_decision()} error={errors.decision}>
                <ChoiceGroup
                  name="decision"
                  required
                  value={decision}
                  onValueChange={(v) => {
                    choose(v);
                    change();
                  }}
                >
                  <ChoiceItem value="pass">{m.mls_pass()}</ChoiceItem>
                  <ChoiceItem value="stop">{m.mls_stop()}</ChoiceItem>
                </ChoiceGroup>
              </Field>
            </>
          ),
        },
      ]}
      review={(form) => {
        const r = entry(form);
        return [
          {
            label: m.mls_decision(),
            value: <strong>{r.check === "pass" ? m.mls_pass() : m.mls_stop()}</strong>,
          },
          { label: m.mls_title(), value: when(plan) },
          { label: m.mls_source(), value: sourceText(plan) },
          { label: m.mls_arrived(), value: describe(r.arrived) },
          { label: m.mls_rejected(), value: describe(r.rejected) },
          ...(r.check === "pass" ? [{ label: m.mls_ready(), value: describe(accepted) }] : []),
          { label: m.mls_at(), value: r.time.replace(":", ".") },
          ...(r.reference ? [{ label: m.mls_note(), value: r.reference }] : []),
          { label: m.mls_condition(), value: r.packaging },
          { label: m.mls_notes(), value: r.notes },
          { label: m.mls_check(), value: m.mls_confirm() },
        ];
      }}
    />
  );
}
