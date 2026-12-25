import type { ExamMedia, StudentExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { cn } from "@cendekia/ui/lib/utils";
import { ArrowCounterClockwiseIcon, TextStrikethroughIcon } from "@phosphor-icons/react";
import { type ReactNode, useId } from "react";

import { Picture, Sound } from "~/components/questions/files";
import { Line, Words } from "~/components/questions/words";
import { plainWords } from "~/lib/rich-text";

import { lineOf, toggle, withLine } from "../model/answer";

const letterAt = (index: number) => "ABCDEFGHIJ".charAt(index);

type AnswerProps = {
  question: StudentExamQuestion;
  answer: string;
  onAnswer: (answer: string) => void;
  /** Letters of the options that are crossed out. */
  struck: string;
  /** Only while the student is crossing out. */
  onStrike?: (letter: string) => void;
};

export function QuestionView(props: AnswerProps) {
  const { text, picture, audio } = props.question;
  return (
    <div className="flex min-w-0 flex-col gap-5 wrap-anywhere">
      {audio && <Sound media={audio} />}
      <Words text={text} className="text-lg leading-relaxed font-medium" />
      {picture && <Picture zoom media={picture} />}
      <Answer {...props} />
    </div>
  );
}

function Answer(props: AnswerProps) {
  const { question, answer, onAnswer } = props;
  switch (question.kind) {
    case "choice":
      return <OneOf {...props} />;
    case "multiple":
      return <SomeOf {...props} />;
    case "statement":
      return <Statements {...props} />;
    case "match":
      return <Pairs {...props} />;
    case "short":
      return (
        <Input
          aria-label={m.exr_answer()}
          dir="auto"
          autoComplete="off"
          maxLength={500}
          className="h-11 text-base"
          value={answer}
          onChange={(event) => onAnswer(event.target.value)}
        />
      );
    default:
      return (
        <Textarea
          aria-label={m.exr_answer()}
          dir="auto"
          maxLength={10_000}
          className="min-h-64 text-base leading-relaxed"
          value={answer}
          onChange={(event) => onAnswer(event.target.value)}
        />
      );
  }
}

/** Options stand under the letters of this screen; the answer carries the letter the server gave. */
function Lettered({
  index,
  text,
  picture,
  picked,
  struck,
}: {
  index: number;
  text: string;
  picture?: ExamMedia;
  picked?: boolean;
  struck?: boolean;
}) {
  return (
    <span className="flex items-center gap-3 text-base">
      <span
        className={cn(
          "grid size-8 shrink-0 place-items-center rounded-full border border-border-strong text-sm font-semibold",
          picked && "border-primary bg-primary text-primary-foreground",
        )}
      >
        {letterAt(index)}
      </span>
      <span
        className={cn(
          "flex min-w-0 flex-col gap-2 wrap-anywhere",
          struck && "text-muted-foreground line-through",
        )}
      >
        {text && (
          <span>
            <Line text={text} />
          </span>
        )}
        {picture && (
          <Picture media={picture} className={cn("max-h-40 self-start", struck && "opacity-40")} />
        )}
      </span>
    </span>
  );
}

/** An option with the button that crosses it out beside it, as on paper. */
function Strikable({
  index,
  struck,
  onStrike,
  children,
}: {
  index: number;
  struck: boolean;
  onStrike?: () => void;
  children: ReactNode;
}) {
  const letter = letterAt(index);
  return (
    <div className="flex items-stretch gap-1">
      <div className="min-w-0 flex-1">{children}</div>
      {onStrike && (
        <Button
          variant="ghost"
          className="h-auto min-h-11 w-11 px-0 aria-pressed:shadow-none"
          aria-pressed={struck}
          aria-label={struck ? m.exr_strike_undo({ letter }) : m.exr_strike_one({ letter })}
          onClick={onStrike}
        >
          {struck ? (
            <ArrowCounterClockwiseIcon aria-hidden />
          ) : (
            <TextStrikethroughIcon aria-hidden />
          )}
        </Button>
      )}
    </div>
  );
}

function OneOf({ question, answer, onAnswer, struck, onStrike }: AnswerProps) {
  return (
    <ChoiceGroup
      aria-label={m.exr_answer()}
      className="gap-2.5"
      value={answer}
      onValueChange={onAnswer}
    >
      {question.options.map(({ letter, text, picture }, i) => (
        <Strikable
          key={letter}
          index={i}
          struck={struck.includes(letter)}
          onStrike={onStrike && (() => onStrike(letter))}
        >
          <ChoiceItem value={letter} className="min-h-14">
            <Lettered
              index={i}
              text={text}
              picture={picture}
              picked={answer === letter}
              struck={struck.includes(letter)}
            />
          </ChoiceItem>
        </Strikable>
      ))}
    </ChoiceGroup>
  );
}

function SomeOf({ question, answer, onAnswer, struck, onStrike }: AnswerProps) {
  const id = useId();
  return (
    <fieldset aria-label={m.exr_answer()} className="flex min-w-0 flex-col gap-2.5">
      {question.options.map(({ letter, text, picture }, i) => {
        const picked = answer.includes(letter);
        return (
          <Strikable
            key={letter}
            index={i}
            struck={struck.includes(letter)}
            onStrike={onStrike && (() => onStrike(letter))}
          >
            <label
              htmlFor={`${id}${letter}`}
              className={cn(
                "flex min-h-14 cursor-pointer items-center gap-3 rounded-md bg-card px-3 py-2.5 shadow-control hover:bg-subtle",
                picked && "bg-primary-soft text-primary-ink shadow-selected",
              )}
            >
              <span className="min-w-0 flex-1">
                <Lettered
                  index={i}
                  {...{ text, picture, picked }}
                  struck={struck.includes(letter)}
                />
              </span>
              <Checkbox
                id={`${id}${letter}`}
                checked={picked}
                onCheckedChange={() => onAnswer(toggle(answer, letter))}
              />
            </label>
          </Strikable>
        );
      })}
    </fieldset>
  );
}

const Numbered = ({ number, text }: { number: number; text: string }) => (
  <span className="text-base">
    {number}. <Line text={text} />
  </span>
);

function Statements({ question: { options }, answer, onAnswer }: AnswerProps) {
  return (
    <ol className="flex flex-col gap-5">
      {options.map(({ letter, text, picture }, line) => (
        <li key={letter} className="flex flex-col gap-2">
          {picture && <Picture zoom media={picture} className="max-h-48" />}
          <Field label={<Numbered number={line + 1} text={text} />}>
            <ChoiceGroup
              className="grid grid-cols-2"
              value={lineOf(answer, line)}
              onValueChange={(letter) => onAnswer(withLine(answer, options.length, line, letter))}
            >
              <ChoiceItem value="B">{m.exm_true()}</ChoiceItem>
              <ChoiceItem value="S">{m.exm_false()}</ChoiceItem>
            </ChoiceGroup>
          </Field>
        </li>
      ))}
    </ol>
  );
}

function Pairs({ question: { options, matches }, answer, onAnswer }: AnswerProps) {
  return (
    <>
      <ol className="flex flex-col gap-2.5 rounded-md bg-subtle p-3">
        {matches.map((text, i) => (
          <li key={text}>
            <Lettered index={i} text={text} />
          </li>
        ))}
      </ol>
      <ol className="flex flex-col gap-5">
        {options.map(({ letter, text, picture }, line) => (
          <li key={letter} className="flex flex-col gap-2">
            {picture && <Picture zoom media={picture} className="max-h-48" />}
            <Field label={<Numbered number={line + 1} text={text} />}>
              <Select
                className="h-11 text-base"
                placeholder={m.exr_pick_pair()}
                value={lineOf(answer, line)}
                onValueChange={(letter) => onAnswer(withLine(answer, options.length, line, letter))}
                options={matches.map((match, i) => ({
                  value: letterAt(i),
                  label: `${letterAt(i)}. ${plainWords(match)}`,
                }))}
              />
            </Field>
          </li>
        ))}
      </ol>
    </>
  );
}
