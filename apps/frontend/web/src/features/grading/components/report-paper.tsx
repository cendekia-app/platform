import type { CardContent, ReportCard } from "@cendekia/api-client/grading";
import { formatDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Fragment, type ReactNode } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";

import { isNarrative, subjectGroups } from "../model/report";

const cell = "border doc-rule px-2 py-1 align-top";

/** A report card as the school prints it: scores and descriptions, or words only for early childhood. */
export function ReportPaper({ card }: { card: ReportCard }) {
  const c = card.content;
  const early = isNarrative(card);
  return (
    <Paper>
      <Letterhead name={c.schoolName} number={c.schoolNumber} address={c.address} />
      <h2 className="doc-text-title mt-5 text-center uppercase">
        {early ? m.rcd_title_early() : m.rcd_title()}
      </h2>
      <Identity content={c} />
      {early ? <Narratives content={c} /> : <Scores content={c} />}
      {c.cocurricular && (
        <Section title={m.rcd_cocurricular()}>
          <p className="whitespace-pre-line">{c.cocurricular}</p>
        </Section>
      )}
      {c.activities.length > 0 && (
        <Section title={m.rcd_activities()}>
          <table className="w-full border-collapse">
            <thead>
              <tr className="text-left">
                <th className={`${cell} w-2/5`}>{m.rep_activity_name()}</th>
                <th className={cell}>{m.rcd_activity_remark()}</th>
              </tr>
            </thead>
            <tbody>
              {c.activities.map(({ name, remark }) => (
                <tr key={name} className="break-inside-avoid">
                  <td className={cell}>{name}</td>
                  <td className={cell}>{remark}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Section>
      )}
      <div className="mt-4 grid break-inside-avoid grid-cols-2 gap-6">
        <Lines
          title={m.rcd_absence()}
          rows={[
            [m.rcd_sick(), m.rcd_days({ count: c.sick })],
            [m.rcd_excused(), m.rcd_days({ count: c.excused })],
            [m.rcd_unexcused(), m.rcd_days({ count: c.unexcused })],
          ]}
        />
        {(c.height !== undefined || c.weight !== undefined) && (
          <Lines
            title={m.rcd_growth()}
            rows={[
              [
                m.rcd_height(),
                c.height === undefined ? "–" : m.rcd_cm({ value: formatNumber(c.height) }),
              ],
              [
                m.rcd_weight(),
                c.weight === undefined ? "–" : m.rcd_kg({ value: formatNumber(c.weight) }),
              ],
            ]}
          />
        )}
      </div>
      {c.note && (
        <Section title={m.rcd_note()}>
          <p className="doc-rule border px-3 py-2 whitespace-pre-line">{c.note}</p>
        </Section>
      )}
      {early && (
        <Section title={m.rcd_reflection()}>
          <div className="doc-rule h-24 border" />
        </Section>
      )}
      <Signatures card={card} />
    </Paper>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="mt-4 break-inside-avoid">
      <h3 className="mb-1 font-bold">{title}</h3>
      {children}
    </section>
  );
}

function Identity({ content: c }: { content: CardContent }) {
  const left: [string, string][] = [
    [m.rcd_name(), c.name],
    [m.rcd_number(), [c.nis, c.nisn].map((n) => n || "–").join(" / ")],
    [m.rcd_school(), c.schoolName],
  ];
  const right: [string, string][] = [
    [m.rcd_class(), c.className],
    ...(c.phase ? [[m.rcd_phase(), c.phase] as [string, string]] : []),
    [m.rcd_semester(), c.semester === 1 ? m.rcd_semester_odd() : m.rcd_semester_even()],
    [m.rcd_year(), c.schoolYear],
  ];
  return (
    <div className="mt-4 mb-4 grid grid-cols-[3fr_2fr] gap-6">
      <Pairs rows={left} />
      <Pairs rows={right} />
    </div>
  );
}

const Pairs = ({ rows }: { rows: [string, string][] }) => (
  <dl className="grid grid-cols-[auto_minmax(0,1fr)] content-start gap-x-3">
    {rows.map(([label, value]) => (
      <Fragment key={label}>
        <dt>{label}</dt>
        <dd>: {value}</dd>
      </Fragment>
    ))}
  </dl>
);

function Scores({ content: c }: { content: CardContent }) {
  const groups = subjectGroups(c.subjects);
  return (
    <table className="w-full border-collapse">
      <thead>
        <tr>
          <th className={`${cell} w-[12mm] whitespace-nowrap`}>{m.rcd_no()}</th>
          <th className={`${cell} w-[46mm]`}>{m.rcd_subject()}</th>
          <th className={`${cell} w-[16mm]`}>{m.rcd_score()}</th>
          <th className={cell}>{m.rcd_reached()}</th>
        </tr>
      </thead>
      {groups.map(({ name, subjects }) => (
        <tbody key={name}>
          {groups.length > 1 && (
            <tr className="break-inside-avoid break-after-avoid">
              <th colSpan={4} scope="rowgroup" className={`${cell} text-left`}>
                {name}
              </th>
            </tr>
          )}
          {subjects.map((subject, index) => (
            <tr key={subject.name} className="break-inside-avoid">
              <td className={`${cell} text-center`}>{index + 1}</td>
              <td className={cell}>{subject.name}</td>
              <td className={`${cell} text-center`}>{subject.score ?? "–"}</td>
              <td className={`${cell} whitespace-pre-line`}>{subject.description || "–"}</td>
            </tr>
          ))}
        </tbody>
      ))}
    </table>
  );
}

const Narratives = ({ content: c }: { content: CardContent }) =>
  c.subjects.map((subject) => (
    <section key={subject.name} className="mb-4">
      <h3 className="mb-1 break-after-avoid font-bold">{subject.name}</h3>
      <p className="doc-rule border px-3 py-2 whitespace-pre-line">{subject.description || "–"}</p>
    </section>
  ));

const Lines = ({ title, rows }: { title: string; rows: [string, string][] }) => (
  <table className="w-full border-collapse self-start">
    <thead>
      <tr>
        <th colSpan={2} className={`${cell} text-left`}>
          {title}
        </th>
      </tr>
    </thead>
    <tbody>
      {rows.map(([label, value]) => (
        <tr key={label}>
          <td className={cell}>{label}</td>
          <td className={`${cell} w-[26mm]`}>{value}</td>
        </tr>
      ))}
    </tbody>
  </table>
);

function Signatures({ card }: { card: ReportCard }) {
  const { homeroom, principal } = card.content;
  const date = card.issuedOn && formatDate(new Date(card.issuedOn));
  return (
    <footer className="mt-8 grid break-inside-avoid grid-cols-2 gap-x-10 gap-y-4 text-center">
      <Sign role={m.rcd_parent()} />
      <Sign above={date} role={m.rcd_homeroom()} name={homeroom} />
      <div className="col-span-2 mx-auto w-1/2">
        <Sign above={m.rcd_known()} role={m.rcd_principal()} name={principal} />
      </div>
      {card.revision > 1 && (
        <p className="doc-text-tiny doc-muted col-span-2">
          {m.rcd_revision({ revision: card.revision })}
        </p>
      )}
    </footer>
  );
}

function Sign({ above, role, name }: { above?: string; role: string; name?: string }) {
  return (
    <div>
      <p className="min-h-[1.45em]">{above}</p>
      <p>{role}</p>
      <div className="doc-sign-space" />
      <p className="doc-rule mx-auto w-4/5 border-b font-bold">{name || "\u00a0"}</p>
    </div>
  );
}
