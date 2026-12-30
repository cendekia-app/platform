import { type APIResponse, expect, type Page, test } from "@playwright/test";

import { mark } from "../attendance-mark";
import { asRole, type Role, school } from "./stack";

const widths = [360, 1280] as const;

/** Both widths of one screen: no sideways scroll, and a picture when asked for. */
async function shot(page: Page, name: string) {
  for (const width of widths) {
    await page.setViewportSize({ width, height: width < 600 ? 780 : 800 });
    await page.waitForTimeout(800); // sheets and figures have settled
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    const dir = process.env.CDK_LIVE_SHOTS;
    if (dir)
      await page.screenshot({
        path: `${dir}/${width}-semester-${name}.png`,
        animations: "disabled",
      });
  }
}

async function json<T>(answer: APIResponse, status: number) {
  expect(answer.status(), await answer.text()).toBe(status);
  return (await answer.json()) as T;
}

// The journey runs last: it adds a pupil to class 4A, which changes what other journeys count.
test("a held day is replaced by a request and the semester recap follows", async ({ browser }) => {
  test.setTimeout(300_000);
  const unit = school().units[0];
  const classGroupId = school().classes["4A"]!;
  const day = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
  const headers = () => ({ "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() });
  const open = async (role: Role, width: number) => {
    const page = await asRole(browser, role, { width });
    page.setDefaultTimeout(15_000);
    return page;
  };

  const teacher = await open("homeroom_teacher", 360);
  const operator = await open("operator", 1280);
  const principal = await open("principal", 1280);
  const preview = () =>
    teacher.request.get(
      `/api/v1/attendance/class-groups/${classGroupId}/register-preview?day=${day}`,
      { headers: headers() },
    );
  type Preview = {
    eligible: boolean;
    accepted?: object;
    basis: string;
    pupils: { id: string }[];
  };

  // Run alone, this journey confirms the calendar itself; after the daily journey it already is.
  const first = await preview();
  if (first.status() !== 200 || !((await first.json()) as Preview).eligible) {
    const change = await json<{ id: string }>(
      await operator.request.post("/api/v1/setting/policy-changes", {
        headers: headers(),
        data: {
          key: "attendance.calendar_confirmed",
          value: { boolean: true },
          effectiveFrom: day,
          reason: "Kalender dinas sudah dicocokkan.",
        },
      }),
      201,
    );
    const approved = await principal.request.post(
      `/api/v1/setting/policy-changes/${change.id}/approve`,
      { headers: headers(), data: {} },
    );
    expect(approved.ok(), await approved.text()).toBe(true);
  }
  const { accepted, basis, pupils } = await json<Preview>(await preview(), 200);
  if (!accepted) {
    const marks = pupils.map(({ id }) => ({ studentId: id, status: "hadir", late: false }));
    await json(
      await teacher.request.post("/api/v1/attendance/registers", {
        headers: headers(),
        data: { classGroupId, day, basis, marks },
      }),
      201,
    );
  }

  // A pupil joins the class the same day: the register no longer names the whole class, so it is held.
  const newcomer = "Nadia Putri";
  const student = await json<{ id: string }>(
    await operator.request.post("/api/v1/people/students", {
      headers: headers(),
      data: {
        fullName: newcomer,
        nis: "269901",
        gender: "female",
        birthDate: "2016-03-04",
        admission: { kind: "new" },
      },
    }),
    201,
  );
  const years = await json<{
    items: { semesters: { id: string; startsOn: string; endsOn: string }[] }[];
  }>(
    await operator.request.get("/api/v1/roster/school-years?limit=100", { headers: headers() }),
    200,
  );
  const semester = years.items
    .flatMap(({ semesters }) => semesters)
    .find(({ startsOn, endsOn }) => startsOn <= day && day <= endsOn)!;
  await json(
    await operator.request.post("/api/v1/roster/enrolments", {
      headers: headers(),
      data: { studentId: student.id, semesterId: semester.id, classGroupId, effectiveFrom: day },
    }),
    201,
  );
  await operator.context().close();

  // The held day is said apart from absences, and the download still works.
  const main = teacher.getByRole("main");
  await teacher.goto(`/attendance/students?unit=${unit}`);
  await teacher.getByRole("tab", { name: "Semester" }).click();
  await expect(main.getByText("1 hari perlu ditinjau").first()).toBeVisible();
  await shot(teacher, "1-rekap-ditinjau");
  const download = teacher.waitForEvent("download");
  await main.getByRole("button", { name: "Salin rekap ke e-Rapor" }).click();
  expect((await download).suggestedFilename()).toMatch(/^rekap-presensi-4A-.+\.xlsx$/);

  // Refusal on the recap: another class stays closed to this teacher.
  const other = await teacher.request.get(
    `/api/v1/attendance/semester-recaps?semesterId=${semester.id}&classGroupId=${school().classes["4B"]}`,
    { headers: headers() },
  );
  expect(other.status()).toBe(404);

  await teacher.setViewportSize({ width: 360, height: 780 });
  await teacher.getByRole("tab", { name: "Tinjauan" }).click();
  await shot(teacher, "2-tinjauan");
  await main.getByRole("button", { name: /Rombel 4A/ }).click();
  const sheet = teacher.getByRole("dialog");
  await mark(sheet.getByRole("listitem").filter({ hasText: newcomer }), "Hadir");
  await sheet.getByRole("combobox", { name: "Alasan koreksi" }).click();
  await teacher.getByRole("option", { name: "Daftar murid berubah" }).click();
  await shot(teacher, "3-ajukan");
  const sent = teacher.waitForResponse(
    (answer) =>
      answer.url().endsWith("/correction-requests") && answer.request().method() === "POST",
  );
  await sheet.getByRole("button", { name: "Ajukan", exact: true }).click();
  const asked = await json<{ id: string; version: number }>(
    (await sent) as unknown as APIResponse,
    201,
  );
  await expect(teacher.getByText("Pengajuan terkirim")).toBeVisible();

  // Refusal on the request: whoever made it cannot decide it.
  const own = await teacher.request.post(
    `/api/v1/attendance/correction-requests/${asked.id}/decide`,
    {
      headers: { ...headers(), "If-Match": `"${asked.version}"` },
      data: { decision: "approve", reason: "roster_change" },
    },
  );
  expect(own.status()).toBe(403);

  await principal.goto(`/attendance/students?unit=${unit}`);
  await principal.getByRole("tab", { name: "Tinjauan" }).click();
  await shot(principal, "4-menunggu");
  await principal
    .getByRole("main")
    .getByRole("button", { name: /Diajukan oleh Wati/ })
    .click();
  const decide = principal.getByRole("dialog");
  await expect(decide.getByText(newcomer)).toBeVisible();
  await shot(principal, "5-putuskan");
  await decide.getByRole("button", { name: "Setujui" }).click();
  await expect(principal.getByText("Pengajuan disetujui")).toBeVisible();
  await expect(principal.getByText("Tidak ada pengajuan yang menunggu")).toBeVisible();
  await principal.getByRole("tab", { name: "Semester" }).click();
  await expect(principal.getByRole("main").getByText(newcomer)).toBeVisible();
  await expect(principal.getByRole("main").getByText("hari perlu ditinjau")).toHaveCount(0);
  await shot(principal, "6-rekap");
  await principal.context().close();

  // The board sees how complete each school is, and no pupil.
  const board = await open("foundation_board", 1280);
  await board.goto("/foundation-org/attendance");
  const figures = board.getByRole("main");
  await expect(figures.getByRole("heading", { name: "Rekap Presensi" })).toBeVisible();
  await expect(figures.getByText(/Kalender belum dikonfirmasi|Tampil mulai/).first()).toBeVisible();
  for (const pupil of Object.values(school().students).flat())
    await expect(figures.getByText(pupil.name)).toHaveCount(0);
  await shot(board, "7-yayasan");
  await board.context().close();

  // Refusal on the board's page: a teacher may not read the foundation's figures.
  const refused = await teacher.request.get(
    `/api/v1/attendance/foundation/monthly-reports?month=${day.slice(0, 7)}`,
    { headers: { "X-Foundation-ID": school().foundation } },
  );
  expect(refused.status()).toBe(403);
  await teacher.context().close();
});
