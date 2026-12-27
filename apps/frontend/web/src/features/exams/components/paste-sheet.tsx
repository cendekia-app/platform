import type { ExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useDeferredValue, useMemo, useState } from "react";

import { FormError } from "~/api/errors";
import type { Lesson, Place } from "~/api/lessons";
import { Check } from "~/components/forms/check";
import { FormDialog } from "~/components/forms/form-sheet";
import { PlaceFields } from "~/components/forms/place-fields";
import { formText } from "~/lib/form-text";

import { examApi } from "../hooks/exam-api";
import { readQuestions } from "../model/paste";
import { contentIssue, kindName } from "../model/question";
import { QuestionBody } from "./question-body";

const most = 100;

/** Questions pasted from a document. Each one shows as it was understood, with what it still misses, before saving. */
export function PasteSheet({
  unit,
  lessons,
  place: start,
  fixed,
  onSaved,
  onClose,
}: {
  unit: string;
  lessons: readonly Lesson[];
  place: Place;
  fixed?: boolean;
  onSaved: (questions: ExamQuestion[]) => void;
  onClose: () => void;
}) {
  const [place, setPlace] = useState(start);
  const [shared, share] = useState(false);
  const [text, setText] = useState("");
  const pasted = useDeferredValue(text);
  const found = useMemo(
    () => readQuestions(pasted).map((question) => ({ question, issue: contentIssue(question) })),
    [pasted],
  );
  const wrong = found.filter(({ issue }) => issue).length;

  function save(key: string, form: FormData) {
    if (!found.length) throw new FormError(m.exm_paste_none());
    if (found.length > most) throw new FormError(m.exm_paste_many({ count: most }));
    if (wrong) throw new FormError(m.exm_paste_wrong({ count: formatNumber(wrong) }));
    const topic = formText(form, "topic");
    return examApi.addQuestions(
      unit,
      key,
      found.map(({ question: { number: _, ...content } }) => ({
        ...content,
        ...place,
        topic,
        shared,
      })),
    );
  }

  return (
    <FormDialog
      wide
      title={m.exm_paste()}
      submit={
        found.length
          ? m.exm_paste_save({ count: formatNumber(found.length) })
          : m.exm_question_save()
      }
      send={async (key, form) => save(key, form)}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {!fixed && (
            <PlaceFields
              lessons={lessons}
              value={place}
              onChange={(next) => {
                changed();
                setPlace(next);
              }}
            />
          )}
          <Field label={m.exm_topic()} error={errors.topic}>
            <Input
              name="topic"
              required
              maxLength={200}
              pattern=".*\S.*"
              placeholder={m.exm_topic_example()}
            />
          </Field>
          <Field label={m.exm_paste_text()} hint={m.exm_paste_hint()} error={errors.pasted}>
            <Textarea
              name="pasted"
              required
              className="max-h-96"
              placeholder={m.exm_paste_example()}
              value={text}
              onChange={(event) => setText(event.target.value)}
            />
          </Field>
          <Check
            label={m.exm_share_all()}
            checked={shared}
            onChange={(value) => {
              changed();
              share(value);
            }}
          />
          {found.length > 0 && <Found questions={found} />}
        </>
      )}
    </FormDialog>
  );
}

function Found({
  questions,
}: {
  questions: readonly {
    question: ReturnType<typeof readQuestions>[number];
    issue: ReturnType<typeof contentIssue>;
  }[];
}) {
  return (
    <section aria-label={m.exm_paste_found({ count: formatNumber(questions.length) })}>
      <h3 className="mb-1 text-sm font-semibold">
        {m.exm_paste_found({ count: formatNumber(questions.length) })}
      </h3>
      <ol className="flex flex-col divide-y">
        {questions.map(({ question, issue }) => (
          <li key={question.number} className="flex gap-3 py-4">
            <span className="w-6 shrink-0 text-sm font-medium text-muted-foreground tabular">
              {question.number}.
            </span>
            <div className="flex min-w-0 flex-1 flex-col gap-2">
              <QuestionBody content={question} />
              <span>
                <Badge tone={issue ? "warning" : "neutral"}>
                  {issue ?? kindName(question.kind)}
                </Badge>
              </span>
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}
