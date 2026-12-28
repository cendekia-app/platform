import type {
  ClassGroup,
  DecideYearRolloverRequestOutcome,
  GradeLevel,
  RolloverClass,
  RolloverStudent,
  SchoolYear,
  YearRolloverSummary,
} from "@cendekia/api-client/roster";
import { m } from "@cendekia/i18n/messages";

export type Outcome = DecideYearRolloverRequestOutcome;

/** How long before the end of a year its rollover is offered instead of the result of the last one. */
const SEASON = 180;

type View = { kind: "plan"; id: string } | { kind: "start"; year: SchoolYear } | { kind: "none" };

/** What the page is about today: the plan of the running year, the year that just opened, or the plan to start. */
export function currentView(
  years: readonly SchoolYear[],
  plans: readonly YearRolloverSummary[],
  today: string,
): View {
  const running = years.find(({ status }) => status === "active");
  if (!running) return { kind: "none" };
  const plan = plans.find(({ sourceYearId }) => sourceYearId === running.id);
  if (plan) return { kind: "plan", id: plan.id };
  const opened = plans.find(({ targetYearId }) => targetYearId === running.id);
  const left = (Date.parse(running.endsOn) - Date.parse(today)) / 86_400_000;
  return opened && left > SEASON
    ? { kind: "plan", id: opened.id }
    : { kind: "start", year: running };
}

/** "2026/2027" becomes "2027/2028". */
export const nextName = (name: string) =>
  name
    .split("/")
    .map((year) => Number(year) + 1)
    .join("/");

type Totals = Record<"pupils" | "promoted" | "repeated" | "graduated" | "undecided", number>;

export function totals(classes: readonly RolloverClass[]): Totals {
  const sum = { pupils: 0, promoted: 0, repeated: 0, graduated: 0, undecided: 0 };
  for (const row of classes)
    for (const key of Object.keys(sum) as (keyof Totals)[]) sum[key] += row[key];
  return sum;
}

/** "27 naik, 1 tinggal": the outcomes a class has, never the empty ones. */
export function classResult(row: RolloverClass): string {
  const parts = [
    row.promoted &&
      (row.classGroupId ? m.roll_count_promoted : m.roll_count_placed)({ n: row.promoted }),
    row.repeated && m.roll_count_repeated({ n: row.repeated }),
    row.graduated && m.roll_count_graduated({ n: row.graduated }),
  ].filter(Boolean);
  return parts.join(", ") || "-";
}

/** Where a class goes: "5A", "5A, 5B" or "Lulus". */
export function classTarget(row: RolloverClass): string {
  const names = row.targets.map(({ name }) => name);
  if (row.graduated) names.push(m.roll_graduated());
  return names.join(", ") || "-";
}

export function decisionText({ outcome, targetName = "-", sourceClassGroupId }: RolloverStudent) {
  if (!outcome) return undefined;
  if (outcome === "graduate") return m.roll_graduated();
  if (outcome === "repeat") return m.roll_stays_in({ name: targetName });
  return (sourceClassGroupId ? m.roll_goes_to : m.roll_placed_in)({ name: targetName });
}

/** What the school may decide for a class. A pupil without one can only be placed. */
export function outcomesOf(row: RolloverClass, grades: readonly GradeLevel[]): Outcome[] {
  if (!row.classGroupId) return ["promote"];
  const next = gradeAfter(row, grades) !== undefined;
  return [
    ...(row.mayGraduate ? (["graduate"] as const) : []),
    ...(next ? (["promote"] as const) : []),
    "repeat",
  ];
}

const inOrder = (grades: readonly GradeLevel[]) =>
  grades.filter(({ archived }) => !archived).toSorted((a, b) => a.position - b.position);

function gradeAfter(row: RolloverClass, grades: readonly GradeLevel[]) {
  const open = inOrder(grades);
  const at = open.findIndex(({ id }) => id === row.gradeLevelId);
  return at < 0 ? undefined : open[at + 1]?.id;
}

/** The classes of the next year that fit an outcome, by grade and name. */
export function targetsFor(
  outcome: Outcome,
  row: RolloverClass,
  groups: readonly ClassGroup[],
  grades: readonly GradeLevel[],
): ClassGroup[] {
  if (outcome === "graduate") return [];
  const order = inOrder(grades).map(({ id }) => id);
  const grade = outcome === "repeat" ? row.gradeLevelId : gradeAfter(row, grades);
  return groups
    .filter((group) => !group.archived && (!row.classGroupId || group.gradeLevelId === grade))
    .toSorted(
      (a, b) =>
        order.indexOf(a.gradeLevelId) - order.indexOf(b.gradeLevelId) ||
        a.name.localeCompare(b.name, "id", { numeric: true }),
    );
}

/** The class most pupils of a row already go to, or the one with the same name for a pupil who stays in the grade. */
export function likelyTarget(row: RolloverClass, choices: readonly ClassGroup[]) {
  const [most] = row.targets
    .filter(({ classGroupId }) => choices.some(({ id }) => id === classGroupId))
    .toSorted((a, b) => b.count - a.count);
  const same = choices.find(({ name }) => name === row.name);
  return most?.classGroupId ?? same?.id ?? (choices.length === 1 ? choices[0]?.id : undefined);
}
