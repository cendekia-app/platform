import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import { FlagIcon, TextStrikethroughIcon } from "@phosphor-icons/react";
import { type CSSProperties, type KeyboardEvent, useState } from "react";

import type { ExamAnswers } from "../hooks/use-exam-answers";
import { canStrike, howTo, toggle } from "../model/answer";
import { Passage } from "./passage";
import { QuestionView } from "./question-view";
import type { TextSize } from "./room-bar";

/** The next question takes the focus, so a screen reader starts at its number. */
const focus = (heading: HTMLHeadingElement | null) => heading?.focus({ preventScroll: true });

/** A bare key outside a place where somebody types or picks from a list. */
const isShortcut = ({ ctrlKey, metaKey, altKey, target }: KeyboardEvent) =>
  !ctrlKey &&
  !metaKey &&
  !altKey &&
  target instanceof HTMLElement &&
  !target.closest("input:not([type=checkbox]), textarea, [role=combobox], [role=listbox]");

/**
 * One question, with its reading beside it where there is room. Letters pick an answer, the arrows move and R flags,
 * but only while the focus is in here, so a shortcut never surprises somebody who uses another control.
 */
export function QuestionPane({
  question,
  number,
  total,
  work,
  size,
  disabled,
  onAnswer,
  onMove,
}: {
  question: StudentExamQuestion;
  number: number;
  total: number;
  work: ExamAnswers;
  size: TextSize;
  disabled: boolean;
  onAnswer: (value: string) => void;
  onMove: (step: 1 | -1) => void;
}) {
  const [striking, setStriking] = useState(false);
  const { id, kind, passage, passagePicture, options } = question;
  const reading = passage || passagePicture;
  const unsure = work.unsure.includes(id);
  const answer = work.answers[id] ?? "";
  function press(event: KeyboardEvent) {
    const { key, target } = event;
    if (!isShortcut(event) || !(target instanceof HTMLElement)) return;
    const inChoice = target.closest("[role=radio]") !== null;
    if (key === "ArrowRight" && !inChoice) onMove(1);
    else if (key === "ArrowLeft" && !inChoice) onMove(-1);
    else if (key.toLowerCase() === "r") work.doubt(id);
    else if (canStrike(kind) && !disabled && key.length === 1) {
      const option = options["abcdefghij".indexOf(key.toLowerCase())];
      if (option) onAnswer(kind === "choice" ? option.letter : toggle(answer, option.letter));
    }
  }
  return (
    <div
      className={cn(
        "flex min-h-0 flex-1 flex-col max-md:bg-card md:p-6",
        !reading && "md:overflow-y-auto",
      )}
    >
      <div
        className={cn(
          "mx-auto w-full max-w-3xl bg-card md:shrink-0 md:rounded-xl md:shadow-card",
          reading && "md:grid md:min-h-0 md:max-w-6xl md:flex-1 md:grid-cols-2 md:overflow-hidden",
        )}
      >
        {reading && (
          <Passage
            {...{ size }}
            text={passage}
            picture={passagePicture}
            marked={work.marked[id] ?? []}
            onMark={(sentence) => work.mark(id, sentence)}
          />
        )}
        {/* Only listens for shortcuts; every one of them has a button or an option as well. */}
        {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions */}
        <section
          aria-labelledby="exam-question"
          className={cn("min-w-0 px-4 pb-8 md:px-6 lg:px-8", reading && "md:overflow-y-auto")}
          onKeyDown={press}
        >
          <div className="mb-5 flex min-h-16 flex-wrap items-center justify-between gap-x-3 gap-y-2 border-b py-3">
            <div className="min-w-0 flex-1 basis-40">
              <h2
                id="exam-question"
                ref={focus}
                tabIndex={-1}
                className="text-lg font-semibold outline-none"
              >
                {m.exr_question_of({ number, total })}
              </h2>
              <p className="text-sm text-muted-foreground">{howTo[kind]()}</p>
            </div>
            <div className="-mr-2 flex">
              {canStrike(kind) && (
                <Button
                  variant="ghost"
                  className="min-h-11"
                  aria-pressed={striking}
                  onClick={() => setStriking(!striking)}
                >
                  <TextStrikethroughIcon aria-hidden />
                  {m.exr_strike()}
                </Button>
              )}
              <Button
                variant="ghost"
                className="min-h-11"
                aria-pressed={unsure}
                onClick={() => work.doubt(id)}
              >
                <FlagIcon aria-hidden weight={unsure ? "fill" : "regular"} />
                {m.exr_unsure()}
              </Button>
            </div>
          </div>
          <fieldset
            disabled={disabled}
            className="min-w-0 zoom-text"
            style={{ "--zoom": size } as CSSProperties}
          >
            <QuestionView
              {...{ question, answer, onAnswer }}
              struck={work.struck[id] ?? ""}
              onStrike={striking ? (letter) => work.strike(id, letter) : undefined}
            />
          </fieldset>
        </section>
      </div>
    </div>
  );
}
