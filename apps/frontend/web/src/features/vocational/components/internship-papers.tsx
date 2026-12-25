import type { VocationalPlacementPage } from "@cendekia/api-client/vocational";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import type { ComponentProps, ReactNode } from "react";

import { Letterhead, Paper } from "~/components/documents/paper";
import { paperCell, PaperFacts, PaperSign, PaperTable } from "~/components/documents/paper-parts";
import { PaperSheet } from "~/components/documents/paper-sheet";
import { useLetterhead } from "~/hooks/use-letterhead";
import { longDay, plainDay } from "~/lib/day-text";
import { daysOff, entryStatuses } from "~/lib/vocational";

export type InternshipPaper = "marks" | "journal";
const papers = {
  marks: { title: m.voc_paper_marks, body: Marks },
  journal: { title: m.voc_paper_journal, body: Journal },
};

/** A form of the ministry's guide to PKL (2024, appendix 2 and 5) as it prints (0066 FR-015). */
export function InternshipPaperSheet({
  unit,
  page,
  paper,
  onClose,
}: {
  unit: string;
  page: VocationalPlacementPage;
  paper: InternshipPaper;
  onClose: () => void;
}) {
  const school = useLetterhead(unit);
  const { title, body: Body } = papers[paper];
  return (
    <PaperSheet
      title={title()}
      description={page.name}
      query={school}
      paper={
        school.data && (
          <Paper>
            <Letterhead {...school.data} />
            <h2 className="doc-text-title mt-5 text-center uppercase">{title()}</h2>
            <Body page={page} />
          </Paper>
        )
      }
      onClose={onClose}
    />
  );
}

type Rows = ComponentProps<typeof PaperFacts>["rows"];
const about = ({ partner, starts, ends }: VocationalPlacementPage): Rows => [
  [m.voc_paper_place(), partner],
  [m.voc_period(), m.voc_paper_period({ starts: plainDay(starts), ends: plainDay(ends) })],
];

/** What the mentor fills in by hand while nothing is recorded, and what was recorded afterwards. */
function Marks({ page }: { page: VocationalPlacementPage }) {
  const { assessment, journal, supervisor } = page;
  const goals: { text: string; score?: number; description?: string }[] =
    assessment?.goals ?? page.goals.map((text) => ({ text }));
  const { sick, excused } = daysOff(journal);
  const days = (count: number) =>
    assessment ? m.voc_paper_days({ count: formatNumber(count) }) : m.voc_paper_days_blank();
  return (
    <>
      <PaperFacts
        rows={[
          [m.voc_paper_name(), page.name],
          [m.voc_paper_nisn(), page.nisn || "–"],
          [m.voc_paper_class(), page.class || "–"],
          ...about(page),
          [m.voc_paper_mentor(), assessment?.mentor ?? page.mentor],
          [m.voc_supervisor(), supervisor],
        ]}
      />
      <PaperTable
        head={[
          { label: m.voc_paper_number(), width: "w-10" },
          m.voc_paper_goal(),
          { label: m.pkl_score(), width: "w-16" },
          { label: m.voc_goal_description(), width: "w-2/5" },
        ]}
      >
        {goals.map(({ text, score, description }, index) => (
          <tr key={text} className="break-inside-avoid">
            <td className={paperCell}>{index + 1}</td>
            <td className={paperCell}>
              {text}
              {!assessment && <div className="h-4" />}
            </td>
            <td className={paperCell}>{score === undefined ? "" : formatNumber(score)}</td>
            <td className={`${paperCell} whitespace-pre-line`}>{description}</td>
          </tr>
        ))}
        <tr className="break-inside-avoid">
          <td className={paperCell} colSpan={4}>
            <p className="font-bold">{m.pkl_note()}</p>
            <p className="min-h-8 whitespace-pre-line">{assessment?.note}</p>
          </td>
        </tr>
      </PaperTable>
      {/* A signature never stands alone on a page. */}
      <div className="break-inside-avoid">
        <PaperTable
          title={m.pkl_days_off()}
          head={[m.pkl_sick(), m.pkl_excused(), m.voc_paper_absent()]}
        >
          <tr className="break-inside-avoid">
            <td className={paperCell}>{days(sick)}</td>
            <td className={paperCell}>{days(excused)}</td>
            <td className={paperCell}>{days(assessment?.absent ?? 0)}</td>
          </tr>
        </PaperTable>
        <Signatures>
          <PaperSign on="" role={m.voc_supervisor()} name={supervisor} />
          <PaperSign
            on={assessment ? plainDay(assessment.on) : m.voc_paper_day_blank()}
            role={m.voc_paper_mentor()}
            name={assessment?.mentor ?? page.mentor}
          />
        </Signatures>
      </div>
    </>
  );
}

/** The pupil's journal from the first day on, with room for what the mentor wants to add. */
function Journal({ page }: { page: VocationalPlacementPage }) {
  return (
    <>
      <PaperFacts
        rows={[
          [m.voc_paper_name(), page.name],
          ...about(page),
          [m.voc_paper_mentor(), page.mentor],
          [m.voc_supervisor(), page.supervisor],
        ]}
      />
      <PaperTable
        head={[
          { label: m.voc_paper_number(), width: "w-10" },
          { label: m.voc_paper_day(), width: "w-40" },
          m.voc_paper_work(),
          { label: m.voc_paper_remark(), width: "w-1/4" },
        ]}
      >
        {page.journal.toReversed().map(({ day, status, text }, index) => (
          <tr key={day} className="break-inside-avoid">
            <td className={paperCell}>{index + 1}</td>
            <td className={paperCell}>{longDay(day)}</td>
            <td className={`${paperCell} whitespace-pre-line`}>
              {status === "present" ? text : `${entryStatuses[status].name()}: ${text}`}
            </td>
            <td className={paperCell}>{"\u00a0"}</td>
          </tr>
        ))}
      </PaperTable>
      <p className="doc-text-small mt-2 break-before-avoid break-after-avoid">
        {m.voc_paper_remark_hint()}
      </p>
      <Signatures>
        <PaperSign role={m.voc_supervisor()} name={page.supervisor} />
        <PaperSign role={m.voc_paper_mentor()} name={page.mentor} />
      </Signatures>
    </>
  );
}

const Signatures = ({ children }: { children: ReactNode }) => (
  <footer className="mt-8 grid break-inside-avoid grid-cols-2 gap-10 text-center">
    {children}
  </footer>
);
