import type { Rubric } from "@cendekia/api-client/grading";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormSheet } from "~/components/forms/form-sheet";
import { rubricMost } from "~/lib/rubric";

import { gradingApi } from "../hooks/grading-api";
import { draftOf, fromDraft, newCriterion, newLevel, type CriterionDraft } from "../model/rubric";

const whole = "[0-9]|[1-9][0-9]|100";

/** Writes a rubric, changes one, or starts from a copy of one. */
export function RubricForm({
  unit,
  rubric,
  from,
  onSaved,
  onClose,
}: {
  unit: string;
  /** The rubric being changed. */
  rubric?: Rubric;
  /** The rubric a new one is copied from. */
  from?: Rubric;
  onSaved: () => void;
  onClose: () => void;
}) {
  const source = rubric ?? from;
  const [title, setTitle] = useState(
    from ? m.rub_copy_of({ title: from.title }).slice(0, 80) : (rubric?.title ?? ""),
  );
  const [criteria, setCriteria] = useState(() => draftOf(source?.criteria));
  return (
    <FormSheet
      wide
      title={rubric ? m.rub_edit() : m.rub_add()}
      description={rubric ? m.rub_edit_about() : undefined}
      submit={m.rub_save()}
      send={(key) => {
        const body = { title: title.trim(), criteria: fromDraft(criteria) };
        return rubric
          ? gradingApi.saveRubric(unit, rubric, { ...body, retired: rubric.retired })
          : gradingApi.addRubric(unit, key, body);
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const set = (next: CriterionDraft[]) => {
          changed();
          setCriteria(next);
        };
        const most = rubricMost(fromDraft(criteria));
        return (
          <>
            <Field label={m.rub_title()} error={errors.title}>
              <Input
                name="title"
                required
                maxLength={80}
                value={title}
                onChange={(event) => setTitle(event.target.value)}
              />
            </Field>
            <ol className="flex flex-col gap-6">
              {criteria.map((criterion, at) => (
                <CriterionFields
                  key={criterion.key}
                  n={at + 1}
                  criterion={criterion}
                  errors={errors}
                  onChange={(next) => set(criteria.with(at, next))}
                  onRemove={criteria.length > 1 ? () => set(criteria.toSpliced(at, 1)) : undefined}
                />
              ))}
            </ol>
            {criteria.length < 10 && (
              <Button className="self-start" onClick={() => set([...criteria, newCriterion()])}>
                <PlusIcon aria-hidden />
                {m.rub_criterion_add()}
              </Button>
            )}
            <output className="block text-base font-semibold tabular">
              {m.rub_most_is({ most: formatNumber(most) })}
            </output>
            <p className="-mt-3 text-sm text-muted-foreground">{m.rub_most_hint()}</p>
          </>
        );
      }}
    </FormSheet>
  );
}

function CriterionFields({
  n,
  criterion,
  errors,
  onChange,
  onRemove,
}: {
  n: number;
  criterion: CriterionDraft;
  errors: Readonly<Record<string, string>>;
  onChange: (next: CriterionDraft) => void;
  onRemove?: () => void;
}) {
  const { levels } = criterion;
  return (
    <li className="flex flex-col gap-3 border-b pb-5">
      <div className="flex items-end gap-2">
        <Field
          label={m.rub_criterion({ n })}
          error={errors[criterion.key]}
          className="min-w-0 flex-1"
        >
          <Input
            name={criterion.key}
            required
            maxLength={80}
            placeholder={m.rub_criterion_example()}
            value={criterion.name}
            onChange={(event) => onChange({ ...criterion, name: event.target.value })}
          />
        </Field>
        {onRemove && (
          <Button variant="ghost" aria-label={m.rub_criterion_remove({ n })} onClick={onRemove}>
            <TrashIcon aria-hidden />
          </Button>
        )}
      </div>
      {levels.map((level, at) => {
        const set = (next: Partial<typeof level>) =>
          onChange({ ...criterion, levels: levels.with(at, { ...level, ...next }) });
        return (
          <fieldset
            key={level.key}
            aria-label={m.rub_level_of({ n: at + 1, criterion: n })}
            className="grid grid-cols-[1fr_5rem_auto] items-end gap-2"
          >
            <Field label={m.rub_level({ n: at + 1 })} error={errors[level.key]}>
              <Input
                name={level.key}
                required
                maxLength={40}
                value={level.name}
                onChange={(event) => set({ name: event.target.value })}
              />
            </Field>
            <Field label={m.rub_points()} error={errors[`${level.key}-points`]}>
              <Input
                name={`${level.key}-points`}
                title={m.rub_points_range()}
                required
                inputMode="numeric"
                maxLength={3}
                pattern={whole}
                className="tabular"
                value={level.points}
                onChange={(event) => set({ points: event.target.value })}
              />
            </Field>
            <Button
              variant="ghost"
              aria-label={m.rub_level_remove({ n: at + 1, criterion: n })}
              disabled={levels.length <= 2}
              onClick={() => onChange({ ...criterion, levels: levels.toSpliced(at, 1) })}
            >
              <TrashIcon aria-hidden />
            </Button>
            <Field label={m.rub_description()} className="col-span-3">
              <Input
                maxLength={200}
                value={level.description}
                onChange={(event) => set({ description: event.target.value })}
              />
            </Field>
          </fieldset>
        );
      })}
      {levels.length < 6 && (
        <Button
          variant="ghost"
          className="self-start"
          onClick={() => onChange({ ...criterion, levels: [...levels, newLevel()] })}
        >
          <PlusIcon aria-hidden />
          {m.rub_level_add()}
        </Button>
      )}
    </li>
  );
}
