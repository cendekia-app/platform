import type { Goal, ReadingBook } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { useState } from "react";

import { AskDialog } from "~/components/forms/ask-dialog";
import { FormDialog } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { formText } from "~/lib/form-text";

import { tahfizhApi } from "../hooks/tahfizh-api";
import { type Passage, typedVerses, wholeSurahs } from "../model/passage";
import { PassageFields } from "./passage-fields";
import { PageField } from "./reading-fields";

type Part = "learn" | "read" | "both";
const parts: { value: Part; label: string }[] = [
  { value: "learn", label: m.thf_track_learn() },
  { value: "read", label: m.thf_track_read() },
  { value: "both", label: m.thf_goal_both() },
];
type ReadDraft = { bookId: string; page?: number };
/** Most schools begin with the short surahs, from the last one back. */
const usual: Passage = wholeSurahs(114, 93);

/** What pupils aim for by a day: surahs by heart, a page of a book, or both. One goal for all who are named (0061 FR-007). */
export function GoalSheet({
  unit,
  pupils,
  goal,
  books,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  pupils: readonly { id: string; name: string }[];
  /** What the only pupil has now. */
  goal?: Goal;
  books: readonly ReadingBook[];
  today: string;
  onSaved: (text: string) => void;
  onClose: () => void;
}) {
  const open = books.filter(({ archived }) => !archived);
  const [part, setPart] = useState<Part>(partOf(goal));
  const [passage, setPassage] = useState<Passage>(goal?.learn ?? usual);
  const kept = open.some(({ id }) => id === goal?.read?.bookId) ? goal?.read : undefined;
  const [read, setRead] = useState<ReadDraft>(kept ?? { bookId: open[0]?.id ?? "" });
  const [removing, remove] = useState(false);
  const ids = pupils.map(({ id }) => id);
  const about =
    pupils.length === 1 && pupils[0]
      ? pupils[0].name
      : m.thf_goal_pupils({ count: formatNumber(pupils.length) });
  const send = (_: string, form: FormData) =>
    tahfizhApi.aim(unit, ids, {
      ...(part !== "read" && { learn: typedVerses(passage) }),
      ...(part !== "learn" && { read: { bookId: read.bookId, page: read.page ?? 0 } }),
      by: formText(form, "by"),
    });
  return (
    <FormDialog
      title={m.thf_goal_set()}
      description={about}
      submit={m.thf_goal_set()}
      send={send}
      onSaved={() => onSaved(m.thf_goal_saved())}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {open.length > 0 && (
            <TapChoice
              label={m.thf_goal_parts()}
              options={parts}
              value={part}
              onChange={(next) => {
                if (next) setPart(next);
                changed();
              }}
            />
          )}
          {part !== "read" && (
            <div className="flex flex-col gap-3">
              <PassageFields
                whole
                value={passage}
                errors={errors}
                onChange={(next) => {
                  setPassage(next);
                  changed();
                }}
              />
              <p className="text-sm text-muted-foreground">{m.thf_goal_order_hint()}</p>
            </div>
          )}
          {part !== "learn" && (
            <ReadFields
              books={open}
              value={read}
              error={errors.page}
              onChange={(next) => {
                setRead(next);
                changed();
              }}
            />
          )}
          <Field label={m.thf_goal_by()} error={errors.by}>
            <DatePicker
              name="by"
              required
              defaultValue={goal?.by}
              today={today}
              min={today}
              onChange={changed}
            />
          </Field>
          {goal && (
            <Button
              variant="ghost"
              className="self-start pointer-coarse:min-h-11"
              onClick={() => remove(true)}
            >
              {m.thf_goal_remove()}
            </Button>
          )}
          {removing && (
            <AskDialog
              title={m.thf_goal_remove()}
              about={about}
              action={m.thf_goal_remove()}
              send={() => tahfizhApi.aim(unit, ids)}
              onDone={() => onSaved(m.thf_goal_removed())}
              onClose={() => remove(false)}
            />
          )}
        </>
      )}
    </FormDialog>
  );
}

/** The page of a book that pupils should have reached. */
function ReadFields({
  books,
  value,
  error,
  onChange,
}: {
  books: readonly ReadingBook[];
  value: ReadDraft;
  error: string | undefined;
  onChange: (value: ReadDraft) => void;
}) {
  return (
    <div className="grid grid-cols-[minmax(0,1fr)_8rem] items-start gap-3">
      <Field label={m.thf_book()}>
        <Select
          value={value.bookId}
          options={books.map(({ id, name }) => ({ value: id, label: name }))}
          onValueChange={(bookId) => onChange({ bookId })}
        />
      </Field>
      <PageField
        name="page"
        label={m.thf_page_to()}
        most={books.find(({ id }) => id === value.bookId)?.pages ?? 1}
        value={value.page}
        error={error}
        onChange={(page) => onChange({ bookId: value.bookId, ...(page && { page }) })}
      />
    </div>
  );
}

function partOf(goal: Goal | undefined): Part {
  if (!goal?.read) return "learn";
  return goal.learn ? "both" : "read";
}
