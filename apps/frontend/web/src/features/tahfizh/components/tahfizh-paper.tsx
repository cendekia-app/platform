import type { JuzState, StudentTahfizh } from "@cendekia/api-client/tahfizh";
import { formatHijri, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ComponentProps } from "react";

import { Arabic, Letterhead, Paper } from "~/components/documents/paper";
import { paperCell, PaperFacts, PaperSign, PaperTable } from "~/components/documents/paper-parts";
import { plainDay } from "~/lib/day-text";
import type { HijriOf } from "~/lib/hijri";
import { examText, goalFacts, readOnText, readsHere, sharePercent } from "~/lib/memorisation";
import { passageText, surahOf } from "~/lib/mushaf";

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
      {begun.length > 0 && <Juz items={begun} />}
      {begun.length === 0 && !readsHere(pupil) && <p>{m.thf_paper_none()}</p>}
      {exams.length > 0 && (
        <PaperTable
          title={m.hafalan_exams()}
          head={[
            m.thf_paper_exam_what(),
            m.thf_paper_exam_day(),
            m.thf_paper_exam_mark(),
            m.thf_paper_exam_result(),
          ]}
        >
          {exams.map((exam) => (
            <tr key={exam.id} className="break-inside-avoid">
              <td className={paperCell}>{examText(exam, pupil.books)}</td>
              <td className={paperCell}>{plainDay(exam.heldOn)}</td>
              <td className={paperCell}>{formatNumber(exam.mark)}</td>
              <td className={paperCell}>{exam.passed ? m.hafalan_passed() : m.hafalan_failed()}</td>
            </tr>
          ))}
        </PaperTable>
      )}
      {begun.length > 0 && <p className="doc-text-small mt-3">{m.thf_paper_basis()}</p>}
      <footer className="mt-8 grid break-inside-avoid grid-cols-2 gap-10 text-center">
        <PaperSign role={m.thf_paper_guardian()} />
        <PaperSign role={m.thf_paper_teacher()} name={pupil.teacherName} />
      </footer>
    </Paper>
  );
}

function Identity({ pupil, hijriOf }: { pupil: StudentTahfizh; hijriOf: HijriOf }) {
  const hijri = hijriOf(pupil.today);
  const rows: ComponentProps<typeof PaperFacts>["rows"] = [
    [m.thf_paper_name(), pupil.studentName],
    [m.thf_paper_circle(), pupil.halaqah?.name ?? "–"],
    [
      m.thf_paper_day(),
      [plainDay(pupil.today), hijri && formatHijri(hijri)].filter(Boolean).join(" / "),
    ],
    [m.hafalan_juz(), m.hafalan_juz_count({ count: formatNumber(pupil.completeJuz) })],
    [m.hafalan_verses(), formatNumber(pupil.verses)],
    ...(readsHere(pupil)
      ? [[m.hafalan_read_on(), readOnText(pupil.readOn, pupil.books)] as const]
      : []),
    ...goalFacts(pupil.goal, pupil.books, plainDay).map(
      ({ label, value }) => [label, value] as const,
    ),
  ];
  return <PaperFacts rows={rows} />;
}

function Juz({ items }: { items: readonly JuzState[] }) {
  return (
    <PaperTable
      title={m.hafalan_map()}
      head={[m.thf_paper_juz(), m.thf_paper_surahs(), m.thf_paper_known(), m.thf_revised()]}
    >
      {items.map((state) => (
        <tr key={state.juz} className="break-inside-avoid">
          <td className={`${paperCell} text-center`}>{formatNumber(state.juz)}</td>
          <td className={paperCell}>
            <Arabic>{arabicNames(state)}</Arabic>
            {passageText(state.first, state.last)}
          </td>
          <td className={paperCell}>{formatNumber(sharePercent(state))}%</td>
          <td className={paperCell}>{state.revisedOn ? plainDay(state.revisedOn) : "–"}</td>
        </tr>
      ))}
    </PaperTable>
  );
}

/** The surahs a juz runs through: the first and the last, or the one it lies in. */
const arabicNames = ({ first, last }: JuzState) =>
  [...new Set([first.surah, last.surah])].map((number) => surahOf(number)?.arabic).join(" – ");
