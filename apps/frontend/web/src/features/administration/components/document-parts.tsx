import type { DocumentHead, DocumentPupil } from "@cendekia/api-client/administration";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Fragment, type ReactNode } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";

/** What a document shows where the school recorded nothing, or where a number is still to come. */
export const blank = "…………";

/** A sheet under the letterhead of the school. */
export const OfficePaper = ({ head, children }: { head: DocumentHead; children: ReactNode }) => (
  <Paper>
    <Letterhead
      name={head.school}
      number={head.number}
      address={head.address}
      contact={head.contact}
    />
    {children}
  </Paper>
);

/** The name of a document over its number, in the middle. */
export const DocumentTitle = ({ title, number }: { title: string; number?: string }) => (
  <div className="mt-6 mb-5 text-center">
    <h2 className="doc-text-title uppercase underline">{title}</h2>
    <p>{m.ofc_doc_number({ number: number || blank })}</p>
  </div>
);

export type Row = [label: string, value: string];

/** Label, colon, value, lined up like a typed letter. */
export const Rows = ({ rows }: { rows: Row[] }) => (
  <dl className="my-3 grid grid-cols-[max-content_1fr] gap-x-6 gap-y-0.5 pl-6">
    {rows.map(([label, value]) => (
      <Fragment key={label}>
        <dt>{label}</dt>
        <dd className="flex gap-2 before:content-[':']">{value || "–"}</dd>
      </Fragment>
    ))}
  </dl>
);

export const birth = ({ birthPlace, bornOn }: DocumentPupil) =>
  [birthPlace, bornOn && formatDate(bornOn)].filter(Boolean).join(", ");

export const pupilRows = (pupil: DocumentPupil): Row[] => [
  [m.ofc_doc_name(), pupil.name],
  [m.ofc_doc_birth(), birth(pupil)],
  [m.ofc_doc_numbers(), [pupil.nis, pupil.nisn].map((number) => number || "–").join(" / ")],
];

/** Place and day, with room for the day while there is none. */
export const placeAndDay = (head: DocumentHead, date: string | undefined) =>
  [head.place, date ? formatDate(date) : blank].filter(Boolean).join(", ");

/** The principal's name under the room for their signature and the stamp. `on` is the line with place and day. */
export function PrincipalSign({ head, on }: { head: DocumentHead; on?: string }) {
  return (
    <div className="mt-8 ml-auto w-1/2 break-inside-avoid">
      {on && <p>{on}</p>}
      <p>{m.ofc_doc_principal({ school: head.school })}</p>
      <div className="doc-sign-space" />
      <p className="font-bold underline">{head.principal || blank}</p>
      {head.principalId && <p>{head.principalId}</p>}
    </div>
  );
}

/** Typed text as paragraphs: an empty line starts a new one, a single line break stays. */
export const Paragraphs = ({ text }: { text: string }) =>
  text.split(/\n\s*\n/).map((part, index) => (
    // The text of a shown document does not move, so its place names a paragraph.
    // eslint-disable-next-line react/no-array-index-key
    <p key={index} className="mt-3 text-justify whitespace-pre-line">
      {part}
    </p>
  ));
