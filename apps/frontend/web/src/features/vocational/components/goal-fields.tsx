import type { VocationalPlacementPage } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { PencilSimpleIcon, PlusIcon, TrashIcon } from "@phosphor-icons/react";
import { useState } from "react";

import type { FormErrors } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

type Goal = { key: number; text: string; score?: number; description?: string };
const mostGoals = 8;

/** The goals recorded before, or else those the pupil is to be assessed on. */
export const goalsOf = ({ assessment, goals }: VocationalPlacementPage): Goal[] =>
  (assessment?.goals ?? goals.map((text) => ({ text }))).map((goal, key) =>
    Object.assign({}, goal, { key }),
  );

/** Reads what `GoalFields` holds. */
export const markedGoals = (goals: readonly Goal[], form: FormData) =>
  goals.map(({ key, text }) => ({
    text: text.trim(),
    score: Number(formText(form, `score-${key}`)),
    description: formText(form, `description-${key}`),
  }));

/** A score and what stands out for each goal. The goals themselves change only when asked for. */
export function GoalFields({
  goals,
  onChange,
  errors,
}: {
  goals: readonly Goal[];
  onChange: (goals: Goal[]) => void;
  errors: FormErrors;
}) {
  const [editing, edit] = useState(false);
  return (
    <>
      <ul className="flex flex-col divide-y divide-border">
        {goals.map(({ key, text, score, description }, index) => {
          const number = String(index + 1);
          return (
            <li key={key} className="py-5 first:pt-0">
              <fieldset aria-label={text || m.voc_goal({ number })} className="flex flex-col gap-3">
                {editing ? (
                  <div className="flex items-start gap-2">
                    <Field
                      className="flex-1"
                      label={m.voc_goal({ number })}
                      error={errors[`goal-${key}`]}
                    >
                      <Textarea
                        name={`goal-${key}`}
                        required
                        rows={2}
                        maxLength={300}
                        value={text}
                        onChange={(event) =>
                          onChange(
                            goals.map((goal) =>
                              goal.key === key
                                ? { ...goal, text: event.target.value.replaceAll("\n", " ") }
                                : goal,
                            ),
                          )
                        }
                      />
                    </Field>
                    {goals.length > 1 && (
                      <Button
                        variant="ghost"
                        size="icon"
                        className="mt-6 pointer-coarse:size-11"
                        aria-label={m.voc_goal_remove({ number })}
                        onClick={() => onChange(goals.filter((goal) => goal.key !== key))}
                      >
                        <TrashIcon aria-hidden />
                      </Button>
                    )}
                  </div>
                ) : (
                  <p className="text-sm font-medium">{text}</p>
                )}
                <div className="grid items-start gap-3 sm:grid-cols-[6rem_1fr]">
                  <Field label={m.pkl_score()} error={errors[`score-${key}`]}>
                    <Input
                      name={`score-${key}`}
                      type="number"
                      inputMode="numeric"
                      required
                      min={0}
                      max={100}
                      title={m.thf_exam_mark_invalid()}
                      defaultValue={score}
                    />
                  </Field>
                  <Field
                    label={m.voc_goal_description()}
                    optional
                    error={errors[`description-${key}`]}
                  >
                    <Textarea
                      name={`description-${key}`}
                      rows={2}
                      maxLength={500}
                      defaultValue={description}
                    />
                  </Field>
                </div>
              </fieldset>
            </li>
          );
        })}
      </ul>
      {editing ? (
        <div className="flex flex-col items-start gap-2">
          {goals.length < mostGoals && (
            <Button
              className="pointer-coarse:min-h-11"
              onClick={() =>
                onChange([
                  ...goals,
                  { key: Math.max(...goals.map(({ key }) => key)) + 1, text: "" },
                ])
              }
            >
              <PlusIcon aria-hidden />
              {m.voc_goal_add()}
            </Button>
          )}
          <p className="text-sm text-muted-foreground">{m.voc_goals_shared()}</p>
        </div>
      ) : (
        <Button
          variant="ghost"
          className="self-start pointer-coarse:min-h-11"
          onClick={() => edit(true)}
        >
          <PencilSimpleIcon aria-hidden />
          {m.voc_goals_change()}
        </Button>
      )}
    </>
  );
}
