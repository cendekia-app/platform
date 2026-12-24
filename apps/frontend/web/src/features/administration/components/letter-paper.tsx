import type { Letter } from "@cendekia/api-client/administration";
import { m } from "@cendekia/i18n/messages";

import { day } from "../model/letter";
import {
  blank,
  DocumentTitle,
  OfficePaper,
  Paragraphs,
  PrincipalSign,
  pupilRows,
  Rows,
} from "./document-parts";

/** An outgoing letter as it leaves the school. */
export const LetterPaper = ({ letter }: { letter: Letter }) => (
  <OfficePaper head={letter.head}>
    {letter.kind === "certificate" ? <Certificate letter={letter} /> : <Plain letter={letter} />}
  </OfficePaper>
);

function Plain({
  letter: { head, number, issuedOn, attachment, subject, addressee, body },
}: Props) {
  return (
    <>
      <div className="mt-5 flex items-start justify-between gap-8">
        <dl className="grid grid-cols-[max-content_1fr] gap-x-4">
          <dt>{m.ofc_doc_no()}</dt>
          <dd>: {number || blank}</dd>
          <dt>{m.ofc_attachment()}</dt>
          <dd>: {attachment || "–"}</dd>
          <dt>{m.ofc_subject()}</dt>
          <dd>: {subject}</dd>
        </dl>
        <p className="shrink-0">
          {[head.place, issuedOn ? day(issuedOn) : blank].filter(Boolean).join(", ")}
        </p>
      </div>
      <p className="mt-6 whitespace-pre-line">{m.ofc_doc_to({ addressee })}</p>
      <div className="mt-3">
        <Paragraphs text={body} />
      </div>
      <PrincipalSign head={head} date={issuedOn} />
    </>
  );
}

type Props = { letter: Letter };

function Certificate({ letter: { head, number, issuedOn, subject, pupil, body } }: Props) {
  return (
    <>
      <DocumentTitle title={subject} number={number} />
      <p className="text-justify">{m.ofc_doc_states({ school: head.school })}</p>
      {pupil && <Rows rows={[...pupilRows(pupil), [m.ofc_doc_class(), pupil.className]]} />}
      <Paragraphs text={body} />
      <PrincipalSign head={head} date={issuedOn} />
    </>
  );
}
