import { type APIResponse, expect, type Page, test } from "@playwright/test";
import ExcelJS from "exceljs";

import { mark } from "../attendance-mark";
import { asRole, type Role, school } from "./stack";

const widths = [360, 1280] as const;
const enrolled: string[] = [];

function viewport(width: number) {
  return { width, height: width < 600 ? 780 : 800 };
}

async function capture(page: Page, name: string, width = school().attendanceWidth) {
  if (!width) return;
  expect(page.viewportSize()!.width).toBe(width);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  const pupils = Object.values(school().students)
    .flat()
    .map((pupil) => pupil.name);
  const dialog = page.getByRole("dialog");
  const foreground = (await dialog.isVisible()) ? dialog : page.getByRole("main");
  await page.screenshot({
    path: `${dir}/${width}-semester-${name}.png`,
    animations: "disabled",
    style: 'body:has([role="dialog"]) main { visibility: hidden; }',
    maskColor: "#64748b",
    mask: [
      page.locator("[data-desktop-sidebar]"),
      page.getByRole("banner"),
      foreground.locator('[data-slot="avatar"]'),
      foreground.getByText(/^Diajukan oleh /),
      ...[...pupils, ...enrolled].map((text) => foreground.getByText(text)),
    ],
  });
}

async function reloadAtTarget(page: Page, name?: string) {
  const width = school().attendanceWidth;
  if (!width) return;
  await page.setViewportSize(viewport(width));
  if (name) {
    await refusedRead(page, /\/attendance\/semester-recaps\?.*purpose=view/, name, () =>
      page.reload(),
    );
  } else {
    await page.reload();
  }
}

async function refusedRead(page: Page, path: RegExp, name: string, open: () => Promise<unknown>) {
  if (!school().attendanceWidth) {
    await open();
    return;
  }
  await page.route(
    path,
    (route) => {
      const headers = route.request().headers();
      const scope = headers["x-foundation-id"] ? "x-foundation-id" : "x-unit-id";
      return route.continue({ headers: { ...headers, [scope]: crypto.randomUUID() } });
    },
    { times: 1 },
  );
  const response = page.waitForResponse(path);
  await open();
  const denied = await response;
  expect(denied.status()).toBe(403);
  const url = new URL(denied.url());
  const foundation = url.pathname.includes("/foundation/");
  const alert = page
    .getByRole("main")
    .getByRole("alert")
    .filter({
      hasText: `Anda tidak memiliki akses ke ${foundation ? "yayasan" : "unit"} ini`,
    });
  await expect(alert).toBeVisible();
  await alert.scrollIntoViewIfNeeded();
  await capture(page, `${name}-ditolak`);
  if (url.searchParams.get("purpose") === "export") return;
  const next = page.waitForResponse(path);
  await alert.getByRole("button", { name: "Muat ulang" }).click();
  expect((await next).status()).toBe(200);
  await expect(alert).toBeHidden();
}

async function staleWrite(page: Page, name: string, action: "Ajukan" | "Setujui") {
  if (!school().attendanceWidth) return;
  const path =
    action === "Ajukan"
      ? /\/registers\/[^/]+\/correction-requests$/
      : /\/correction-requests\/[^/]+\/decide$/;
  const dialog = page.getByRole("dialog");
  const button = dialog.getByRole("button", { name: action, exact: true });
  await page.route(
    path,
    (route) =>
      route.continue({
        headers: { ...route.request().headers(), "if-match": '"999"' },
      }),
    { times: 1 },
  );
  const response = page.waitForResponse(path);
  await button.click();
  expect((await response).status()).toBe(412);
  const alert = dialog.locator('p[role="alert"]');
  await expect(alert).toHaveText("Data ini baru saja diubah orang lain");
  await alert.scrollIntoViewIfNeeded();
  await capture(page, `${name}-ditolak`);
  await expect(button).toBeEnabled();
}

async function openAttendance(page: Page, unit: string) {
  await page.goto(`/?unit=${unit}`);
  await page.getByRole("button", { name: "Cari", exact: true }).click();
  await page
    .getByRole("dialog")
    .locator('[role="option"][data-value="/attendance/students"]')
    .click();
  await expect(page.getByRole("heading", { name: "Presensi murid" })).toBeVisible();
}

/** Both widths of one screen: no sideways scroll, and a picture when asked for. */
async function shot(page: Page, name: string) {
  const target = school().attendanceWidth;
  for (const width of target ? [target] : widths) {
    await page.setViewportSize(viewport(width));
    await page.waitForTimeout(800); // sheets and figures have settled
    await capture(page, name, width);
  }
}

async function json<T>(answer: APIResponse, status: number) {
  expect(answer.status(), await answer.text()).toBe(status);
  return (await answer.json()) as T;
}

function expiredRegisterDay(day: string) {
  // The newest day whose one-day window is over: two days ago, or three when a Sunday, closed by default, is in the way.
  const earlier = new Date(`${day}T00:00:00Z`);
  earlier.setUTCDate(earlier.getUTCDate() - 2);
  if (earlier.getUTCDay() === 0 || earlier.getUTCDay() === 6)
    earlier.setUTCDate(earlier.getUTCDate() - 1);
  return earlier.toISOString().slice(0, 10);
}

// Run after the gate reads the daily register and before payout withdrawals change the 4A roster.
test("held and late days are settled by request and the semester recap follows", async ({
  browser,
}) => {
  test.setTimeout(300_000);
  const unit = school().units[0];
  const classGroupId = school().classes["4A"]!;
  const fixed = school().attendanceDay;
  const day =
    fixed ?? new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
  const headers = () => ({ "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() });
  const open = async (role: Role, width: number) => {
    const page = await asRole(browser, role, viewport(school().attendanceWidth ?? width));
    if (fixed) await page.clock.setFixedTime(new Date(`${fixed}T00:00:00Z`));
    page.setDefaultTimeout(15_000);
    return page;
  };

  const teacher = await open("homeroom_teacher", 360);
  const operator = await open("operator", 1280);
  const principal = await open("principal", 1280);
  const preview = (on = day) =>
    teacher.request.get(
      `/api/v1/attendance/class-groups/${classGroupId}/register-preview?day=${on}`,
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
  const years = await json<{
    items: { semesters: { id: string; startsOn: string; endsOn: string }[] }[];
  }>(
    await operator.request.get("/api/v1/roster/school-years?limit=100", { headers: headers() }),
    200,
  );
  const semester = years.items
    .flatMap(({ semesters }) => semesters)
    .find(({ startsOn, endsOn }) => startsOn <= day && day <= endsOn)!;
  const enrol = async (fullName: string, nis: string) => {
    enrolled.push(fullName);
    const student = await json<{ id: string }>(
      await operator.request.post("/api/v1/people/students", {
        headers: headers(),
        data: {
          fullName,
          nis,
          gender: "female",
          birthDate: "2016-03-04",
          admission: { kind: "new" },
        },
      }),
      201,
    );
    await json(
      await operator.request.post("/api/v1/roster/enrolments", {
        headers: headers(),
        data: { studentId: student.id, semesterId: semester.id, classGroupId, effectiveFrom: day },
      }),
      201,
    );
  };
  const newcomer = "Nadia Putri";
  await enrol(newcomer, "269901");

  // The held day is said apart from absences, and the download still works.
  const main = teacher.getByRole("main");
  await openAttendance(teacher, unit);
  await refusedRead(teacher, /\/attendance\/semester-recaps\?.*purpose=view/, "rekap", () =>
    teacher.getByRole("tab", { name: "Semester" }).click(),
  );
  await expect(main.getByText("1 hari perlu ditinjau").first()).toBeVisible();
  await shot(teacher, "1-rekap-ditinjau");
  if (school().attendanceWidth) {
    const downloads: string[] = [];
    teacher.on("download", (file) => downloads.push(file.suggestedFilename()));
    await refusedRead(teacher, /\/attendance\/semester-recaps\?.*purpose=export/, "unduh", () =>
      main.getByRole("button", { name: "Unduh rekap" }).click(),
    );
    expect(downloads).toHaveLength(0);
  }
  const download = teacher.waitForEvent("download");
  await main.getByRole("button", { name: "Unduh rekap" }).click();
  expect((await download).suggestedFilename()).toMatch(/^rekap-presensi-4A-.+\.xlsx$/);
  await expect(main.getByRole("alert")).toHaveCount(0);
  await capture(teacher, "unduh-pulih");

  // Refusal on the recap: another class stays closed to this teacher.
  const other = await teacher.request.get(
    `/api/v1/attendance/semester-recaps?semesterId=${semester.id}&classGroupId=${school().classes["4B"]}`,
    { headers: headers() },
  );
  expect(other.status()).toBe(404);

  await teacher.setViewportSize({ width: 360, height: 780 });
  const sheet = teacher.getByRole("dialog");
  const prompt = teacher.getByRole("alertdialog");
  const picker = teacher.locator('[data-slot="select-content"]');
  const correctionReason = sheet.getByRole("combobox", { name: "Alasan koreksi" });
  for (const tab of ["Tinjauan", "Harian"]) {
    const entry = main.getByRole("button", { name: tab === "Tinjauan" ? /Rombel 4A/ : /^Tinjau$/ });
    await teacher.getByRole("tab", { name: tab }).click();
    await entry.click();
    await mark(sheet.getByRole("listitem").filter({ hasText: newcomer }), "Hadir");
    await correctionReason.click();
    await teacher.getByRole("option", { name: "Daftar murid berubah" }).click();
    await expect(picker).toHaveCount(0);
    await teacher.goBack();
    await expect(prompt, tab).toBeVisible();
    await prompt.getByRole("button", { name: "Tetap di sini" }).click();
    await expect(prompt).toBeHidden();
    await expect(sheet.getByRole("button", { name: `${newcomer}: Hadir` })).toBeVisible();
    await expect(correctionReason).toContainText("Daftar murid berubah");
    await expect(teacher).not.toHaveURL(/tampilan=semester/);
    await teacher.goBack();
    await prompt.getByRole("button", { name: "Tinggalkan" }).click();
    await expect(sheet).toBeHidden();
    await expect(teacher.getByRole("tab", { name: "Semester" })).toHaveAttribute(
      "aria-selected",
      "true",
    );
    await teacher.goForward();
    await entry.click();
    await expect(sheet.getByRole("button", { name: `${newcomer}: Belum` })).toBeVisible();
    await expect(correctionReason).not.toContainText("Daftar murid berubah");
    await teacher.keyboard.press("Escape");
    await expect(sheet).toBeHidden();
    await teacher.getByRole("tab", { name: "Semester" }).click();
  }
  await reloadAtTarget(teacher);
  await refusedRead(teacher, /\/attendance\/held-registers\?/, "tinjauan", () =>
    teacher.getByRole("tab", { name: "Tinjauan" }).click(),
  );
  await shot(teacher, "2-tinjauan");
  await main.getByRole("button", { name: /Rombel 4A/ }).click();
  await mark(sheet.getByRole("listitem").filter({ hasText: newcomer }), "Hadir");
  await correctionReason.click();
  await teacher.getByRole("option", { name: "Daftar murid berubah" }).click();
  await expect(picker).toHaveCount(0);
  await correctionReason.click();
  await expect(teacher.getByRole("listbox")).toBeVisible();
  await teacher.keyboard.press("Escape");
  await expect(picker).toHaveCount(0);
  await expect(correctionReason).toHaveAttribute("aria-expanded", "false");
  await expect(teacher.getByRole("alertdialog")).toHaveCount(0);
  await teacher.keyboard.press("Escape");
  await teacher.getByRole("alertdialog").getByRole("button", { name: "Tetap di sini" }).click();
  await expect(sheet.getByRole("combobox", { name: "Alasan koreksi" })).toContainText(
    "Daftar murid berubah",
  );
  await expect(sheet.getByRole("button", { name: `${newcomer}: Hadir` })).toBeVisible();
  await shot(teacher, "3-ajukan");
  await staleWrite(teacher, "ajukan", "Ajukan");
  await expect(correctionReason).toContainText("Daftar murid berubah");
  await expect(sheet.getByRole("button", { name: `${newcomer}: Hadir` })).toBeVisible();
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
  await capture(teacher, "ajukan-pulih");

  // Refusal on the request: whoever made it cannot decide it.
  const own = await teacher.request.post(
    `/api/v1/attendance/correction-requests/${asked.id}/decide`,
    {
      headers: { ...headers(), "If-Match": `"${asked.version}"` },
      data: { decision: "approve", reason: "roster_change" },
    },
  );
  expect(own.status()).toBe(403);

  await openAttendance(principal, unit);
  await principal.getByRole("tab", { name: "Semester" }).click();
  await expect(principal).toHaveURL(/tampilan=semester/);
  await refusedRead(principal, /\/attendance\/correction-requests\?/, "menunggu", () =>
    principal.getByRole("tab", { name: "Tinjauan" }).click(),
  );
  await shot(principal, "4-menunggu");
  await principal
    .getByRole("main")
    .getByRole("button", { name: /Diajukan oleh Wati/ })
    .click();
  const decide = principal.getByRole("dialog");
  await expect(decide.getByText(newcomer)).toBeVisible();
  const decisionPath = `**/attendance/correction-requests/${asked.id}/decide`;
  await principal.route(decisionPath, (route) => route.abort("internetdisconnected"), { times: 1 });
  await decide.getByRole("button", { name: "Tolak" }).click();
  const retry = decide.getByRole("button", { name: "Kirim ulang" });
  await expect(retry).toBeVisible();
  await principal.goBack();
  const confirm = principal.getByRole("alertdialog");
  await confirm.getByRole("button", { name: "Tetap di sini" }).click();
  await expect(retry).toBeVisible();
  await expect(principal).toHaveURL(/tampilan=tinjauan/);
  await principal.goBack();
  await confirm.getByRole("button", { name: "Tinggalkan" }).click();
  await expect(decide).toBeHidden();
  await expect(principal.getByRole("tab", { name: "Semester" })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await principal.goForward();
  await principal
    .getByRole("main")
    .getByRole("button", { name: /Diajukan oleh Wati/ })
    .click();
  await expect(decide.getByText(newcomer)).toBeVisible();
  await expect(retry).toHaveCount(0);
  await shot(principal, "5-putuskan");
  await staleWrite(principal, "putuskan", "Setujui");
  await decide.getByRole("button", { name: "Setujui" }).click();
  await expect(principal.getByText("Pengajuan disetujui")).toBeVisible();
  await expect(principal.getByText("Tidak ada pengajuan yang menunggu")).toBeVisible();
  await capture(principal, "putuskan-pulih");
  await openAttendance(principal, unit);
  await principal.getByRole("tab", { name: "Semester" }).click();
  await expect(principal.getByRole("main").getByText(newcomer)).toBeVisible();
  await expect(principal.getByRole("main").getByText("hari perlu ditinjau")).toHaveCount(0);
  await shot(principal, "6-rekap");

  // The operator finds the recap in the menu, picks any class of the school, and has nothing of the registers.
  const reader = await open("operator", 360);
  await reader.setViewportSize(viewport(360));
  const asks: string[] = [];
  reader.on("request", (request) => asks.push(new URL(request.url()).pathname));
  await reader.goto(`/?unit=${unit}`);
  await reader.getByRole("button", { name: "Buka menu" }).click();
  const menu = reader.getByRole("dialog");
  await menu.getByRole("button", { name: "Presensi", exact: true }).click();
  await reader.getByRole("button", { name: "Buka menu" }).click();
  await menu.getByRole("link", { name: "Murid", exact: true }).click();
  const recap = reader.getByRole("main");
  await expect(recap.getByText(newcomer)).toBeVisible();
  await expect(reader.getByRole("tab")).toHaveCount(0);
  await reloadAtTarget(reader, "operator");
  await expect(recap.getByText(newcomer)).toBeVisible();
  await shot(reader, "14-operator-rekap");
  await reader.setViewportSize({ width: 360, height: 780 });
  await recap.getByRole("combobox", { name: "Rombel", exact: true }).click();
  await expect(reader.getByRole("option", { name: "Rombel 4A" })).toBeVisible();
  await reader.getByRole("option", { name: "Rombel 4B" }).click();
  await expect(recap.getByText(school().students["4B"]![0]!.name)).toBeVisible();
  await expect(recap.getByText(newcomer)).toHaveCount(0);
  await shot(reader, "15-operator-4b");
  const groupPath = `/api/v1/roster/class-groups/${school().classes["4B"]}`;
  const group = await json<{ version: number }>(
    await reader.request.get(groupPath, { headers: headers() }),
    200,
  );
  const rename = async (name: string, version: number) =>
    json<{ version: number }>(
      await reader.request.patch(groupPath, {
        headers: { ...headers(), "If-Match": `"${version}"` },
        data: { name },
      }),
      200,
    );
  const renamed = await rename("VII/A", group.version);
  try {
    const downloaded = reader.waitForEvent("download");
    await recap.getByRole("button", { name: "Unduh rekap" }).click();
    const file = await downloaded;
    const book = new ExcelJS.Workbook();
    await book.xlsx.readFile(await file.path());
    expect(book.worksheets[0]?.name).toMatch(/^rekap-presensi-VII-A-/);
    expect(book.worksheets[0]?.rowCount).toBeGreaterThan(1);
  } finally {
    await rename("4B", renamed.version);
  }

  // Refusal: a link to the register shows the recap instead, and the API refuses to open, list or change one.
  for (const view of ["harian", "bulanan", "tinjauan"]) {
    await reader.goto(`/attendance/students?unit=${unit}&tampilan=${view}&kelas=${classGroupId}`);
    await expect(recap.getByText(newcomer)).toBeVisible();
    await expect(recap.getByRole("button", { name: /Kirim|Koreksi|Ajukan/ })).toHaveCount(0);
  }
  expect(asks.filter((path) => /attendance\/(classes|class-groups|registers)/.test(path))).toEqual(
    [],
  );
  for (const path of [
    "classes",
    `class-groups/${classGroupId}/register-preview?day=${day}`,
    `held-registers?semesterId=${semester.id}`,
    "correction-requests",
  ]) {
    const answer = await reader.request.get(`/api/v1/attendance/${path}`, { headers: headers() });
    expect(answer.status(), path).toBe(403);
  }
  const written = await reader.request.post("/api/v1/attendance/registers", {
    headers: headers(),
    data: {
      classGroupId,
      day,
      basis,
      marks: pupils.map(({ id }) => ({ studentId: id, status: "hadir", late: false })),
    },
  });
  expect(written.status()).toBe(403);
  await reader.context().close();

  // The class picker of a homeroom teacher holds their own class alone.
  const mine = await json<{ items: { id: string }[] }>(
    await teacher.request.get(
      `/api/v1/attendance/semester-recaps/classes?semesterId=${semester.id}`,
      { headers: headers() },
    ),
    200,
  );
  expect(mine.items.map(({ id }) => id)).toEqual([classGroupId]);

  // The board sees how complete each school is, and no pupil.
  const board = await open("foundation_board", 1280);
  await refusedRead(board, /\/attendance\/foundation\/monthly-reports\?/, "yayasan", () =>
    board.goto("/foundation-org/attendance"),
  );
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

  /** The teacher's request waits; the principal opens and approves it. */
  async function approve(shows: RegExp | string, name: string) {
    await principal.goto(`/attendance/students?unit=${unit}&tampilan=tinjauan`);
    await principal
      .getByRole("main")
      .getByRole("button", { name: /Diajukan oleh Wati/ })
      .click();
    const dialog = principal.getByRole("dialog");
    await expect(dialog.getByText(shows).first()).toBeVisible();
    await shot(principal, name);
    await staleWrite(principal, name, "Setujui");
    await expect(dialog.getByText(shows).first()).toBeVisible();
    await dialog.getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByText("Tidak ada pengajuan yang menunggu")).toBeVisible();
    await capture(principal, `${name}-pulih`);
  }
  const reason = async (name: string) => {
    await sheet.getByRole("combobox", { name: "Alasan koreksi" }).click();
    await teacher.getByRole("option", { name }).click();
  };
  const ask = async (name: string) => {
    await staleWrite(teacher, name, "Ajukan");
    await sheet.getByRole("button", { name: "Ajukan", exact: true }).click();
    await expect(sheet).toBeHidden();
    await expect(teacher.getByText("Pengajuan terkirim")).toBeVisible();
    await capture(teacher, `${name}-pulih`);
  };

  // Another pupil joins: today's replacement is held in turn, and this time the class voids it.
  await enrol("Omar Hakim", "269902");
  await operator.context().close();
  await teacher.goto(`/attendance/students?unit=${unit}&tampilan=tinjauan`);
  await main.getByRole("button", { name: /Rombel 4A/ }).click();
  await sheet.getByRole("combobox", { name: "Yang diajukan" }).click();
  await teacher.getByRole("option", { name: "Batalkan presensi" }).click();
  await reason("Daftar murid berubah");
  await shot(teacher, "8-batalkan");
  await ask("8-batalkan");
  await approve("Presensi hari ini tidak dipakai lagi.", "9-putuskan-batal");
  await expect(principal.getByRole("main").getByText("Presensi ini dibatalkan.")).toBeVisible();
  await shot(principal, "10-dibatalkan");
  await principal.getByRole("tab", { name: "Semester" }).click();
  await expect(principal.getByRole("main").getByText("1 hari belum diisi").first()).toBeVisible();

  // A day whose correction window has passed. The live stack stores it as if marked then; see attendanceFixture.
  const past = expiredRegisterDay(day);
  if (fixed) expect(past >= semester.startsOn).toBe(true);
  if (past < semester.startsOn) {
    test.info().annotations.push({
      type: "not driven",
      description: "late correction: too early in the semester",
    });
    return;
  }
  const fixture = async (path: string, data: object) => {
    const answer = await teacher.request.post(`/api/_live/attendance/${path}`, {
      data: { unit, class: classGroupId, day: past, ...data },
    });
    expect(answer.status(), await answer.text()).toBe(204);
  };
  await fixture("open-day", {});
  const then = await json<Preview>(await preview(past), 200);
  await fixture("register", { basis: then.basis, pupils: then.pupils.map(({ id }) => id) });

  const pupil = school().students["4A"]![0]!.name;
  await refusedRead(teacher, /\/register-preview\?/, "lewat-batas", () =>
    teacher.goto(`/attendance/students?unit=${unit}&tanggal=${past}`),
  );
  await expect(main.getByText(/^Masa koreksi berakhir/)).toBeVisible();
  await shot(teacher, "11-lewat-batas");
  await main.getByRole("button", { name: "Ajukan koreksi" }).click();
  await mark(sheet.getByRole("listitem").filter({ hasText: pupil }), "Izin");
  await reason("Kabar dari wali");
  await shot(teacher, "12-ajukan-koreksi");
  await ask("12-ajukan-koreksi");
  await approve(pupil, "13-putuskan-koreksi");
  const amended = await json<{ accepted: { version: number; marks: { status: string }[] } }>(
    await preview(past),
    200,
  );
  expect(amended.accepted.version).toBe(2);
  expect(amended.accepted.marks.filter(({ status }) => status === "izin")).toHaveLength(1);
  await fixture("withdraw-day", {});
  expect((await preview(past)).status()).toBe(409);
  await refusedRead(teacher, /\/attendance\/semester-recaps\?.*purpose=view/, "riwayat", () =>
    teacher.goto(`/attendance/students?unit=${unit}&tampilan=semester`),
  );
  await expect(main.getByText("Kalender belum terkonfirmasi", { exact: true })).toBeVisible();
  const history = main.locator("details").filter({ hasText: pupil });
  await history.locator("summary").click();
  const original = history.getByRole("listitem").filter({ hasText: pupil });
  await expect(original.getByText("Izin", { exact: true })).toBeVisible();
  await expect(history.getByRole("button")).toHaveCount(0);
  await shot(teacher, "15-riwayat");
  await teacher.context().close();
});
