import type {
  ClassReport,
  ReportCard,
  ReportEntry,
  ReportPupil,
} from "@cendekia/api-client/grading";
import { m } from "@cendekia/i18n/messages";

import { mannersGiven } from "~/lib/diniyah";
import type { ExportTable } from "~/lib/spreadsheet";

export const isCounted = (pupil: ReportPupil) =>
  pupil.sick !== undefined && pupil.excused !== undefined && pupil.unexcused !== undefined;

/** What the homeroom teacher still owes a pupil before the class can go to the principal, in a word or two. */
export function pupilGap(pupil: ReportPupil, { diniyah }: Pick<ClassReport, "diniyah">) {
  if (!isCounted(pupil)) return m.rep_absence_missing();
  return diniyah && !mannersGiven(pupil) ? m.mdt_manners_missing() : undefined;
}

const entryOf = ({ name: _, nis: __, register: ___, ...entry }: ReportPupil): ReportEntry => entry;

/** Pupils whose days away the register can fill in, with everything else they already have. */
export const fromRegister = (pupils: readonly ReportPupil[]): ReportEntry[] =>
  pupils.flatMap((pupil) =>
    pupil.register && !isCounted(pupil) ? [{ ...entryOf(pupil), ...pupil.register }] : [],
  );

type Progress = Pick<ClassReport, "status" | "subjects" | "subjectsHandedIn">;
type StepState = "done" | "now" | "next";

/** Teachers, then the homeroom teacher, then the principal: the first unfinished one is at work. */
export function stepStates({ status, subjects, subjectsHandedIn }: Progress): StepState[] {
  if (status === "published") return ["done", "done", "done"];
  if (status === "submitted") return ["done", "done", "now"];
  return subjects > 0 && subjectsHandedIn === subjects
    ? ["done", "now", "next"]
    : ["now", "next", "next"];
}

/** What keeps a class from going to the principal, in words. */
export function shortcomings(
  report: Pick<ClassReport, "subjects" | "subjectsHandedIn" | "items" | "diniyah">,
): string[] {
  const open = report.subjects - report.subjectsHandedIn;
  const unmannered = report.diniyah ? report.items.filter((p) => !mannersGiven(p)).length : 0;
  const uncounted = report.items.filter((pupil) => !isCounted(pupil)).length;
  return [
    ...(report.subjects === 0 || report.items.length === 0 ? [m.rep_short_none()] : []),
    ...(open > 0 ? [m.rep_short_subjects({ count: open })] : []),
    ...(uncounted > 0 ? [m.rep_short_pupils({ count: uncounted })] : []),
    ...(unmannered > 0 ? [m.mdt_short_manners({ count: unmannered })] : []),
  ];
}

/** One row per pupil and subject, to copy into e-Rapor or RDM. */
export const cardTable = (cards: readonly ReportCard[]): ExportTable => ({
  header: [
    "NIS",
    "NISN",
    m.rcd_name(),
    m.rcd_class(),
    m.rcd_subject(),
    m.rcd_score(),
    m.rcd_grade(),
    m.rcd_reached(),
  ],
  rows: cards.flatMap(({ content: c }) =>
    c.subjects.map((s) => [
      c.nis,
      c.nisn,
      c.name,
      c.className,
      s.name,
      s.score ?? "",
      s.grade ?? "",
      s.description,
    ]),
  ),
});

type Subject = ReportCard["content"]["subjects"][number];

const printed: { name: () => string; holds: readonly Subject["category"][] }[] = [
  { name: m.rcd_group_general, holds: ["general", "religion"] },
  { name: m.rcd_group_elective, holds: ["elective"] },
  { name: m.rcd_group_local, holds: ["local"] },
];

/**
 * The subjects as the report card groups them, each group in the school's own order. Religion belongs to the general
 * group, as on the card that the ministry's e-Rapor SD 2025.1 prints.
 */
export const subjectGroups = (subjects: readonly Subject[]) =>
  printed
    .map(({ name, holds }) => ({
      name,
      subjects: subjects.filter(({ category }) => holds.includes(category)),
    }))
    .filter((group) => group.subjects.length > 0);

/** The two groups of an MDT: religion, with everything else that is no local content, and local content. */
export const diniyahGroups = (subjects: readonly Subject[]) =>
  [
    { name: m.mdt_group_religion(), subjects: subjects.filter((s) => s.category !== "local") },
    { name: m.rcd_group_local(), subjects: subjects.filter((s) => s.category === "local") },
  ].filter((group) => group.subjects.length > 0);

/** Early childhood reports in words only, so its paper has no score column. */
export const isNarrative = ({ content }: Pick<ReportCard, "content">) =>
  content.subjects.length > 0 && content.subjects.every((s) => s.reporting === "narrative");

/** A measure as typed, with a comma or a point; undefined when empty, NaN when it is no number. */
export function parseMeasure(text: string): number | undefined {
  const typed = text.trim().replace(",", ".");
  if (!typed) return undefined;
  return /^\d{1,3}(\.\d)?$/.test(typed) ? Number(typed) : Number.NaN;
}
