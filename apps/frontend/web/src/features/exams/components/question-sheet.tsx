import type { ExamOption, ExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormSheet } from "~/components/forms/form-sheet";
import { formText } from "~/lib/form-text";

import { examApi } from "../hooks/exam-api";
import type { Lesson, Place } from "../model/place";
import { contentIssue, kindName, kinds, startLines, type Kind } from "../model/question";
import { OptionFields } from "./option-fields";
import { PlaceFields } from "./place-fields";
import { guideName } from "./question-body";

/** Writes one question, or changes an own one. Inside an exam the subject and level are the exam's. */
export function QuestionSheet({
  unit,
  lessons,
  place: start,
  fixed,
  question,
  onSaved,
  onClose,
}: {
  unit: string;
  lessons: readonly Lesson[];
  place: Place;
  fixed?: boolean;
  question?: ExamQuestion;
  onSaved: (questions: ExamQuestion[]) => void;
  onClose: () => void;
}) {
  const [place, setPlace] = useState({ subjectId: start.subjectId, grade: start.grade });
  const [kind, setKind] = useState<Kind>(question?.kind ?? "choice");
  const [options, setOptions] = useState<ExamOption[]>(question?.options ?? startLines("choice"));
  const [shared, share] = useState(question?.shared ?? false);
  const [archived, archive] = useState(question?.archived ?? false);

  async function save(key: string, form: FormData) {
    const body = {
      ...place,
      kind,
      options,
      shared,
      topic: formText(form, "topic"),
      indicator: formText(form, "indicator"),
      passage: formText(form, "passage"),
      text: formText(form, "text"),
      guide: formText(form, "guide"),
    };
    const issue = contentIssue(body);
    if (issue) throw new FormError(issue);
    if (question) return [await examApi.saveQuestion(unit, question, { ...body, archived })];
    return examApi.addQuestions(unit, key, [body]);
  }

  return (
    <FormSheet
      wide
      title={question ? m.exm_question_edit() : m.exm_question_add()}
      submit={m.exm_question_save()}
      send={save}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const after =
          <T,>(set: (value: T) => void) =>
          (value: T) => {
            changed();
            set(value);
          };
        return (
          <>
            {!fixed && <PlaceFields lessons={lessons} value={place} onChange={after(setPlace)} />}
            <div className="grid gap-5 sm:grid-cols-2">
              <Field label={m.exm_topic()} error={errors.topic}>
                <Input
                  name="topic"
                  required
                  maxLength={200}
                  pattern=".*\S.*"
                  placeholder={m.exm_topic_example()}
                  defaultValue={question?.topic}
                />
              </Field>
              <Field label={m.exm_kind()}>
                <Select
                  value={kind}
                  onValueChange={after((value) => {
                    setKind(value as Kind);
                    setOptions(startLines(value as Kind));
                  })}
                  options={kinds.map((value) => ({ value, label: kindName(value) }))}
                />
              </Field>
            </div>
            <Field label={m.exm_text()} error={errors.text}>
              <Textarea name="text" required maxLength={5000} defaultValue={question?.text} />
            </Field>
            <OptionFields kind={kind} options={options} onChange={after(setOptions)} />
            <Field
              label={guideName(kind)}
              hint={kind === "short" ? m.exm_answer_hint() : undefined}
            >
              <Textarea name="guide" maxLength={5000} defaultValue={question?.guide} />
            </Field>
            <Field label={m.exm_passage()} hint={m.exm_passage_hint()}>
              <Textarea name="passage" maxLength={10_000} defaultValue={question?.passage} />
            </Field>
            <Field label={m.exm_indicator()} hint={m.exm_indicator_hint()}>
              <Input name="indicator" maxLength={500} defaultValue={question?.indicator} />
            </Field>
            <Check label={m.exm_share()} checked={shared} onChange={after(share)} />
            {question && (
              <Check label={m.exm_archive()} checked={archived} onChange={after(archive)} />
            )}
          </>
        );
      }}
    </FormSheet>
  );
}

export function Check({
  label,
  checked,
  onChange,
}: {
  label: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
}) {
  return (
    <label className="flex min-h-9 items-center gap-3 text-sm pointer-coarse:min-h-11">
      <Checkbox checked={checked} onCheckedChange={(value) => onChange(value === true)} />
      {label}
    </label>
  );
}
