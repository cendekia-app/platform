import type { ChildInternship, InternshipEntryStatus } from "@cendekia/api-client/vocational";
import { m } from "@cendekia/i18n/messages";
import { ChoiceGroup, ChoiceItem } from "@cendekia/ui/components/choice-group";
import { Field } from "@cendekia/ui/components/field";
import { Select } from "@cendekia/ui/components/select";
import { Textarea } from "@cendekia/ui/components/textarea";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";

import { FormSheet } from "~/components/forms/form-sheet";
import { shortDay } from "~/lib/day-text";
import { formText } from "~/lib/form-text";
import { entryStatuses } from "~/lib/vocational";

import { childVocationalQuery, writeJournal } from "../hooks/child-api";

const statuses = Object.keys(entryStatuses) as InternshipEntryStatus[];

/** The pupil writes one day of their internship, today unless they pick another (0066 FR-006, UX-002). */
export function JournalSheet({
  child,
  internship: { partner, writable, journal },
  onSaved,
  onClose,
}: {
  child: string;
  internship: ChildInternship;
  onSaved: () => void;
  onClose: () => void;
}) {
  const client = useQueryClient();
  const entryOf = (day: string) => journal.find((entry) => entry.day === day);
  const [day, setDay] = useState(writable[0] ?? "");
  const [status, setStatus] = useState<InternshipEntryStatus>(entryOf(day)?.status ?? "present");
  const written = entryOf(day);
  return (
    <FormSheet
      title={m.pkl_journal_write()}
      description={partner}
      submit={m.pkl_journal_save()}
      send={async (_, form) => {
        await writeJournal(child, day, { status, text: formText(form, "text") }, written?.version);
        // The sheet closes once the saved day is back, so opening it again never starts from the older page.
        await client.invalidateQueries({ queryKey: childVocationalQuery(child).queryKey });
      }}
      onSaved={onSaved}
      onClose={onClose}
    >
      {(errors, changed) => (
        <>
          <Field label={m.pkl_journal_day()} hint={m.pkl_journal_day_hint()}>
            <Select
              value={day}
              options={writable.map((value) => ({
                value,
                label: shortDay(value),
                hint: entryOf(value) && m.pkl_journal_filled(),
              }))}
              onValueChange={(next) => {
                setDay(next);
                setStatus(entryOf(next)?.status ?? "present");
                changed();
              }}
            />
          </Field>
          <Field label={m.pkl_journal_status()}>
            <ChoiceGroup
              className="grid grid-cols-3"
              value={status}
              onValueChange={(next) => {
                setStatus(next as InternshipEntryStatus);
                changed();
              }}
            >
              {statuses.map((value) => (
                <ChoiceItem key={value} value={value}>
                  {entryStatuses[value].name()}
                </ChoiceItem>
              ))}
            </ChoiceGroup>
          </Field>
          <Field
            label={status === "present" ? m.pkl_journal_text() : m.pkl_journal_why()}
            error={errors.text}
          >
            <Textarea
              key={day}
              name="text"
              required
              maxLength={1000}
              defaultValue={written?.text}
            />
          </Field>
        </>
      )}
    </FormSheet>
  );
}
