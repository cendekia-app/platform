import type {
  DecideYearRolloverRequest,
  RolloverCheck,
  RolloverStudent,
  YearRollover,
} from "@cendekia/api-client/roster";
import { http, HttpResponse } from "msw";

import { familyNames, femaleNames, maleNames } from "./names";

// A synthetic year rollover for mock mode: enough rules for the screens, the server keeps the real ones.
const path = "*/api/v1/roster/year-rollovers";
const target = "demo-year-next";
const grades = ["demo-grade-4", "demo-grade-5", "demo-grade-6"];
const classes = [
  { id: "demo-class-4a", name: "4A", grade: 0, goes: "5A", size: 9 },
  { id: "demo-class-4b", name: "4B", grade: 0, goes: "5B", size: 8 },
  { id: "demo-class-5a", name: "5A", grade: 1, goes: "6A", size: 9 },
  { id: "demo-class-5b", name: "5B", grade: 1, goes: "6B", size: 7 },
  { id: "demo-class-6a", name: "6A", grade: 2, goes: undefined, size: 8 },
  { id: "demo-class-6b", name: "6B", grade: 2, goes: undefined, size: 8 },
];
const nextClass = (name: string) => `demo-next-${name.toLowerCase()}`;
const nextGroups = classes.map(({ name, grade }) => ({
  id: nextClass(name),
  name,
  gradeLevelId: grades[grade]!,
  schoolYearId: target,
  archived: false,
  enrolledCount: 0,
  version: 1,
}));

type State = {
  plan?: Pick<YearRollover, "status" | "version" | "opensAt">;
  pupils: RolloverStudent[];
};
const units = new Map<string, State>();

function person(index: number) {
  const given = index % 2 ? maleNames : femaleNames;
  return `${given[(index * 7) % given.length]} ${familyNames[(index * 5) % familyNames.length]}`;
}

function stateOf(request: Request) {
  const unit = request.headers.get("X-Unit-ID") ?? "";
  let state = units.get(unit);
  if (!state) {
    let index = 0;
    const pupil = (sourceClassGroupId?: string, goes?: string): RolloverStudent => ({
      studentId: `demo-rollover-${++index}`,
      studentName: person(index),
      studentNis: String(24000 + index),
      ...(sourceClassGroupId ? { sourceClassGroupId } : {}),
      ...(goes
        ? { outcome: "promote", targetClassGroupId: nextClass(goes), targetName: goes }
        : {}),
    });
    state = {
      pupils: [
        ...classes.flatMap(({ id, goes, size }) =>
          Array.from({ length: size }, () => pupil(id, goes)),
        ),
        pupil(),
      ],
    };
    units.set(unit, state);
  }
  return state;
}

function classRow(
  { id, name, grade }: { id: string | undefined; name: string; grade: number | undefined },
  pupils: RolloverStudent[],
) {
  const own = pupils.filter((pupil) => pupil.sourceClassGroupId === id);
  const count = (outcome?: string) => own.filter((pupil) => pupil.outcome === outcome).length;
  const names = [...new Set(own.flatMap(({ targetName }) => targetName ?? []))].toSorted();
  return {
    ...(id ? { classGroupId: id } : {}),
    ...(grade === undefined ? {} : { gradeLevelId: grades[grade]! }),
    name,
    mayGraduate: grade === 2,
    pupils: own.length,
    promoted: count("promote"),
    repeated: count("repeat"),
    graduated: count("graduate"),
    undecided: count(),
    targets: names.map((targetName) => ({
      classGroupId: nextClass(targetName),
      name: targetName,
      count: own.filter((pupil) => pupil.targetName === targetName).length,
    })),
  };
}

function planOf({ plan, pupils }: State): YearRollover {
  const rows = [...classes, { id: undefined, name: "", grade: undefined }].map((row) =>
    classRow(row, pupils),
  );
  const undecided = pupils.filter(({ outcome }) => !outcome).length;
  const graduates = pupils.filter(({ outcome }) => outcome === "graduate").length;
  const checks: RolloverCheck[] = [
    ...(undecided
      ? [{ code: "undecided" as const, severity: "blocker" as const, count: undecided }]
      : []),
    ...(graduates
      ? [
          {
            code: "graduates_savings" as const,
            severity: "warning" as const,
            count: Math.min(graduates, 6),
            totalAmount: 1_845_000,
          },
        ]
      : []),
    { code: "unpaid_fees", severity: "warning", count: 4, totalAmount: 1_400_000 },
  ];
  return {
    id: "demo-rollover",
    sourceYearId: "demo-year",
    targetYearId: target,
    sourceYearName: "2026/2027",
    targetYearName: "2027/2028",
    startsOn: "2027-07-01",
    status: plan?.status ?? "draft",
    ...(plan?.opensAt ? { opensAt: plan.opensAt } : {}),
    stale: false,
    secondPerson: false,
    classes: rows,
    checks,
    version: plan?.version ?? 1,
  };
}

function change(state: State, next: Partial<NonNullable<State["plan"]>>) {
  if (state.plan) state.plan = { ...state.plan, ...next, version: state.plan.version + 1 };
  return HttpResponse.json(planOf(state));
}

export const demoRolloverHandlers = [
  http.get("*/api/v1/roster/class-groups", ({ request }) =>
    new URL(request.url).searchParams.get("schoolYearId") === target
      ? HttpResponse.json({ items: nextGroups })
      : undefined,
  ),
  http.get(path, ({ request }) => {
    const state = stateOf(request);
    const { id, status, sourceYearId, targetYearId } = planOf(state);
    return HttpResponse.json({
      items: state.plan ? [{ id, status, sourceYearId, targetYearId }] : [],
    });
  }),
  http.post(path, ({ request }) => {
    const state = stateOf(request);
    state.plan = { status: "draft", version: 1 };
    return HttpResponse.json(planOf(state), { status: 201 });
  }),
  http.get(path + "/:id", ({ request }) => HttpResponse.json(planOf(stateOf(request)))),
  http.get(path + "/:id/students", ({ request }) => {
    const params = new URL(request.url).searchParams;
    const from = params.get("sourceClassGroupId") ?? undefined;
    return HttpResponse.json({
      items: stateOf(request).pupils.filter((pupil) => pupil.sourceClassGroupId === from),
    });
  }),
  http.post(path + "/:id/decisions", async ({ request }) => {
    const state = stateOf(request);
    const { sourceClassGroupId, studentIds, ...decision } =
      (await request.json()) as DecideYearRolloverRequest;
    const targetName = nextGroups.find(({ id }) => id === decision.targetClassGroupId)?.name;
    state.pupils = state.pupils.map((pupil) => {
      const named = sourceClassGroupId
        ? pupil.sourceClassGroupId === sourceClassGroupId
        : studentIds?.includes(pupil.studentId);
      if (!named) return pupil;
      const { studentId, studentName, studentNis, sourceClassGroupId: source } = pupil;
      return {
        studentId,
        studentName,
        studentNis,
        ...(source ? { sourceClassGroupId: source } : {}),
        ...decision,
        ...(targetName ? { targetName } : {}),
      };
    });
    return change(state, { status: "draft" });
  }),
  http.post(path + "/:id/submit", ({ request }) =>
    change(stateOf(request), { status: "submitted", opensAt: "2027-06-30T17:00:00Z" }),
  ),
  http.post(path + "/:id/return", ({ request }) => change(stateOf(request), { status: "draft" })),
];
