import type {
  Deposit,
  DepositForm,
  PupilTahfizh,
  TahfizhProgress,
} from "@cendekia/api-client/tahfizh";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { Field } from "@cendekia/ui/components/field";
import { Textarea } from "@cendekia/ui/components/textarea";
import { BookOpenTextIcon } from "@phosphor-icons/react";
import { useState } from "react";

import { FormError } from "~/api/errors";
import { FormDialog } from "~/components/forms/form-sheet";
import { TapChoice } from "~/components/forms/tap-choice";
import { formText } from "~/lib/form-text";
import { bookName, fluencyName, heardText } from "~/lib/memorisation";
import { addDays } from "~/lib/week";

import { tahfizhApi } from "../hooks/tahfizh-api";
import { daysBack, isBackwards, startAt, typedVerses } from "../model/passage";
import { readFrom, readingOf } from "../model/reading";
import { PassageFields } from "./passage-fields";
import { ReadingFields } from "./reading-fields";

export type Kind = Deposit["kind"];
type Fluency = Deposit["fluency"];

const tracks: { value: "learn" | "read"; label: string }[] = [
  { value: "learn", label: m.thf_track_learn() },
  { value: "read", label: m.thf_track_read() },
];
const kinds: { value: Kind; label: string }[] = [
  { value: "new", label: m.hafalan_kind_new() },
  { value: "revision", label: m.hafalan_kind_revision() },
  { value: "earlier", label: m.thf_kind_earlier_short() },
];
const fluencies = (["fluent", "hesitant", "repeat"] as const).map((value) => ({
  value,
  label: fluencyName[value](),
}));
const repeatHint: Partial<Record<Kind, () => string>> = {
  new: m.thf_repeat_hint,
  reading: m.thf_repeat_read_hint,
};

/** Writes down what a pupil recites or reads, starting where they stopped (0061 UX-001). */
export function DepositSheet({
  unit,
  pupil,
  kind,
  onKind,
  juz,
  books,
  today,
  onSaved,
  onOpenPupil,
  onTest,
  onClose,
}: {
  unit: string;
  pupil: PupilTahfizh;
  /** Kept by the page: a teacher hears one kind from pupil after pupil. */
  kind: Kind;
  onKind: (kind: Kind) => void;
  onSaved: () => void;
  onOpenPupil: () => void;
  /** Goes to the test of the book the pupil has read to its end. */
  onTest: (book: string) => void;
  onClose: () => void;
} & Pick<TahfizhProgress, "juz" | "books" | "today">) {
  const [fluency, setFluency] = useState<Fluency>("fluent");
  const [passage, setPassage] = useState(() => startAt(pupil.next));
  const [reading, setReading] = useState(() => readFrom(pupil.readOn));
  const earlier = kind === "earlier";
  const reads = kind === "reading";
  const before = reads ? pupil.lastRead : pupil.last;

  const send = (key: string, form: FormData) => {
    const heard = reads ? readingOf(reading) : { verses: typedVerses(passage) };
    if (heard.verses && isBackwards(heard.verses)) throw new FormError(m.thf_backwards());
    if (heard.pages && heard.pages.last < heard.pages.first)
      throw new FormError(m.thf_page_backwards());
    const deposit: DepositForm = {
      studentId: pupil.studentId,
      kind,
      fluency: earlier ? "fluent" : fluency,
      ...heard,
      heardOn: earlier ? today : formText(form, "heardOn"),
      note: formText(form, "note"),
    };
    return tahfizhApi.record(unit, key, deposit);
  };

  return (
    <FormDialog
      title={pupil.studentName}
      description={
        before
          ? m.thf_record_last({
              passage: heardText(before, books),
              fluency: fluencyName[before.fluency]().toLocaleLowerCase("id"),
            })
          : m.thf_record_first()
      }
      submit={m.thf_record()}
      send={send}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Button className="self-start pointer-coarse:min-h-11" onClick={onOpenPupil}>
            <BookOpenTextIcon aria-hidden />
            {m.thf_open()}
          </Button>
          <KindFields
            kind={kind}
            onKind={(next) => {
              onKind(next);
              changed();
            }}
          />
          {reads ? (
            <>
              <TestDue {...{ pupil, books, onTest }} />
              <ReadingFields
                value={reading}
                books={books}
                errors={errors}
                onChange={(next) => {
                  setReading(next);
                  changed();
                }}
              />
            </>
          ) : (
            <PassageFields
              value={passage}
              juz={kind === "new" ? undefined : juz}
              errors={errors}
              onChange={(next) => {
                setPassage(next);
                changed();
              }}
            />
          )}
          {!earlier && (
            <HowFields
              {...{ kind, fluency, today, changed }}
              onFluency={setFluency}
              error={errors.heardOn}
            />
          )}
          <Field label={m.thf_note()} hint={m.thf_note_hint()}>
            <Textarea name="note" maxLength={300} placeholder={m.thf_note_example()} />
          </Field>
        </>
      )}
    </FormDialog>
  );
}

/** From memory or read from a book, as the two halves of the paper record. */
function KindFields({ kind, onKind }: { kind: Kind; onKind: (kind: Kind) => void }) {
  return (
    <>
      <TapChoice
        label={m.thf_track()}
        options={tracks}
        value={kind === "reading" ? "read" : "learn"}
        onChange={(track) => track && onKind(track === "read" ? "reading" : "new")}
      />
      {kind !== "reading" && (
        <div className="flex flex-col gap-1.5">
          <TapChoice
            label={m.thf_kind()}
            options={kinds}
            value={kind}
            onChange={(next) => next && onKind(next)}
          />
          {kind === "earlier" && <Hint>{m.thf_kind_earlier_hint()}</Hint>}
        </div>
      )}
    </>
  );
}

/** How it went, and on which day. */
function HowFields({
  kind,
  fluency,
  onFluency,
  today,
  error,
  changed,
}: {
  kind: Kind;
  fluency: Fluency;
  onFluency: (fluency: Fluency) => void;
  today: string;
  error: string | undefined;
  changed: () => void;
}) {
  return (
    <>
      <div className="flex flex-col gap-1.5">
        <TapChoice
          label={m.thf_fluency()}
          options={fluencies}
          value={fluency}
          onChange={(next) => {
            if (next) onFluency(next);
            changed();
          }}
        />
        {fluency === "repeat" && <Hint>{repeatHint[kind]?.()}</Hint>}
      </div>
      <Field label={m.thf_day()} error={error}>
        <DatePicker
          name="heardOn"
          required
          defaultValue={today}
          today={today}
          min={addDays(today, -daysBack)}
          max={today}
          onChange={changed}
        />
      </Field>
    </>
  );
}

function TestDue({
  pupil,
  books,
  onTest,
}: {
  pupil: PupilTahfizh;
  books: TahfizhProgress["books"];
  onTest: (book: string) => void;
}) {
  const { page, testDue } = pupil.readOn;
  if (!page || !testDue) return null;
  return (
    <div className="flex flex-col items-start gap-2 rounded-md bg-subtle p-3 text-sm">
      <p>{m.thf_test_due({ book: bookName(page.bookId, books) })}</p>
      <Button className="pointer-coarse:min-h-11" onClick={() => onTest(page.bookId)}>
        {m.thf_test_record()}
      </Button>
    </div>
  );
}

const Hint = ({ children }: { children: string | undefined }) =>
  children && <p className="text-sm text-muted-foreground">{children}</p>;
