import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { cn } from "@cendekia/ui/lib/utils";

import { howTo, lineOf, toggle, withLine } from "../model/answer";

const letterAt = (index: number) => "ABCDEFGHIJ".charAt(index);
/** The next question takes the focus, so a screen reader starts at its number. */
const focus = (heading: HTMLHeadingElement | null) => heading?.focus({ preventScroll: true });

type AnswerProps = {
  question: StudentExamQuestion;
  answer: string;
  onAnswer: (answer: string) => void;
};

export function QuestionView({
  number,
  total,
  ...props
}: AnswerProps & { number: number; total: number }) {
  const { passage, text, kind } = props.question;
  return (
    <div className="flex min-w-0 flex-col gap-4 wrap-anywhere">
      <div>
        <h2 ref={focus} tabIndex={-1} className="text-sm font-semibold outline-none">
          {m.exr_question_of({ number, total })}
        </h2>
        <p className="text-sm text-muted-foreground">{howTo[kind]()}</p>
      </div>
      {passage && (
        <p className="rounded-md bg-subtle px-3 py-2 text-base whitespace-pre-line">{passage}</p>
      )}
      <p className="text-base font-medium whitespace-pre-line">{text}</p>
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
          maxLength={10_000}
          className="min-h-48 text-base"
          value={answer}
          onChange={(event) => onAnswer(event.target.value)}
        />
      );
  }
}

/** Options stand under the letters of this screen; the answer carries the letter the server gave. */
function Lettered({ index, text }: { index: number; text: string }) {
  return (
    <span className="flex gap-3 text-base">
      <span className="w-5 shrink-0 font-semibold">{letterAt(index)}</span>
      <span className="min-w-0">{text}</span>
    </span>
  );
}

function OneOf({ question, answer, onAnswer }: AnswerProps) {
  return (
    <ChoiceGroup aria-label={m.exr_answer()} value={answer} onValueChange={onAnswer}>
      {question.options.map(({ letter, text }, i) => (
        <ChoiceItem key={letter} value={letter}>
          <Lettered index={i} text={text} />
        </ChoiceItem>
      ))}
    </ChoiceGroup>
  );
}

function SomeOf({ question, answer, onAnswer }: AnswerProps) {
  return (
    <fieldset aria-label={m.exr_answer()} className="flex min-w-0 flex-col gap-1.5">
      {question.options.map(({ letter, text }, i) => {
        const picked = answer.includes(letter);
        return (
          <label
            key={letter}
            className={cn(
              "flex min-h-11 cursor-pointer items-center gap-3 rounded-md bg-card px-3 py-2.5 shadow-control hover:bg-subtle",
              picked && "bg-primary-soft text-primary-ink shadow-selected",
            )}
          >
            <span className="w-5 shrink-0 font-semibold">{letterAt(i)}</span>
            <span className="min-w-0 flex-1 text-base">{text}</span>
            <Checkbox checked={picked} onCheckedChange={() => onAnswer(toggle(answer, letter))} />
          </label>
        );
      })}
    </fieldset>
  );
}

function Statements({ question: { options }, answer, onAnswer }: AnswerProps) {
  return (
    <ol className="flex flex-col gap-5">
      {options.map(({ text }, line) => (
        <li key={text}>
          <Field label={<span className="text-base">{`${line + 1}. ${text}`}</span>}>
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
      <ol className="flex flex-col gap-1.5 rounded-md bg-subtle px-3 py-2">
        {matches.map((text, i) => (
          <li key={text}>
            <Lettered index={i} text={text} />
          </li>
        ))}
      </ol>
      <ol className="flex flex-col gap-5">
        {options.map(({ text }, line) => (
          <li key={text}>
            <Field label={<span className="text-base">{`${line + 1}. ${text}`}</span>}>
              <Select
                className="h-11 text-base"
                placeholder={m.exr_pick_pair()}
                value={lineOf(answer, line)}
                onValueChange={(letter) => onAnswer(withLine(answer, options.length, line, letter))}
                options={matches.map((match, i) => ({
                  value: letterAt(i),
                  label: `${letterAt(i)}. ${match}`,
                }))}
              />
            </Field>
          </li>
        ))}
      </ol>
    </>
  );
}
