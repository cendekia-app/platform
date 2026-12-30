import type { Gradebook, GradebookPupil, ScoreEntry } from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useId, useState } from "react";

import { FormSheet } from "~/components/forms/form-sheet";

import { gradingApi } from "../hooks/grading-api";
import { markOf, parseScore, shownText, type PupilDraft } from "../model/scores";

type Row = { score: string; remedial: string; excused: boolean };
const whole = "[0-9]|[1-9][0-9]|100";

/** One pupil in one subject: remedial scores, what they are excused from, and the words on the report. */
export function PupilSheet({
  unit,
  book,
  pupil,
  draft,
  onSaved,
  onClose,
}: {
  unit: string;
  book: Gradebook;
  pupil: GradebookPupil;
  draft?: PupilDraft;
  onSaved: (book: Gradebook) => void;
  onClose: () => void;
}) {
  const [rows, setRows] = useState<Record<string, Row>>(() =>
    Object.fromEntries(
      book.plan.map(({ id }) => {
        const mark = markOf(pupil, id);
        return [
          id,
          {
            score: shownText(pupil, id, draft),
            remedial: String(mark?.remedial ?? ""),
            excused: mark?.excused ?? false,
          },
        ];
      }),
    ),
  );
  const [own, write] = useState(!!pupil.description);
  const [text, setText] = useState(pupil.description || pupil.composedDescription);
  const entries = (): ScoreEntry[] =>
    book.plan.map(({ id }) => {
      const row = rows[id];
      const base = { studentId: pupil.studentId, assessmentId: id };
      if (!row || row.excused) return { ...base, excused: !!row };
      const score = parseScore(row.score) ?? undefined;
      const remedial = parseScore(row.remedial) ?? undefined;
      return {
        ...base,
        ...(score === undefined ? {} : { score }),
        ...(score === undefined || remedial === undefined ? {} : { remedial }),
      };
    });
  return (
    <FormSheet
      title={pupil.name}
      description={m.grd_sheet_about({ subject: book.subjectName, name: book.classGroupName })}
      submit={m.grd_save()}
      send={() =>
        gradingApi.saveScores(unit, book, {
          scores: entries(),
          descriptions: [{ studentId: pupil.studentId, description: own ? text.trim() : "" }],
        })
      }
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <ul className="flex flex-col divide-y border-y">
            {book.plan.map((assessment) => (
              <AssessmentRow
                key={assessment.id}
                title={assessment.title}
                topic={assessment.topic}
                judged={!!assessment.rubric}
                name={assessment.id}
                row={rows[assessment.id] ?? { score: "", remedial: "", excused: false }}
                passing={book.passing}
                errors={errors}
                onChange={(row) => {
                  changed();
                  setRows((now) => ({ ...now, [assessment.id]: row }));
                }}
              />
            ))}
          </ul>
          <p className="-mt-2 text-sm text-muted-foreground">{m.grd_remedial_hint()}</p>
          <div className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="text-sm font-medium">{m.grd_description()}</h3>
              <Segmented
                size="xs"
                label={m.grd_description()}
                value={own ? "own" : "auto"}
                onChange={(value) => {
                  changed();
                  write(value === "own");
                }}
                options={[
                  { value: "auto", label: m.grd_words_auto() },
                  { value: "own", label: m.grd_words_own() },
                ]}
              />
            </div>
            {own ? (
              <Textarea
                name="description"
                aria-label={m.grd_description()}
                required
                maxLength={4000}
                value={text}
                onChange={(event) => setText(event.target.value)}
              />
            ) : (
              <p className="rounded-md bg-subtle px-3 py-2.5 text-sm text-muted-foreground">
                {pupil.composedDescription || m.grd_words_empty()}
              </p>
            )}
          </div>
        </>
      )}
    </FormSheet>
  );
}

function AssessmentRow({
  title,
  topic,
  judged,
  name,
  row,
  passing,
  errors,
  onChange,
}: {
  title: string;
  topic: string;
  /** The score comes from a rubric and is not typed. */
  judged: boolean;
  name: string;
  row: Row;
  passing: number;
  errors: Readonly<Record<string, string>>;
  onChange: (row: Row) => void;
}) {
  const id = useId();
  const score = parseScore(row.score);
  // A second try is offered where it can help, and stays in view where one is recorded.
  const remedial = row.remedial !== "" || (typeof score === "number" && score < passing);
  return (
    <li className="flex flex-col gap-3 py-4">
      <div>
        <h3 className="text-sm font-medium">{title}</h3>
        <p className="text-sm text-muted-foreground">{topic}</p>
      </div>
      {!row.excused && (
        <div className="grid grid-cols-2 gap-4">
          <Field
            label={m.grd_score()}
            hint={judged ? m.rub_from_rubric() : undefined}
            error={errors[`${name}-score`]}
          >
            <Input
              name={`${name}-score`}
              inputMode="numeric"
              maxLength={3}
              pattern={whole}
              title={m.grd_score_invalid()}
              className="tabular"
              readOnly={judged}
              value={row.score}
              onChange={(event) => onChange({ ...row, score: event.target.value })}
            />
          </Field>
          {remedial && (
            <Field label={m.grd_remedial()} error={errors[`${name}-remedial`]}>
              <Input
                name={`${name}-remedial`}
                inputMode="numeric"
                maxLength={3}
                pattern={whole}
                title={m.grd_score_invalid()}
                className="tabular"
                value={row.remedial}
                onChange={(event) => onChange({ ...row, remedial: event.target.value })}
              />
            </Field>
          )}
        </div>
      )}
      <label htmlFor={id} className="flex min-h-6 items-center gap-2.5 text-sm">
        <Checkbox
          id={id}
          checked={row.excused}
          onCheckedChange={(checked) => onChange({ ...row, excused: checked === true })}
        />
        {m.grd_excuse()}
      </label>
    </li>
  );
}
