import type { ReadingBook, TahfizhExam } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { formText } from "~/lib/form-text";
import { addDays } from "~/lib/week";

import { tahfizhApi } from "../hooks/tahfizh-api";
import { daysBack } from "../model/passage";

type Result = "passed" | "failed";
const results: { value: Result; label: string }[] = [
  { value: "passed", label: m.hafalan_passed() },
  { value: "failed", label: m.hafalan_failed() },
];
const what: { value: "juz" | "book"; label: string }[] = [
  { value: "juz", label: m.thf_exam_kind_juz() },
  { value: "book", label: m.thf_exam_kind_book() },
];
const juz = Array.from({ length: 30 }, (_, index) => ({
  value: String(index + 1),
  label: m.hafalan_juz_number({ number: formatNumber(index + 1) }),
}));

/** Records a test of one or more juz in one sitting, or of a book before the next one (0061 FR-006, FR-014). */
export function ExamSheet({
  unit,
  pupil,
  books,
  book,
  today,
  onSaved,
  onClose,
}: {
  unit: string;
  pupil: { studentId: string; studentName: string };
  books: readonly ReadingBook[];
  /** The book the pupil is ready for. */
  book?: string;
  today: string;
  onSaved: (exam: TahfizhExam) => void;
  onClose: () => void;
}) {
  const [result, setResult] = useState<Result>();
  const [kind, setKind] = useState(book ? "book" : "juz");
  const open = books.filter(({ archived }) => !archived);
  const send = (key: string, form: FormData) => {
    const number = (name: string) => Number(formText(form, name));
    if (!result) throw new FormError(m.thf_exam_result_needed());
    if (kind === "juz" && number("lastJuz") < number("firstJuz"))
      throw new FormError(m.thf_exam_backwards());
    return tahfizhApi.examine(unit, key, {
      studentId: pupil.studentId,
      ...(kind === "juz"
        ? { juz: { first: number("firstJuz"), last: number("lastJuz") } }
        : { bookId: formText(form, "bookId") }),
      heldOn: formText(form, "heldOn"),
      mark: number("mark"),
      passed: result === "passed",
      note: formText(form, "note"),
    });
  };
  return (
    <FormDialog
      title={m.thf_exam_record()}
      description={
        kind === "juz" ? `${pupil.studentName}. ${m.thf_exam_hint()}` : pupil.studentName
      }
      submit={m.thf_exam_record()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          {open.length > 0 && (
            <TapChoice
              label={m.thf_exam_kind()}
              options={what}
              value={kind === "juz" ? "juz" : "book"}
              onChange={(next) => {
                if (next) setKind(next);
                changed();
              }}
            />
          )}
          {kind === "juz" ? (
            <JuzFields errors={errors} changed={changed} />
          ) : (
            <Field label={m.thf_book()} error={errors.bookId}>
              <Select
                name="bookId"
                required
                placeholder={m.thf_book_pick()}
                defaultValue={book}
                options={open.map(({ id, name }) => ({ value: id, label: name }))}
                onValueChange={changed}
              />
            </Field>
          )}
          <Field label={m.thf_day()} error={errors.heldOn}>
            <DatePicker
              name="heldOn"
              required
              defaultValue={today}
              today={today}
              min={addDays(today, -daysBack)}
              max={today}
              onChange={changed}
            />
          </Field>
          <Field label={m.thf_exam_mark()} error={errors.mark}>
            <Input
              name="mark"
              type="number"
              inputMode="numeric"
              min={0}
              max={100}
              required
              title={m.thf_exam_mark_invalid()}
              className="w-28"
            />
          </Field>
          <TapChoice
            label={m.thf_exam_result()}
            options={results}
            value={result}
            onChange={(next) => {
              setResult(next);
              changed();
            }}
          />
          <Field label={m.thf_note()} hint={m.thf_note_hint()}>
            <Textarea name="note" maxLength={300} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

function JuzFields({
  errors,
  changed,
}: {
  errors: Readonly<Record<string, string>>;
  changed: () => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-3">
      <Field label={m.thf_exam_first()} error={errors.firstJuz}>
        <Select name="firstJuz" required options={juz} onValueChange={changed} />
      </Field>
      <Field label={m.thf_exam_last()} error={errors.lastJuz}>
        <Select name="lastJuz" required options={juz} onValueChange={changed} />
      </Field>
    </div>
  );
}
