import { m } from "@cendekia/i18n/messages";
import { Textarea } from "@cendekia/ui/components/textarea";

import type { EntryProps } from "./score-table";

/** A subject reported in words: one text per pupil. */
export function NarrativeList({ scores, editable, pupils }: Omit<EntryProps, "onPupil">) {
  return (
    <>
      {editable && (
        <p className="border-b px-5 py-3 text-sm text-muted-foreground">{m.grd_narrative_hint()}</p>
      )}
      <ul className="@container flex flex-col divide-y">
        {pupils.map((pupil) => {
          const text = scores.words[pupil.studentId] ?? pupil.description;
          return (
            <li
              key={pupil.studentId}
              className="grid gap-2 px-5 py-4 text-sm @2xl:grid-cols-[13rem_minmax(0,1fr)] @2xl:gap-5"
            >
              <span className="font-medium @2xl:pt-2">{pupil.name}</span>
              {editable ? (
                <Textarea
                  aria-label={m.grd_narrative_of({ name: pupil.name })}
                  maxLength={4000}
                  value={text}
                  onChange={(event) => scores.write(pupil, event.target.value)}
                />
              ) : (
                <p className="max-w-prose whitespace-pre-line @2xl:pt-2">
                  {text || <span className="text-muted-foreground">{m.grd_none()}</span>}
                </p>
              )}
            </li>
          );
        })}
      </ul>
    </>
  );
}
