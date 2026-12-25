import type { ExamOption } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon } from "@phosphor-icons/react";

import { Picture, Sound } from "~/components/questions/files";
import { Line, Words } from "~/components/questions/words";

import { letter, matchesOf, type Content } from "../model/question";

/** A question as a teacher checks it on screen, with its key marked. */
export function QuestionBody({ content }: { content: Omit<Content, "indicator"> }) {
  const { kind, passage, passagePicture, text, picture, audio, options, guide } = content;
  return (
    <div className="flex min-w-0 flex-col gap-2 text-sm wrap-anywhere">
      {(passage || passagePicture) && (
        <div className="flex flex-col gap-2 rounded-md bg-subtle px-3 py-2 text-muted-foreground">
          {passage && <Words text={passage} />}
          {passagePicture && <Picture zoom media={passagePicture} className="max-h-56" />}
        </div>
      )}
      {audio && <Sound media={audio} />}
      <Words text={text} className="font-medium" />
      {picture && <Picture zoom media={picture} className="max-h-56" />}
      {kind === "match" ? <Pairs options={options} /> : <Options options={options} kind={kind} />}
      {guide && (
        <div className="text-muted-foreground">
          <span className="font-medium">{guideName(kind)}:</span>
          <Words text={guide} />
        </div>
      )}
    </div>
  );
}

export function guideName(kind: Content["kind"]) {
  if (kind === "short") return m.exm_answer();
  return kind === "essay" ? m.exm_guide_essay() : m.exm_guide();
}

function Options({ options, kind }: Pick<Content, "options" | "kind">) {
  if (!options.length) return null;
  const statement = kind === "statement";
  return (
    <ol className="flex flex-col gap-1">
      {options.map((option, i) => (
        <li key={letter(i)} className="flex gap-2">
          <span className="w-5 shrink-0 text-muted-foreground tabular">
            {statement ? `${i + 1}.` : `${letter(i)}.`}
          </span>
          <span
            className={cn(
              "min-w-0",
              !statement && option.correct && "font-medium text-success-ink",
            )}
          >
            <Line text={option.text} />
            {option.picture && <Picture media={option.picture} className="max-h-28" />}
          </span>
          {statement ? (
            <span className="ml-auto shrink-0 text-muted-foreground">
              {option.correct ? m.exm_true() : m.exm_false()}
            </span>
          ) : (
            option.correct && (
              <span className="mt-0.5 shrink-0">
                <CheckIcon aria-hidden className="size-4 text-success" />
                <span className="sr-only">{m.exm_right_answer()}</span>
              </span>
            )
          )}
        </li>
      ))}
    </ol>
  );
}

function Pairs({ options }: { options: readonly ExamOption[] }) {
  const matches = matchesOf(options);
  return (
    <ol className="flex flex-col gap-1">
      {options.map(({ text, picture, match = "" }, i) => (
        <li key={letter(i)} className="grid grid-cols-2 gap-3">
          <span>
            {i + 1}. <Line text={text} />
            {picture && <Picture media={picture} className="max-h-28" />}
          </span>
          <span className="text-muted-foreground">
            {letter(matches.indexOf(match))}. <Line text={match} />
          </span>
        </li>
      ))}
    </ol>
  );
}
