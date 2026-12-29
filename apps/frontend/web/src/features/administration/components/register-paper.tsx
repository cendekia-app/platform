import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ReactNode } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";
import { answered, labelOf } from "~/lib/biodata";

import type { RegisterRecord } from "../hooks/office-api";
import { showMark } from "../model/marks";
import { eventLabel, registerMarks, relationshipLabel } from "../model/register";
import { Rows } from "./document-parts";

type School = { name: string; number: string; address: string };

/** One pupil's page of the master register, from the records the school keeps anyway. */
export function RegisterPaper({ school, record }: { school: School; record: RegisterRecord }) {
  const { pupil, guardians, statuses, classes, cards, graduation, biodata } = record;
  const current = guardians.filter(({ endedAt }) => !endedAt);
  const marks = registerMarks(cards);
  return (
    <Paper>
      <Letterhead {...school} />
      <h2 className="doc-text-title mt-5 text-center uppercase">{m.ofc_register_title()}</h2>
      <Section title={m.ofc_register_pupil()}>
        <Rows
          rows={[
            [m.ofc_doc_name(), pupil.fullName],
            [
              m.ofc_doc_numbers(),
              // A role without the check status gets no NISN either, so a dash would say that there is none.
              `${pupil.nis || "–"} / ${pupil.nisn || (pupil.identityStatus ? "–" : m.ofc_nisn_withheld())}`,
            ],
            [
              m.ofc_doc_birth(),
              [pupil.birthPlace, formatDate(pupil.birthDate)].filter(Boolean).join(", "),
            ],
            [m.staff_gender(), pupil.gender === "male" ? m.staff_male() : m.staff_female()],
            [m.pupil_address(), pupil.address ?? ""],
            [m.pupil_origin(), pupil.originSchoolName ?? ""],
          ]}
        />
      </Section>
      {biodata
        .filter(({ answers }) => answers.length > 0)
        .map((part) => (
          <Section key={part.key} title={labelOf(part)}>
            <Rows rows={answered(part).map(({ label, value }) => [label, value])} />
          </Section>
        ))}
      <Section title={m.ofc_register_guardians()} empty={!current.length && m.family_none()}>
        <table className="doc-table">
          <thead>
            <tr>
              <th>{m.ofc_doc_name()}</th>
              <th className="w-[45mm]">{m.ofc_register_relation()}</th>
            </tr>
          </thead>
          <tbody>
            {current.map((one) => (
              <tr key={one.id}>
                <th scope="row">{one.guardianName || "–"}</th>
                <td>{relationshipLabel[one.relationship]()}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </Section>
      <Section title={m.student_statuses()} empty={!statuses.length && m.student_no_status()}>
        <table className="doc-table">
          <thead>
            <tr>
              <th className="w-[45mm]">{m.aff_date()}</th>
              <th>{m.student_status()}</th>
              <th className="w-[60mm]">{m.student_destination()}</th>
            </tr>
          </thead>
          <tbody>
            {statuses.toReversed().map((one) => (
              <tr key={one.id}>
                <td>{formatDate(one.effectiveOn)}</td>
                <td>{eventLabel[one.event]()}</td>
                <td>{one.destinationSchoolName ?? "–"}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </Section>
      <Section title={m.student_classes()} empty={!classes.length && m.student_no_class()}>
        <table className="doc-table">
          <thead>
            <tr>
              <th>{m.ofc_school_year()}</th>
              <th className="w-[30mm]">{m.rcd_semester()}</th>
              <th className="w-[35mm]">{m.pupil_class()}</th>
              <th className="w-[45mm]">{m.ofc_register_since()}</th>
            </tr>
          </thead>
          <tbody>
            {classes.toReversed().map((one) => (
              <tr key={one.enrolmentId}>
                <td>{one.schoolYearName}</td>
                <td className="text-center">{one.semesterNumber}</td>
                <td>{one.classGroupName}</td>
                <td>{formatDate(one.effectiveFrom)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </Section>
      <Section
        title={m.ofc_register_marks()}
        empty={!marks.terms.length && m.ofc_register_no_marks()}
      >
        <Marks {...marks} />
      </Section>
      <Section title={m.nav_graduation()} empty={!graduation && m.ofc_register_not_graduated()}>
        {graduation && (
          <Rows
            rows={[
              [m.ofc_school_year(), graduation.schoolYear],
              [m.ofc_doc_graduated_on(), formatDate(graduation.decidedOn)],
              [m.ofc_register_letter(), graduation.letterNumber],
              [m.ofc_register_transcript(), graduation.transcriptNumber],
              [m.ofc_diploma(), graduation.diplomaNumber ?? ""],
              [
                m.ofc_average(),
                graduation.average === undefined ? "" : showMark(graduation.average),
              ],
            ]}
          />
        )}
      </Section>
    </Paper>
  );
}

const Section = ({
  title,
  empty,
  children,
}: {
  title: string;
  /** What to print in place of the rows when there are none. */
  empty?: string | false;
  children: ReactNode;
}) => (
  <section className="mt-5">
    <h3 className="mb-1.5 break-after-avoid font-bold">{title}</h3>
    {empty ? <p>{empty}</p> : children}
  </section>
);

const Marks = ({ terms, rows }: ReturnType<typeof registerMarks>) => (
  <table className="doc-table">
    <thead>
      <tr>
        <th>{m.rcd_subject()}</th>
        {terms.map(({ schoolYear, semester, className }) => (
          <th key={`${schoolYear} ${semester}`} className="doc-text-tiny">
            {schoolYear}
            <br />
            {m.ofc_register_term({ semester, className })}
          </th>
        ))}
      </tr>
    </thead>
    <tbody>
      {rows.map(({ subject, scores }) => (
        <tr key={subject}>
          <th scope="row">{subject}</th>
          {terms.map(({ schoolYear, semester }, index) => (
            <td key={`${schoolYear} ${semester}`} className="text-center">
              {scores[index] ?? "–"}
            </td>
          ))}
        </tr>
      ))}
      {(
        [
          [m.rcd_sick(), "sick"],
          [m.rcd_excused(), "excused"],
          [m.rcd_unexcused(), "unexcused"],
        ] as const
      ).map(([label, count]) => (
        <tr key={count}>
          <th scope="row">{m.ofc_register_days({ what: label })}</th>
          {terms.map((term) => (
            <td key={`${term.schoolYear} ${term.semester}`} className="text-center">
              {term[count]}
            </td>
          ))}
        </tr>
      ))}
    </tbody>
  </table>
);
