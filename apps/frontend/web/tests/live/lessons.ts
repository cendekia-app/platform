import { expect, type Page } from "@playwright/test";

import { school } from "./stack";

/** One request as the person whose origin the page is on. */
export async function call<T>(
  page: Page,
  method: string,
  path: string,
  data?: unknown,
  version?: number,
) {
  const response = await page.request.fetch(`/api/v1${path}`, {
    method,
    data,
    headers: {
      "X-Unit-ID": school().units[0],
      "Idempotency-Key": crypto.randomUUID(),
      ...(version === undefined ? {} : { "If-Match": `"${version}"` }),
    },
  });
  expect(response.ok(), `${method} ${path}: ${response.status()}`).toBe(true);
  return (await response.json()) as T;
}

type List<T> = { items: T[] };
type Year = { id: string; semesters: { id: string; startsOn: string; endsOn: string }[] };
type Teaching = {
  classGroupId: string;
  classGroupName: string;
  version: number;
  items: { id: string; staffId: string; subjectId: string; subjectName: string }[];
};

export async function assignMaths(operator: Page, group: string) {
  await call(operator, "POST", "/academic/subjects/preset");
  const subjects = await call<List<{ id: string; name: string }>>(
    operator,
    "GET",
    "/academic/subjects",
  );
  const [year] = (await call<List<Year>>(operator, "GET", "/roster/school-years?limit=10")).items;
  if (!year) throw new Error("The stack has a school year");
  const maths = subjects.items.find(({ name }) => name === "Matematika")?.id;
  const read = async () => {
    const all = await call<List<Teaching>>(
      operator,
      "GET",
      `/academic/teaching?schoolYearId=${year.id}`,
    );
    const row = all.items.find(({ classGroupName }) => classGroupName === group);
    if (!row) throw new Error(`The stack has class ${group}`);
    return row;
  };
  let row = await read();
  if (!row.items.some(({ subjectId }) => subjectId === maths)) {
    const staff = await call<List<{ id: string; fullName: string }>>(
      operator,
      "GET",
      "/people/staff?limit=100",
    );
    const staffId = staff.items.find(({ fullName }) => fullName === "Tari Guru Mapel")?.id;
    await call(
      operator,
      "PUT",
      `/academic/classes/${row.classGroupId}/teaching`,
      {
        schoolYearId: year.id,
        items: [
          ...row.items.map(({ subjectId, staffId: assignedStaffId }) => ({
            subjectId,
            staffId: assignedStaffId,
          })),
          { subjectId: maths, staffId },
        ],
      },
      row.version,
    );
    row = await read();
  }
  const today = new Date(Date.now() + 7 * 3_600_000).toISOString().slice(0, 10);
  const semester = year.semesters.find((s) => s.startsOn <= today && today <= s.endsOn)?.id;
  const teaching = row.items.find(({ subjectId }) => subjectId === maths)?.id;
  if (!maths || !semester || !teaching) throw new Error("The stack teaches mathematics today");
  return {
    schoolYearId: year.id,
    classGroupId: row.classGroupId,
    teachingId: teaching,
    subjectId: maths,
    semester,
    today,
  };
}

/** Tari teaches mathematics in the class, and its grade book is open: the report card journey may have closed it. */
export async function openMaths(
  pages: Record<"operator" | "principal" | "homeroom", Page>,
  group: string,
) {
  const { operator, principal, homeroom } = pages;
  const assignment = await assignMaths(operator, group);
  const { classGroupId, semester, teachingId } = assignment;
  type State = { status: string; version: number };
  const report = `/grading/class-reports/${classGroupId}/${semester}`;
  const { status, version } = await call<State>(principal, "GET", report);
  if (status !== "draft")
    await call(principal, "POST", `${report}/return`, { reason: "Ujian susulan" }, version);
  const path = `/grading/gradebooks/${teachingId}/${semester}`;
  const book = await call<State>(homeroom, "GET", path);
  if (book.status === "submitted")
    await call(homeroom, "POST", `${path}/return`, { reason: "Ujian susulan" }, book.version);
  return assignment;
}

type Post = { weekday: number; hour: number; teachingId: string };
type Timetable = {
  hours: { version: number; days: unknown[] };
  classes: { classGroupId: string; version: number; lessons: Post[] }[];
};

/** The lesson is in the timetable today. What the timetable journey already set stays. */
export async function teachToday(
  operator: Page,
  hour: number,
  { schoolYearId, classGroupId, teachingId }: Awaited<ReturnType<typeof openMaths>>,
) {
  const path = `/academic/timetables/${schoolYearId}`;
  const { hours, classes } = await call<Timetable>(operator, "GET", path);
  if (!hours.days.length) {
    const bells = [
      { startsAt: "07:00", endsAt: "07:35" },
      { startsAt: "07:35", endsAt: "08:10" },
    ];
    const days = [1, 2, 3, 4, 5, 6, 7].map((weekday) => ({ weekday, hours: bells }));
    await call(operator, "PUT", `${path}/hours`, { days }, hours.version);
  }
  const row = classes.find((one) => one.classGroupId === classGroupId);
  const weekday = new Date(Date.now() + 7 * 3_600_000).getUTCDay() || 7;
  const lessons = row?.lessons ?? [];
  if (lessons.some((post) => post.weekday === weekday && post.teachingId === teachingId)) return;
  await call(
    operator,
    "PUT",
    `/academic/classes/${classGroupId}/timetable`,
    { schoolYearId, lessons: [...lessons, { weekday, hour, teachingId }] },
    row?.version ?? 0,
  );
}
