import type { ConductPolicy } from "@cendekia/api-client/affairs";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Input } from "@cendekia/ui/components/input";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormDialog } from "~/components/forms/form-sheet";

import { affairsApi } from "../hooks/affairs-api";
import { blank, policyOf, type PolicyDraft } from "../model/policy";

type Line = { key: string; text: string; points: string };
type Words = {
  title: string;
  text: (n: { number: string }) => string;
  points: (n: { number: string }) => string;
  remove: (n: { number: string }) => string;
  add: string;
  unit: string;
  example: string;
  /** Which numbers count, and what to say about others. */
  pattern: string;
  invalid: string;
  hint?: string;
};

/** Lines of a text with its number of points, which people add and take away. */
function Lines<T extends Line>({
  lines,
  words,
  most,
  onChange,
}: {
  lines: readonly T[];
  words: Words;
  most: number;
  onChange: (lines: (T | Line)[]) => void;
}) {
  const change = (key: string, next: Partial<Line>) =>
    onChange(lines.map((one) => (one.key === key ? { ...one, ...next } : one)));
  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1.5 text-sm font-medium">{words.title}</legend>
      {words.hint && <p className="text-sm text-muted-foreground">{words.hint}</p>}
      {lines.map(({ key, text, points }, index) => {
        const number = formatNumber(index + 1);
        return (
          <div key={key} className="flex flex-wrap items-center justify-end gap-2">
            <Input
              aria-label={words.text({ number })}
              className="min-w-0 max-sm:basis-full sm:flex-1"
              required
              maxLength={200}
              pattern=".*\S.*"
              placeholder={words.example}
              value={text}
              onChange={(event) => change(key, { text: event.target.value })}
            />
            {/* Below its text the number needs a name of its own. */}
            <span aria-hidden className="text-sm text-muted-foreground sm:hidden">
              {words.unit}
            </span>
            <Input
              aria-label={words.points({ number })}
              className="w-16 text-center tabular"
              required
              inputMode="numeric"
              maxLength={5}
              pattern={words.pattern}
              title={words.invalid}
              value={points}
              onChange={(event) => change(key, { points: event.target.value.trim() })}
            />
            <Button
              size="icon"
              variant="ghost"
              aria-label={words.remove({ number })}
              onClick={() => onChange(lines.filter((one) => one.key !== key))}
            >
              <TrashIcon />
            </Button>
          </div>
        );
      })}
      {lines.length < most && (
        <Button className="self-start" onClick={() => onChange([...lines, blank()])}>
          <PlusIcon aria-hidden />
          {words.add}
        </Button>
      )}
    </fieldset>
  );
}

/** Changes the rules and steps as one document. Reports keep the rule they were written with. */
export function RulesSheet({
  unit,
  start,
  version,
  onSaved,
  onClose,
}: {
  unit: string;
  start: PolicyDraft;
  version: number;
  onSaved: (policy: ConductPolicy) => void;
  onClose: () => void;
}) {
  const [draft, edit] = useState(start);
  return (
    <FormDialog
      wide
      title={m.aff_rules_edit()}
      submit={m.aff_rules_save()}
      send={() => affairsApi.savePolicy(unit, version, policyOf(draft))}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(_, changed) => (
        <>
          <Lines
            lines={draft.rules}
            most={200}
            words={{
              title: m.aff_rules_list(),
              hint: m.aff_points_hint(),
              text: m.aff_rule_n,
              points: m.aff_rule_points,
              remove: m.aff_rule_remove,
              add: m.aff_rule_add(),
              unit: m.aff_points_label(),
              example: m.aff_rule_example(),
              pattern: "[0-9]{1,2}|100",
              invalid: m.aff_points_invalid(),
            }}
            onChange={(rules) => {
              changed();
              edit((now) => ({ ...now, rules }));
            }}
          />
          <Lines
            lines={draft.steps}
            most={20}
            words={{
              title: m.aff_steps(),
              text: m.aff_step_n,
              points: m.aff_step_points,
              remove: m.aff_step_remove,
              add: m.aff_step_add(),
              unit: m.aff_step_points_label(),
              example: m.aff_step_example(),
              pattern: "[1-9][0-9]{0,3}|10000",
              invalid: m.aff_step_points_invalid(),
            }}
            onChange={(steps) => {
              changed();
              edit((now) => ({ ...now, steps }));
            }}
          />
        </>
      )}
    </FormDialog>
  );
}
