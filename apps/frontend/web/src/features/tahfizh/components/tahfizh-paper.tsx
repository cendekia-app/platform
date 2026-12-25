import type { JuzState, StudentTahfizh } from "@cendekia/api-client/tahfizh";
import { formatHijri, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Fragment, type ReactNode } from "react";

import { Arabic, Letterhead, Paper } from "~/components/documents/paper";
import { plainDay } from "~/lib/day-text";
import type { HijriOf } from "~/lib/hijri";
import { examText, sharePercent } from "~/lib/memorisation";
import { passageText, surahOf } from "~/lib/mushaf";

const cell = "border doc-rule px-2 py-1 align-top";

/** What a school gives the family at the end of a term: juz begun or complete, exams and two signatures (0061 FR-010). */
export function TahfizhPaper({
  school,
  pupil,
  hijriOf,
}: {
  school: { name: string; number: string; address: string };
  pupil: StudentTahfizh;
  hijriOf: HijriOf;
}) {
  const begun = pupil.juz.filter(({ memorised }) => memorised > 0);
  const exams = pupil.exams.filter(({ voidReason }) => voidReason === undefined);
  return (
    <Paper>
      <Letterhead {...school} />
      <h2 className="doc-text-title mt-5 text-center uppercase">{m.thf_paper_title()}</h2>
      <Identity pupil={pupil} hijriOf={hijriOf} />
      {begun.length === 0 ? <p>{m.thf_paper_none()}</p> : <Juz items={begun} />}
      {exams.length > 0 && (
        <Table
          title={m.hafalan_exams()}
          head={[
            m.thf_paper_juz(),
            m.thf_paper_exam_day(),
            m.thf_paper_exam_mark(),
            m.thf_paper_exam_result(),
          ]}
        >
          {exams.map((exam) => (
            <tr key={exam.id} className="break-inside-avoid">
              <td className={cell}>{examText(exam)}</td>
              <td className={cell}>{plainDay(exam.heldOn)}</td>
              <td className={cell}>{formatNumber(exam.mark)}</td>
              <td className={cell}>{exam.passed ? m.hafalan_passed() : m.hafalan_failed()}</td>
            </tr>
          ))}
        </Table>
      )}
      <p className="doc-text-small mt-3">{m.thf_paper_basis()}</p>
      <footer className="mt-8 grid break-inside-avoid grid-cols-2 gap-10 text-center">
        <Sign role={m.thf_paper_guardian()} />
        <Sign role={m.thf_paper_teacher()} name={pupil.teacherName} />
      </footer>
    </Paper>
  );
}

function Identity({ pupil, hijriOf }: { pupil: StudentTahfizh; hijriOf: HijriOf }) {
  const hijri = hijriOf(pupil.today);
  const rows = [
    [m.thf_paper_name(), pupil.studentName],
    [m.thf_paper_circle(), pupil.halaqah?.name ?? "–"],
    [
      m.thf_paper_day(),
      [plainDay(pupil.today), hijri && formatHijri(hijri)].filter(Boolean).join(" / "),
    ],
    [m.hafalan_juz(), m.hafalan_juz_count({ count: formatNumber(pupil.completeJuz) })],
    [m.hafalan_verses(), formatNumber(pupil.verses)],
    ...(pupil.goal
      ? [
          [
            m.hafalan_goal(),
            m.hafalan_goal_by({
              count: formatNumber(pupil.goal.juz),
              date: plainDay(pupil.goal.by),
            }),
          ],
        ]
      : []),
  ];
  return (
    <dl className="mt-4 mb-4 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3">
      {rows.map(([label, value]) => (
        <Fragment key={label}>
          <dt>{label}</dt>
          <dd>: {value}</dd>
        </Fragment>
      ))}
    </dl>
  );
}

function Juz({ items }: { items: readonly JuzState[] }) {
  return (
    <Table
      title={m.hafalan_map()}
      head={[m.thf_paper_juz(), m.thf_paper_surahs(), m.thf_paper_known(), m.thf_revised()]}
    >
      {items.map((state) => (
        <tr key={state.juz} className="break-inside-avoid">
          <td className={`${cell} text-center`}>{formatNumber(state.juz)}</td>
          <td className={cell}>
            <Arabic>{arabicNames(state)}</Arabic>
            {passageText(state.first, state.last)}
          </td>
          <td className={cell}>{formatNumber(sharePercent(state))}%</td>
          <td className={cell}>{state.revisedOn ? plainDay(state.revisedOn) : "–"}</td>
        </tr>
      ))}
    </Table>
  );
}

/** The surahs a juz runs through: the first and the last, or the one it lies in. */
const arabicNames = ({ first, last }: JuzState) =>
  [...new Set([first.surah, last.surah])].map((number) => surahOf(number)?.arabic).join(" – ");

const Table = ({
  title,
  head,
  children,
}: {
  title: string;
  head: string[];
  children: ReactNode;
}) => (
  <section className="mt-4">
    <h3 className="mb-1 break-after-avoid font-bold">{title}</h3>
    <table className="w-full border-collapse">
      <thead>
        <tr className="text-left">
          {head.map((label) => (
            <th key={label} className={cell}>
              {label}
            </th>
          ))}
        </tr>
      </thead>
      <tbody>{children}</tbody>
    </table>
  </section>
);

const Sign = ({ role, name }: { role: string; name?: string }) => (
  <div>
    <p>{role}</p>
    <div className="doc-sign-space" />
    <p className="doc-rule mx-auto w-4/5 border-b font-bold">{name || "\u00a0"}</p>
  </div>
);
