import type {
  Graduate,
  Graduation,
  GraduateMissingItem,
} from "@cendekia/api-client/administration";
import type { ClassGroup, GradeLevel, SchoolYear } from "@cendekia/api-client/roster";
import { formatIsoDate, formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

import { showMark } from "./marks";

export type OfferedClass = { id: string; name: string; last: boolean };

/** Open classes by grade from the last one down, then by name. `last` marks the grade that graduates. */
export function lastGradeFirst(
  groups: readonly ClassGroup[],
  grades: readonly GradeLevel[],
): OfferedClass[] {
  const place = new Map(
    grades.filter(({ archived }) => !archived).map(({ id, position }) => [id, position]),
  );
  const open = groups
    .filter(({ archived }) => !archived)
    .map(({ id, name, gradeLevelId }) => ({ id, name, grade: place.get(gradeLevelId) ?? -1 }));
  const highest = Math.max(...place.values());
  return open
    .toSorted((a, b) => b.grade - a.grade || a.name.localeCompare(b.name, "id", { numeric: true }))
    .map(({ id, name, grade }) => ({ id, name, last: grade === highest }));
}

export const yearOn = (years: readonly SchoolYear[], day: string) =>
  years.find(({ startsOn, endsOn }) => startsOn <= day && day <= endsOn);

/** The first Monday of June in the year a school year ends: the day the ministry sets for SD and SMP. */
export function usualDay({ endsOn }: SchoolYear) {
  const day = new Date(Number(endsOn.slice(0, 4)), 5, 1);
  day.setDate(1 + ((8 - day.getDay()) % 7));
  return formatIsoDate(day);
}

export const graduatesOf = ({ pupils }: Graduation) => pupils.filter((one) => one.graduated);

const missingLabel: Record<GraduateMissingItem, () => string> = {
  decision: m.ofc_missing_decision,
  mark: m.ofc_missing_mark,
  nisn: m.ofc_missing_nisn,
  birth: m.ofc_missing_birth,
};
export const missingText = ({ missing }: Graduate) =>
  missing.map((what) => missingLabel[what]()).join(", ");

const shownLines = 6;

/** Why the documents cannot be made yet, one line per pupil and never a whole class. */
export function missingLines({ subjects, pupils }: Graduation): string[] {
  if (!pupils.length) return [m.ofc_missing_pupils()];
  const lines = pupils
    .filter(({ missing }) => missing.length)
    .map((one) => m.ofc_missing_line({ name: one.pupil.name, what: missingText(one) }));
  return [
    ...(subjects.length ? [] : [m.ofc_missing_subjects()]),
    ...(pupils.every(({ graduated }) => graduated === false) ? [m.ofc_missing_graduates()] : []),
    ...lines.slice(0, shownLines),
    ...(lines.length > shownLines
      ? [m.ofc_missing_more({ count: formatNumber(lines.length - shownLines) })]
      : []),
  ];
}

export const decisionText = (graduated: boolean | undefined) =>
  graduated === undefined
    ? m.ofc_undecided()
    : graduated
      ? m.ofc_graduated()
      : m.ofc_not_graduated();

export const graduationTable = ({ subjects, pupils }: Graduation): ExportTable => ({
  header: [
    m.pupil_nis(),
    m.pupil_nisn(),
    m.ofc_doc_name(),
    m.pupil_class(),
    m.ofc_decision(),
    ...subjects,
    m.ofc_average(),
    m.ofc_kind_skl(),
    m.ofc_kind_transcript(),
    m.ofc_diploma(),
  ],
  rows: pupils.map(({ pupil, graduated, marks, average, ...numbers }) => [
    pupil.nis,
    pupil.nisn,
    pupil.name,
    pupil.className,
    decisionText(graduated),
    ...subjects.map((_, column) => {
      const mark = marks[column]?.hundredths;
      return mark === undefined ? "" : showMark(mark);
    }),
    average === undefined ? "" : showMark(average),
    numbers.letterNumber ?? "",
    numbers.transcriptNumber ?? "",
    numbers.diplomaNumber ?? "",
  ]),
  text: [0, 1],
});
