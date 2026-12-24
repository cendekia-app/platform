import type { CardContent, ReportCard } from "@cendekia/api-client/grading";
import { formatDate, formatHijri, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Fragment } from "react";

import { Arabic } from "~/components/documents/paper";
import { usePageFooter } from "~/hooks/use-page-footer";
import { mannerRows } from "~/lib/diniyah";
import type { HijriOf } from "~/lib/hijri";

import { isNarrative, subjectGroups } from "../model/report";
import { DiniyahScores } from "./diniyah-scores";
import { Box, Lines } from "./paper-parts";

/** A report card laid out like the one e-Rapor prints: scores and descriptions, or words only for early childhood. */
export function ReportPaper({ card, hijriOf }: { card: ReportCard; hijriOf: HijriOf }) {
  const c = card.content;
  const early = isNarrative(card);
  const owner = [c.className, c.name, c.nis].filter(Boolean).join(" | ");
  const page = usePageFooter(owner, m.rcd_page());
  return (
    <article className="doc-sheet doc-a4 doc-report wrap-anywhere" style={{ page }}>
      <div className="doc-report-frame">
        <header className="doc-report-head">
          <Identity content={c} />
        </header>
        <h2>{c.diniyah ? m.mdt_title() : early ? m.rcd_title_early() : m.rcd_title()}</h2>
        {c.diniyah ? <DiniyahBody content={c} /> : <NationalBody content={c} early={early} />}
        <Signatures card={card} hijriOf={hijriOf} />
      </div>
      <footer className="doc-report-foot" aria-hidden>
        <span>{owner}</span>
      </footer>
    </article>
  );
}

const NationalBody = ({ content: c, early }: { content: CardContent; early: boolean }) => (
  <div className="flex flex-col gap-3">
    {early ? <Narratives content={c} /> : <Scores content={c} />}
    <Box title={m.rcd_cocurricular()} tall>
      {c.cocurricular}
    </Box>
    <Activities content={c} />
    <div className="grid break-inside-avoid grid-cols-[1fr_2fr] gap-3">
      <Absences content={c} />
      <Box title={m.rcd_note()}>{c.note}</Box>
    </div>
    <Growth content={c} />
    <Box title={m.rcd_response()} tall />
  </div>
);

/** What the ministry's sample for an MDT shows; activities and growth only when the school wrote them down. */
const DiniyahBody = ({ content: c }: { content: CardContent }) => (
  <div className="flex flex-col gap-3">
    <DiniyahScores content={c} />
    <div className="grid break-inside-avoid grid-cols-2 gap-3">
      <Lines title={m.mdt_manners()} rows={mannerRows(c)} />
      <Absences content={c} />
    </div>
    {c.activities.length > 0 && <Activities content={c} />}
    <Growth content={c} />
    <Box title={m.rcd_note()} tall>
      {c.note}
    </Box>
  </div>
);

function Identity({ content: c }: { content: CardContent }) {
  const rows: [string, string][] = [
    [m.rcd_pupil(), c.name],
    [m.rcd_class(), c.className],
    [m.rcd_number(), [c.nis, c.nisn].map((n) => n || "–").join(" / ")],
    ...(c.diniyah ? [] : [[m.rcd_phase(), c.phase || "–"] as [string, string]]),
    [m.rcd_school(), c.schoolName],
    [m.rcd_semester(), String(c.semester)],
    [m.rcd_address(), c.address || "–"],
    [m.rcd_year(), c.schoolYear],
  ];
  return (
    <dl>
      {rows.map(([label, value]) => (
        <Fragment key={label}>
          <dt>{label}</dt>
          <dd>{value}</dd>
        </Fragment>
      ))}
    </dl>
  );
}

const Scores = ({ content: c }: { content: CardContent }) => (
  <table>
    <thead>
      <tr>
        <th className="w-[8mm]">{m.rcd_no()}</th>
        <th className="w-[42mm]">{m.rcd_subject()}</th>
        <th className="w-[21mm] whitespace-nowrap">{m.rcd_score()}</th>
        <th>{m.rcd_reached()}</th>
      </tr>
    </thead>
    {subjectGroups(c.subjects).map(({ name, subjects }) => (
      <tbody key={name}>
        <tr className="break-inside-avoid break-after-avoid">
          <th colSpan={4} scope="rowgroup">
            {name}
          </th>
        </tr>
        {subjects.map((subject, index) => (
          <tr key={subject.name} className="break-inside-avoid">
            <td className="text-center">{index + 1}</td>
            <td>
              {subject.name}
              {subject.nameArabic && <Arabic>{subject.nameArabic}</Arabic>}
            </td>
            <td className="text-center">{subject.score ?? "–"}</td>
            <td className="doc-report-text">{subject.description || "–"}</td>
          </tr>
        ))}
      </tbody>
    ))}
  </table>
);

const Narratives = ({ content: c }: { content: CardContent }) =>
  c.subjects.map((subject) => (
    <Box key={subject.name} title={subject.name} tall>
      {subject.description}
    </Box>
  ));

const Activities = ({ content: c }: { content: CardContent }) => (
  <table className="break-inside-avoid">
    <thead>
      <tr>
        <th className="w-[8mm]">{m.rcd_no()}</th>
        <th className="w-[48mm]">{m.rcd_activities()}</th>
        <th>{m.rcd_activity_remark()}</th>
      </tr>
    </thead>
    <tbody>
      {(c.activities.length > 0 ? c.activities : [{ name: "–", remark: "–" }]).map(
        ({ name, remark }, index) => (
          <tr key={name}>
            <td className="text-center">{index + 1}</td>
            <td>{name}</td>
            <td className="doc-report-text">{remark || "–"}</td>
          </tr>
        ),
      )}
    </tbody>
  </table>
);

const Absences = ({ content: c }: { content: CardContent }) => (
  <Lines
    title={m.rcd_absence()}
    rows={[
      [m.rcd_sick(), m.rcd_days({ count: c.sick })],
      [m.rcd_excused(), m.rcd_days({ count: c.excused })],
      [m.rcd_unexcused(), m.rcd_days({ count: c.unexcused })],
    ]}
  />
);

/** e-Rapor has no place for height and weight, so they print only when the school measured them. */
function Growth({ content: { height, weight } }: { content: CardContent }) {
  if (height === undefined && weight === undefined) return null;
  return (
    <div className="grid break-inside-avoid grid-cols-[1fr_2fr] gap-3">
      <Lines
        title={m.rcd_growth()}
        rows={[
          [m.rcd_height(), height === undefined ? "–" : m.rcd_cm({ value: formatNumber(height) })],
          [m.rcd_weight(), weight === undefined ? "–" : m.rcd_kg({ value: formatNumber(weight) })],
        ]}
      />
    </div>
  );
}

function Signatures({ card, hijriOf }: { card: ReportCard; hijriOf: HijriOf }) {
  const { homeroom, homeroomId, principal, principalId, place } = card.content;
  const date = card.issuedOn && formatDate(new Date(card.issuedOn));
  const hijri = card.issuedOn && hijriOf(card.issuedOn);
  return (
    <div className="mt-5 grid break-inside-avoid grid-cols-3 gap-x-6 text-center">
      <Sign role={m.rcd_parent()} />
      <Sign role={m.rcd_principal()} name={principal} number={principalId} />
      <Sign
        above={date && [place, date].filter(Boolean).join(", ")}
        also={hijri ? formatHijri(hijri) : undefined}
        role={m.rcd_homeroom()}
        name={homeroom}
        number={homeroomId}
      />
      {card.revision > 1 && (
        <p className="doc-muted col-span-3 mt-4 text-left">
          {m.rcd_revision({ revision: card.revision })}
        </p>
      )}
    </div>
  );
}

function Sign({
  above,
  also,
  role,
  name,
  number,
}: {
  above?: string;
  /** The same day in the Hijri calendar. */
  also?: string;
  role: string;
  name?: string;
  number?: string;
}) {
  return (
    <div>
      <p className="min-h-[1.3em]">{above}</p>
      {also && <p>{also}</p>}
      <p>{role}</p>
      <div className="doc-sign-space" />
      {name ? (
        <p className="font-bold underline">{name}</p>
      ) : (
        <p className="doc-rule mx-auto w-4/5 border-b border-dotted">{"\u00a0"}</p>
      )}
      <p className="min-h-[1.3em]">{number}</p>
    </div>
  );
}
