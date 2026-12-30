import type { Criterion } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage, FormError } from "~/api/errors";
import { rubricsQuery } from "~/api/rubrics";
import { ListState } from "~/components/directory/directory-card";
import { FormDialog } from "~/components/forms/form-sheet";
import { rubricMost } from "~/lib/rubric";

export type RubricTarget = {
  value: string;
  label: string;
  /** The highest score of the work. A rubric must add up to it. */
  worth: number;
  criteria?: readonly Criterion[];
};

const none = "none";

/** Puts a rubric on one piece of work, or takes it off. The work keeps its own copy of the wording. */
export function RubricPickDialog<T>({
  unit,
  targets,
  send,
  onSaved,
  onClose,
}: {
  unit: string;
  targets: readonly RubricTarget[];
  /** Without a rubric the one on the work is taken off. */
  send: (target: string, rubricId: string | undefined) => Promise<T>;
  onSaved: (saved: T) => void;
  onClose: () => void;
}) {
  const rubrics = useQuery(rubricsQuery(unit));
  const [picked, pickTarget] = useState(targets[0]?.value ?? "");
  const [rubric, pickRubric] = useState("");
  const target = targets.find(({ value }) => value === picked);
  const fitting = (rubrics.data ?? []).filter((r) => !r.retired && r.most === target?.worth);
  return (
    <FormDialog
      title={m.rub_attach()}
      description={m.rub_attach_about()}
      submit={m.rub_attach_save()}
      send={() => {
        if (!target || !rubric) return Promise.reject(new FormError(m.rub_choose()));
        return send(target.value, rubric === none ? undefined : rubric);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          {targets.length > 1 && (
            <Field label={m.rub_attach_to()}>
              <Select
                value={picked}
                onValueChange={(value) => {
                  changed();
                  pickTarget(value);
                  pickRubric("");
                }}
                options={[...targets]}
              />
            </Field>
          )}
          {target?.criteria && (
            <p className="text-sm wrap-anywhere text-muted-foreground">
              {m.rub_attached_now({ names: target.criteria.map((c) => c.name).join(", ") })}
            </p>
          )}
          <ListState query={rubrics} explain={errorMessage}>
            {() =>
              fitting.length === 0 && !target?.criteria ? (
                <p className="text-sm">
                  {m.rub_none_fit({ most: formatNumber(target?.worth ?? 0) })}
                </p>
              ) : (
                <Field label={m.rub_name()}>
                  <Select
                    value={rubric}
                    placeholder={m.rub_choose()}
                    onValueChange={(value) => {
                      changed();
                      pickRubric(value);
                    }}
                    options={[
                      ...fitting.map((r) => ({
                        value: r.id,
                        label: `${r.title} (${formatNumber(rubricMost(r.criteria))})`,
                      })),
                      ...(target?.criteria ? [{ value: none, label: m.rub_detach() }] : []),
                    ]}
                  />
                </Field>
              )
            }
          </ListState>
        </>
      )}
    </FormDialog>
  );
}
