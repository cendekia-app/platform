import type { Graduate, Graduation } from "@cendekia/api-client/administration";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { graduatesOf } from "../model/graduation";
import { showMark } from "../model/marks";
import {
  birth,
  blank,
  DocumentTitle,
  OfficePaper,
  placeAndDay,
  PrincipalSign,
  pupilRows,
  Rows,
} from "./document-parts";

const markText = (hundredths: number | undefined) =>
  hundredths === undefined ? "–" : showMark(hundredths);

/** A document that was issued again says so under its number. */
const Corrected = ({ g }: { g: Graduation }) =>
  g.revision > 1 && <p className="-mt-4 mb-5 text-center">{m.ofc_doc_corrected()}</p>;

/** The decision with the graduates in its attachment, by class and name. Nobody who did not graduate is named. */
export function DecisionPaper({ g }: { g: Graduation }) {
  const { head, number, schoolYear: year, decidedOn } = g;
  const { school } = head;
  const graduates = graduatesOf(g);
  return (
    <>
      <OfficePaper head={head}>
        <div className="mt-6 mb-6 text-center font-bold uppercase">
          <p>{m.ofc_sk_title({ school })}</p>
          <p>{m.ofc_doc_number({ number: number || blank })}</p>
          <p className="my-2">{m.ofc_sk_about()}</p>
          <p>{m.ofc_sk_subject({ year })}</p>
        </div>
        <Corrected g={g} />
        <Clauses
          items={[
            [m.ofc_sk_considering(), [m.ofc_sk_because_done(), m.ofc_sk_because_decide()]],
            [m.ofc_sk_recalling(), [m.ofc_sk_law()]],
          ]}
        />
        <p className="my-4 text-center font-bold uppercase">{m.ofc_sk_decides()}</p>
        <Clauses
          items={[
            [m.ofc_sk_first(), [m.ofc_sk_first_text({ school, year })]],
            [m.ofc_sk_second(), [m.ofc_sk_second_text()]],
            [m.ofc_sk_third(), [m.ofc_sk_third_text()]],
          ]}
        />
        <PrincipalSign head={head} on={placeAndDay(head, decidedOn)} />
      </OfficePaper>
      <OfficePaper head={head}>
        <p className="mt-5 font-bold">{m.ofc_sk_attachment({ school })}</p>
        <Rows
          rows={[
            [m.ofc_doc_no(), number || blank],
            [m.aff_date(), formatDate(decidedOn)],
          ]}
        />
        <table className="doc-table mt-3">
          <thead>
            <tr>
              <th className="w-[10mm]">{m.rcd_no()}</th>
              <th>{m.ofc_doc_name()}</th>
              <th className="w-[28mm]">{m.pupil_nis()}</th>
              <th className="w-[30mm]">{m.pupil_nisn()}</th>
              <th className="w-[26mm]">{m.pupil_class()}</th>
            </tr>
          </thead>
          <tbody>
            {graduates.map(({ pupil }, index) => (
              <tr key={pupil.id}>
                <td className="text-center">{index + 1}</td>
                <th scope="row">{pupil.name}</th>
                <td>{pupil.nis || "–"}</td>
                <td>{pupil.nisn || "–"}</td>
                <td>{pupil.className}</td>
              </tr>
            ))}
          </tbody>
        </table>
        <PrincipalSign head={head} on={placeAndDay(head, decidedOn)} />
      </OfficePaper>
    </>
  );
}

/** A heading on the left and its points, lettered when there are several. */
const Clauses = ({ items }: { items: [string, string[]][] }) => (
  <dl className="flex flex-col gap-2">
    {items.map(([label, points]) => (
      <div key={label} className="grid grid-cols-[26mm_1fr]">
        <dt>{label}</dt>
        <dd className="flex gap-2 text-justify before:content-[':']">
          {points.length > 1 ? (
            <ol className="doc-list-alpha flex-1 pl-5">
              {points.map((point) => (
                <li key={point}>{point}</li>
              ))}
            </ol>
          ) : (
            <span className="flex-1">{points[0]}</span>
          )}
        </dd>
      </div>
    ))}
  </dl>
);

type Of = { g: Graduation; one: Graduate };

/** The letter a graduate uses until the diploma exists. */
export function GraduateLetterPaper({ g, one }: Of) {
  const { head, schoolYear: year, decidedOn, number } = g;
  const { school } = head;
  return (
    <OfficePaper head={head}>
      <DocumentTitle title={m.ofc_skl_title()} number={one.letterNumber} />
      <Corrected g={g} />
      <p className="text-justify">{m.ofc_doc_states({ school })}</p>
      <Rows rows={pupilRows(one.pupil)} />
      <p>{m.ofc_skl_declared()}</p>
      <p className="doc-text-title my-4 text-center uppercase">{m.ofc_graduated()}</p>
      <p className="text-justify">
        {m.ofc_skl_from({
          school,
          year,
          number: number || blank,
          date: formatDate(decidedOn),
          average: markText(one.average),
        })}
      </p>
      <p className="mt-3 text-justify">{m.ofc_skl_until()}</p>
      <PrincipalSign head={head} on={placeAndDay(head, decidedOn)} />
    </OfficePaper>
  );
}

/** The transcript: every subject with its mark on two decimals. */
export function TranscriptPaper({ g, one }: Of) {
  const { head, subjects, decidedOn, issuedOn } = g;
  return (
    <OfficePaper head={head}>
      <DocumentTitle title={m.ofc_transcript_title()} number={one.transcriptNumber} />
      <Corrected g={g} />
      <Rows
        rows={[
          [m.rcd_school(), head.school],
          [m.ofc_doc_npsn(), head.number],
          [m.ofc_doc_name(), one.pupil.name],
          [m.ofc_doc_birth(), birth(one.pupil)],
          [m.pupil_nisn(), one.pupil.nisn],
          [m.ofc_diploma(), one.diplomaNumber || blank],
          [m.ofc_doc_graduated_on(), formatDate(decidedOn)],
        ]}
      />
      <table className="doc-table mt-2">
        <thead>
          <tr>
            <th className="w-[10mm]">{m.rcd_no()}</th>
            <th>{m.rcd_subject()}</th>
            <th className="w-[30mm]">{m.ofc_mark()}</th>
          </tr>
        </thead>
        <tbody>
          {subjects.map((name, column) => (
            <tr key={name}>
              <td className="text-center">{column + 1}</td>
              <th scope="row">{name}</th>
              <td className="text-center">{markText(one.marks[column]?.hundredths)}</td>
            </tr>
          ))}
          <tr className="font-bold">
            <td colSpan={2} className="text-right">
              {m.ofc_average()}
            </td>
            <td className="text-center">{markText(one.average)}</td>
          </tr>
        </tbody>
      </table>
      <PrincipalSign head={head} on={placeAndDay(head, issuedOn)} />
    </OfficePaper>
  );
}
