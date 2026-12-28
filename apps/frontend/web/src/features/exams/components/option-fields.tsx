import type { ExamOption } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { Input } from "@cendekia/ui/components/input";
import { Segmented } from "@cendekia/ui/components/segmented";
import { PlusIcon, TrashIcon } from "@phosphor-icons/react";

import { Line } from "~/components/questions/words";
import { isRich } from "~/lib/rich-text";

import { emptyOption, letter, linesOf, type Kind } from "../model/question";
import { MediaButton, MediaField } from "./media-field";

// A line has no name but its place, and lines are only added or taken off at the end.
/* oxlint-disable react/no-array-index-key */

/** The lines under a question: options with their key, statements to judge, or pairs. */
export function OptionFields({
  kind,
  options,
  onChange,
}: {
  kind: Kind;
  options: ExamOption[];
  onChange: (options: ExamOption[]) => void;
}) {
  const lines = linesOf(kind);
  if (!lines) return null;
  const set = (index: number, change: Partial<ExamOption>) =>
    onChange(options.map((option, i) => (i === index ? { ...option, ...change } : option)));
  const mark = (index: number, correct: boolean) =>
    kind === "choice"
      ? onChange(options.map((option, i) => ({ ...option, correct: i === index })))
      : set(index, { correct });
  return (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1.5 text-sm font-medium">{legends[kind]?.()}</legend>
      {options.map((option, index) => {
        const name = kind === "choice" || kind === "multiple" ? letter(index) : String(index + 1);
        return (
          <div key={index} className="flex flex-wrap items-center gap-2">
            {(kind === "choice" || kind === "multiple") && (
              <Checkbox
                aria-label={m.exm_mark_right({ name })}
                checked={option.correct}
                onCheckedChange={(checked) => mark(index, checked === true)}
              />
            )}
            <span className="w-5 text-center text-sm text-muted-foreground tabular">{name}</span>
            <Input
              className="min-w-36 flex-1"
              aria-label={m.exm_line({ name })}
              dir="auto"
              maxLength={1000}
              value={option.text}
              onChange={(event) => set(index, { text: event.target.value })}
            />
            {kind === "match" && (
              <Input
                className="order-1 min-w-28 max-sm:ms-7 max-sm:basis-2/3 sm:order-none sm:flex-1"
                aria-label={m.exm_line_match({ name })}
                placeholder={m.exm_line_match_hint()}
                dir="auto"
                maxLength={200}
                value={option.match ?? ""}
                onChange={(event) => set(index, { match: event.target.value })}
              />
            )}
            {kind === "statement" && (
              <Segmented
                className="order-1 max-sm:ms-7 sm:order-none"
                label={m.exm_line_truth({ name })}
                value={option.correct ? "true" : "false"}
                onChange={(value) => mark(index, value === "true")}
                options={[
                  { value: "true", label: m.exm_true() },
                  { value: "false", label: m.exm_false() },
                ]}
              />
            )}
            <MediaButton
              label={m.exm_line_picture({ name })}
              onAdd={(picture) => set(index, { picture })}
            />
            <Button
              variant="ghost"
              size="icon"
              aria-label={m.exm_line_remove({ name })}
              disabled={options.length <= lines.least}
              onClick={() => onChange(options.filter((_, i) => i !== index))}
            >
              <TrashIcon aria-hidden />
            </Button>
            {isRich(option.text) && (
              <p className="order-2 basis-full ps-7">
                <Line text={option.text} />
              </p>
            )}
            {option.picture && (
              <div className="order-2 basis-full ps-7">
                <MediaField
                  media={option.picture}
                  onChange={(picture) => set(index, { picture })}
                />
              </div>
            )}
          </div>
        );
      })}
      {options.length < lines.most && (
        <Button className="self-start" onClick={() => onChange([...options, emptyOption()])}>
          <PlusIcon aria-hidden />
          {m.exm_line_add()}
        </Button>
      )}
    </fieldset>
  );
}

const legends: Partial<Record<Kind, () => string>> = {
  choice: m.exm_options_choice,
  multiple: m.exm_options_multiple,
  statement: m.exm_options_statement,
  match: m.exm_options_match,
};
