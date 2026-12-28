import type { PlanAccommodation, PlanDraftForm } from "@cendekia/api-client/inclusive";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import { helpKinds } from "~/lib/learning-plan";

import { mostGoals, mostHelps, newGoal, newHelp, type Row } from "../model/draft";

type Goal = Row<PlanDraftForm["goals"][number]>;
type Help = Row<PlanAccommodation>;

const kindOptions = Object.entries(helpKinds).map(([value, label]) => ({ value, label: label() }));

export function GoalFields({
  rows,
  onChange,
}: {
  rows: readonly Goal[];
  onChange: (rows: Goal[]) => void;
}) {
  return (
    <Rows
      title={m.lpl_goals()}
      add={m.inc_goal_add()}
      remove={(number) => m.inc_goal_remove({ number })}
      rows={rows}
      most={mostGoals}
      fresh={newGoal}
      onChange={onChange}
    >
      {({ aim, steps, measure }, set) => (
        <>
          <Field label={m.inc_goal_aim()}>
            <Input
              required={!!steps || !!measure}
              maxLength={300}
              pattern=".*\S.*"
              title={m.form_required()}
              placeholder={m.inc_goal_aim_example()}
              value={aim}
              onChange={(event) => set({ aim: event.target.value })}
            />
          </Field>
          <Field label={m.lpl_steps()}>
            <Input
              maxLength={500}
              placeholder={m.inc_goal_steps_example()}
              value={steps}
              onChange={(event) => set({ steps: event.target.value })}
            />
          </Field>
          <Field label={m.lpl_measure()}>
            <Input
              maxLength={300}
              placeholder={m.inc_goal_measure_example()}
              value={measure}
              onChange={(event) => set({ measure: event.target.value })}
            />
          </Field>
        </>
      )}
    </Rows>
  );
}

export function HelpFields({
  rows,
  onChange,
}: {
  rows: readonly Help[];
  onChange: (rows: Help[]) => void;
}) {
  return (
    <Rows
      title={m.lpl_helps()}
      hint={m.inc_helps_hint()}
      add={m.inc_help_add()}
      remove={(number) => m.inc_help_remove({ number })}
      rows={rows}
      most={mostHelps}
      fresh={newHelp}
      onChange={onChange}
    >
      {({ kind, detail }, set) => (
        <>
          <Field label={m.inc_help_kind()}>
            <Select
              value={kind}
              onValueChange={(next) => set({ kind: next as Help["kind"] })}
              options={kindOptions}
            />
          </Field>
          <Field label={m.inc_help_detail()}>
            <Input
              maxLength={300}
              placeholder={m.inc_help_example()}
              value={detail}
              onChange={(event) => set({ detail: event.target.value })}
            />
          </Field>
        </>
      )}
    </Rows>
  );
}

/** Rows one adds and takes away; the first stays, so there is always somewhere to write. */
function Rows<T extends { key: string }>({
  title,
  hint,
  add,
  remove,
  rows,
  most,
  fresh,
  onChange,
  children,
}: {
  title: string;
  hint?: string;
  add: string;
  remove: (number: string) => string;
  rows: readonly T[];
  most: number;
  fresh: () => T;
  onChange: (rows: T[]) => void;
  children: (row: T, set: (change: Partial<T>) => void) => ReactNode;
}) {
  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1.5 text-sm font-medium">{title}</legend>
      {hint && <p className="text-sm text-muted-foreground">{hint}</p>}
      {rows.map((row, index) => (
        <fieldset
          key={row.key}
          aria-label={`${title} ${index + 1}`}
          className="flex min-w-0 flex-col gap-3 rounded-lg border p-3"
        >
          {children(row, (change) =>
            onChange(
              rows.map((other) => (other.key === row.key ? { ...other, ...change } : other)),
            ),
          )}
          {rows.length > 1 && (
            <Button
              variant="ghost"
              className="-ml-2 self-start pointer-coarse:min-h-11"
              aria-label={remove(String(index + 1))}
              onClick={() => onChange(rows.filter(({ key }) => key !== row.key))}
            >
              <TrashIcon aria-hidden />
              {m.inc_row_remove()}
            </Button>
          )}
        </fieldset>
      ))}
      {rows.length < most && (
        <Button
          className="self-start pointer-coarse:min-h-11"
          onClick={() => onChange([...rows, fresh()])}
        >
          <PlusIcon aria-hidden />
          {add}
        </Button>
      )}
    </fieldset>
  );
}
