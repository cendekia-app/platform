import type { ExamMedia, ExamOption, ExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { FormError } from "~/api/errors";
import type { Lesson, Place } from "~/api/lessons";
import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { PlaceFields } from "~/components/forms/place-fields";
import { formText } from "~/lib/form-text";

import { examApi } from "../hooks/exam-api";
import { contentIssue, kindName, kinds, startLines, type Kind } from "../model/question";
import { FileUnit, MediaButton, MediaField } from "./media-field";
import { OptionFields } from "./option-fields";
import { guideName } from "./question-body";
import { WritingField } from "./writing-field";

/** Says that something changed, then keeps it. */
const marking =
  (changed: () => void) =>
  <T,>(set: (value: T) => void) =>
  (value: T) => {
    changed();
    set(value);
  };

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
  const [picture, setPicture] = useState<ExamMedia | undefined>(question?.picture);
  const [audio, setAudio] = useState<ExamMedia | undefined>(question?.audio);
  const [passagePicture, setPassagePicture] = useState<ExamMedia | undefined>(
    question?.passagePicture,
  );
  const [shared, share] = useState(question?.shared ?? false);
  const [archived, archive] = useState(question?.archived ?? false);

  async function save(key: string, form: FormData) {
    const body = {
      ...place,
      kind,
      options,
      picture,
      audio,
      passagePicture,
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
    <FormDialog
      wide
      title={question ? m.exm_question_edit() : m.exm_question_add()}
      submit={m.exm_question_save()}
      send={save}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => {
        const after = marking(changed);
        return (
          <FileUnit value={unit}>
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
              <WritingField name="text" required max={4000} start={question?.text}>
                <MediaButton label={m.exm_picture_add()} onAdd={after(setPicture)} />
                <MediaButton sound label={m.exm_sound_add()} onAdd={after(setAudio)} />
              </WritingField>
            </Field>
            <MediaField media={picture} onChange={after(setPicture)} />
            <MediaField sound media={audio} onChange={after(setAudio)} />
            <OptionFields kind={kind} options={options} onChange={after(setOptions)} />
            <Field
              label={guideName(kind)}
              hint={kind === "short" ? m.exm_answer_hint() : undefined}
            >
              <WritingField name="guide" max={2000} start={question?.guide} />
            </Field>
            <Field label={m.exm_passage()} hint={m.exm_passage_hint()}>
              <WritingField name="passage" max={6000} start={question?.passage}>
                <MediaButton label={m.exm_picture_add()} onAdd={after(setPassagePicture)} />
              </WritingField>
            </Field>
            <MediaField media={passagePicture} onChange={after(setPassagePicture)} />
            <Field label={m.exm_indicator()} hint={m.exm_indicator_hint()}>
              <Input name="indicator" maxLength={500} defaultValue={question?.indicator} />
            </Field>
            <Check label={m.exm_share()} checked={shared} onChange={after(share)} />
            {question && (
              <Check label={m.exm_archive()} checked={archived} onChange={after(archive)} />
            )}
          </FileUnit>
        );
      }}
    </FormDialog>
  );
}
