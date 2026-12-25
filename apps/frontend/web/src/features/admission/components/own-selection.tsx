import type { OwnApplication, OwnStep } from "@cendekia/api-client/admission";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { useState } from "react";
import { toast } from "sonner";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";

import { stepsApi } from "../hooks/steps-api";
import { waveName } from "../model/intake";
import { sessionTime, stepName } from "../model/steps";
import { PrintCard } from "./participant-card";

/** When the child is expected for each step. What came of a step is for the school to tell (0059 NFR-003). */
export function OwnSelection({
  code,
  own,
  onChanged,
}: {
  code: string;
  own: OwnApplication;
  onChanged: (next: OwnApplication) => void;
}) {
  const [picking, pick] = useState<OwnStep>();
  const { child, wave, number, steps } = own;
  return (
    <section className="flex min-w-0 flex-col gap-3">
      <div className="flex min-h-9 flex-wrap items-center justify-between gap-2">
        <div>
          <h2 className="text-md font-semibold">{m.adm_steps()}</h2>
          {number !== undefined && (
            <p className="text-sm text-muted-foreground">
              {m.apply_steps_number({ number: formatNumber(number) })}
            </p>
          )}
        </div>
        <PrintCard
          participant={
            number === undefined
              ? undefined
              : {
                  school: { name: own.schoolName, number: "", address: "" },
                  number,
                  name: child.name,
                  birthDate: child.birthDate,
                  wave: waveName(wave),
                  grade: wave.gradeLevel,
                  steps,
                }
          }
        />
      </div>
      <ul className="divide-y rounded-lg border text-sm">
        {steps.map((step) => {
          const { kind, session, settled, choices } = step;
          const choice = session ? m.apply_step_change() : m.apply_step_pick();
          return (
            <li key={kind} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3">
              <span className="min-w-0 flex-1 basis-52 wrap-anywhere">
                <span className="block font-medium">{stepName(kind)}</span>
                <span className="block text-muted-foreground">
                  {session
                    ? [sessionTime(session), session.place].join(", ")
                    : settled
                      ? undefined
                      : choices.length
                        ? m.apply_step_choose()
                        : m.apply_step_none()}
                </span>
              </span>
              {settled ? (
                <Badge tone="success">{m.apply_step_done()}</Badge>
              ) : (
                choices.length > 0 && (
                  <Button
                    variant={session ? "secondary" : "primary"}
                    aria-label={`${choice}: ${stepName(kind)}`}
                    onClick={() => pick(step)}
                  >
                    {choice}
                  </Button>
                )
              )}
            </li>
          );
        })}
      </ul>
      {picking && (
        <PickSession
          code={code}
          step={picking}
          onSaved={(next) => {
            pick(undefined);
            toast.success(m.apply_step_picked());
            onChanged(next);
          }}
          onClose={() => pick(undefined)}
        />
      )}
    </section>
  );
}

function PickSession({
  code,
  step: { kind, session, choices },
  onSaved,
  onClose,
}: {
  code: string;
  step: OwnStep;
  onSaved: (next: OwnApplication) => void;
  onClose: () => void;
}) {
  const [chosen, choose] = useState(session?.id ?? "");
  const step = stepName(kind);
  return (
    <FormDialog
      title={m.apply_step_pick_title({ step })}
      description={m.apply_step_pick_about()}
      submit={m.apply_step_pick()}
      send={async () => {
        if (!chosen) throw new FormError(m.apply_step_choose());
        return stepsApi.choose(code, kind, chosen);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <Field label={m.adm_session()}>
          <ChoiceGroup
            value={chosen}
            onValueChange={(id) => {
              changed();
              choose(id);
            }}
          >
            {/* A full session is no longer a choice, but the one the child has stays on the list. */}
            {[
              ...(session && !choices.some(({ id }) => id === session.id) ? [session] : []),
              ...choices,
            ].map((one) => (
              <ChoiceItem key={one.id} value={one.id}>
                <span className="block font-medium">{sessionTime(one)}</span>
                <span className="block text-muted-foreground">{one.place}</span>
              </ChoiceItem>
            ))}
          </ChoiceGroup>
        </Field>
      )}
    </FormDialog>
  );
}
