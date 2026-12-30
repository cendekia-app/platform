import type { ExamSitting } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { useState } from "react";

import { RubricScoreButton } from "~/components/rubric/rubric-score-button";

import type { Answers } from "../hooks/use-answers";
import { levelsOf, readAnswer, shown } from "../model/answers";
import { textItems } from "../model/progress";
import { QuestionBody } from "./question-body";

/** Marks texts question by question, so every pupil is held to the same measure. */
export function TextsView({
  sitting,
  answers,
  editable,
}: {
  sitting: ExamSitting;
  answers: Answers;
  editable: boolean;
}) {
  const questions = textItems(sitting);
  const [number, choose] = useState(String(questions[0]?.item.number));
  const chosen = questions.find(({ item }) => String(item.number) === number);
  if (!chosen) return null;
  const { item, written } = chosen;
  return (
    <Card>
      <div className="flex flex-col gap-4 border-b px-4 py-4 sm:px-5">
        {questions.length > 1 && (
          <Segmented
            className="self-start"
            label={m.exm_number()}
            value={number}
            onChange={choose}
            options={questions.map((one) => ({
              value: String(one.item.number),
              label: m.exm_number_of({ number: one.item.number }),
              count: one.written.filter(
                ({ pupil }) => shown(one.item, pupil, answers.drafts[pupil.studentId]) === "",
              ).length,
            }))}
          />
        )}
        <QuestionBody content={item.question} />
      </div>
      {written.length ? (
        <ul className="flex flex-col divide-y px-4 sm:px-5">
          {written.map(({ pupil, text }) => {
            const points = shown(item, pupil, answers.drafts[pupil.studentId]);
            return (
              <li key={pupil.studentId} className="flex items-start gap-4 py-4 text-sm">
                <div className="flex min-w-0 flex-1 flex-col gap-1">
                  <p className="font-medium">{pupil.name}</p>
                  <p dir="auto" className="max-w-prose wrap-anywhere whitespace-pre-line">
                    {text}
                  </p>
                </div>
                {item.rubric ? (
                  <RubricScoreButton
                    className="shrink-0"
                    title={m.exm_cell({ number: item.number, name: pupil.name })}
                    criteria={item.rubric}
                    chosen={levelsOf(item, pupil, answers.drafts[pupil.studentId])}
                    score={points}
                    disabled={!editable}
                    onPick={(levels) => answers.judge(pupil, item, levels)}
                  />
                ) : (
                  <Input
                    aria-label={m.exm_cell({ number: item.number, name: pupil.name })}
                    aria-invalid={
                      (points !== "" && readAnswer(item, points) === undefined) || undefined
                    }
                    className="w-20 shrink-0 text-center tabular"
                    inputMode="numeric"
                    maxLength={3}
                    placeholder={m.exm_points_upto({ count: item.maxPoints })}
                    value={points}
                    disabled={!editable}
                    onChange={(event) => answers.type(pupil, item, event.target.value.trim())}
                  />
                )}
              </li>
            );
          })}
        </ul>
      ) : (
        <EmptyState title={m.exm_texts_none()} />
      )}
    </Card>
  );
}
