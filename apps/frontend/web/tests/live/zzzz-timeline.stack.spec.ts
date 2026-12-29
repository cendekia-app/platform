import { expect, test, type Page, type Browser } from "@playwright/test";

import { gallery } from "./family";
import { asRole, school } from "./stack";

async function show(page: Page, width: number, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.emulateMedia({ reducedMotion: "reduce" });
  await gallery(page, width, name);
  async function capture(dark: boolean) {
    await page.evaluate((on) => document.documentElement.classList.toggle("dark", on), dark);
    await page.waitForTimeout(200);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
    await page.screenshot({
      path: dir + "/" + name + "-" + width + "-" + (dark ? "dark" : "light") + ".png",
      animations: "disabled",
    });
  }
  await capture(false);
  await capture(true);
  await page.evaluate(() => document.documentElement.classList.remove("dark"));
}

const button = (page: Page, name: string) =>
  page.getByRole("button", { name, exact: true }).filter({ visible: true });
const headers = (unit: string) => ({ "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() });
async function prepareCalendar(
  browser: Browser,
  head: Page,
  teacher: Page,
  unit: string,
  width: number,
) {
  const response = await teacher.request.get("/api/v1/attendance/classes", {
    headers: headers(unit),
  });
  expect(response.status()).toBe(200);
  const { today, calendar } = (await response.json()) as { today: string; calendar: string };
  if (calendar === "unconfirmed") {
    const operator = await asRole(browser, "operator", { width });
    const proposal = await operator.request.post("/api/v1/setting/policy-changes", {
      headers: headers(unit),
      data: {
        key: "attendance.calendar_confirmed",
        value: { boolean: true },
        effectiveFrom: today,
        reason: "Kalender sudah diperiksa",
      },
    });
    expect(proposal.ok()).toBe(true);
    const change = (await proposal.json()) as { id: string };
    const decided = await head.request.post(
      "/api/v1/setting/policy-changes/" + change.id + "/approve",
      { headers: headers(unit), data: {} },
    );
    expect(decided.ok()).toBe(true);
    await operator.context().close();
  }
  return today;
}

// Other journeys may already have submitted this class. Make a correction in that case.
async function register(page: Page, unit: string, day: string, student: string) {
  const classGroupId = school().classes["4B"]!;
  const res = await page.request.get(
    "/api/v1/attendance/class-groups/" + classGroupId + "/register-preview?day=" + day,
    { headers: headers(unit) },
  );
  expect(res.status()).toBe(200);
  const { pupils, basis, accepted } = (await res.json()) as {
    pupils: { id: string }[];
    basis: string;
    accepted?: { id: string; version: number };
  };
  const marks = pupils.map(({ id }) => ({
    studentId: id,
    status: id === student ? "alpa" : "hadir",
    late: false,
  }));
  const correction = accepted ? "/" + accepted.id + "/corrections" : "";
  const sent = await page.request.post("/api/v1/attendance/registers" + correction, {
    headers: {
      ...headers(unit),
      ...(accepted ? { "If-Match": '"' + accepted.version + '"' } : {}),
    },
    data: { classGroupId, day, basis, marks, ...(accepted ? { reason: "entry_error" } : {}) },
  });
  expect(sent.status()).toBe(201);
}

async function retry(page: Page, path: string, url: string, width: number, name: string) {
  const pattern = "**/api/v1/search/" + path;
  await page.route(pattern, (route) => route.abort("failed"));
  await page.goto(url);
  const reload = button(page, "Muat ulang");
  await expect(reload).toBeVisible();
  await show(page, width, name + "-error");
  await page.unroute(pattern);
  await reload.click();
}

async function rule(head: Page, width: number, unit: string) {
  const url = "/configuration/automation?unit=" + unit;
  await retry(head, "rules", url, width, "rules");
  const edit = button(head, "Atur batas alpa");
  await expect(edit).toBeVisible();
  await show(head, width, "rules-start");
  await edit.click();
  const dialog = head.getByRole("dialog");
  const days = dialog.getByRole("combobox", { name: "Batas dalam satu pekan" });
  const save = button(head, "Simpan aturan");
  if (await days.getByText("Pilih jumlah hari").count()) {
    await save.click();
    await expect(dialog.getByText("Wajib diisi.")).toBeVisible();
    await show(head, width, "threshold-error");
  }
  await days.click();
  await head.getByRole("option", { name: "1 hari", exact: true }).click();
  await expect(dialog.getByText(/30 hari terakhir/)).toBeVisible();
  await dialog.getByRole("checkbox", { name: "Aktifkan aturan" }).check();
  await show(head, width, "threshold");
  await save.click();
  await expect(head.getByText("Aturan disimpan")).toBeVisible();
}

async function timeline(
  page: Page,
  width: number,
  unit: string,
  name: string,
  role: "head" | "home" | "counselor",
) {
  const url = "/people-data/timeline?unit=" + unit;
  if (role === "head") await retry(page, "timeline", url, width, "timeline");
  else await page.goto(url);
  const main = page.getByRole("main");
  await expect(main.getByText("Pilih murid untuk membuka catatannya")).toBeVisible();
  if (role === "head") await show(page, width, "timeline-start");
  const classes = main.getByRole("combobox", { name: "Kelas", exact: true });
  if (role !== "home") {
    await classes.click();
    await page.getByRole("option", { name: "4B", exact: true }).click();
  }
  const pupil = main
    .locator('button[aria-haspopup="dialog"]')
    .filter({ hasText: "Cari nama murid" });
  await expect(pupil).toBeEnabled();
  await pupil.press("Enter");
  const search = page.getByRole("dialog").getByRole("combobox");
  await search.fill(name);
  await expect(page.getByRole("option", { name, exact: true })).toBeVisible();
  await search.press("Enter");
  await expect(main.getByRole("heading", { name, exact: true })).toBeVisible();
  if (role === "counselor") {
    await expect(
      main
        .getByText("90 hari terakhir", { exact: true })
        .or(main.getByText("Belum ada catatan untuk murid ini")),
    ).toBeVisible();
    await expect(main.getByText("Alpa", { exact: true })).toHaveCount(0);
  } else await expect(main.getByText("Alpa", { exact: true }).first()).toBeVisible();
  await show(page, width, "timeline-" + role);
  if (role === "home") {
    const other = school().students["4B"]![0]!;
    await main.locator('button[aria-haspopup="dialog"]').filter({ hasText: name }).click();
    await page.getByRole("option", { name: other.name, exact: true }).click();
    const reveal = button(page, "Lihat tanggal hadir");
    await expect(reveal).toBeVisible();
    await expect(main.getByText("Alpa", { exact: true })).toHaveCount(0);
    await reveal.click();
    await expect(main.getByText("Hadir", { exact: true }).first()).toBeVisible();
    await show(page, width, "timeline-present");
    await button(page, "Sembunyikan tanggal hadir").click();
    await expect(main.getByText("Hadir", { exact: true })).toHaveCount(0);
  }
  if (role !== "home") {
    await classes.click();
    await page.getByRole("option", { name: "4A", exact: true }).click();
    await expect(main.getByText(name, { exact: true })).toHaveCount(0);
    await expect(main.getByText("Pilih murid untuk membuka catatannya")).toBeVisible();
  }
}

for (const [width, index] of [
  [1280, 2],
  [360, 3],
] as const) {
  test("weekly attendance follow-up at " + width + " px", async ({ browser }) => {
    test.setTimeout(360000);
    const unit = school().units[0];
    const pupil = school().students["4B"]![index]!;
    const head = await asRole(browser, "principal", { width });
    const teacher = await asRole(browser, "homeroom_4b", { width });
    head.setDefaultTimeout(15000);
    teacher.setDefaultTimeout(15000);
    const day = await prepareCalendar(browser, head, teacher, unit, width);
    await rule(head, width, unit);
    await retry(teacher, "follow-ups", "/attendance/follow-ups?unit=" + unit, width, "tasks");
    const empty = teacher.getByText("Belum ada tugas yang perlu ditindaklanjuti");
    await expect(empty).toBeVisible();
    await show(teacher, width, "tasks-start");
    await register(teacher, unit, day, pupil.studentId);
    await expect
      .poll(
        async () => {
          const result = await teacher.request.get("/api/v1/search/follow-ups", {
            headers: headers(unit),
          });
          if (!result.ok()) return false;
          const { items } = (await result.json()) as { items: { studentId: string }[] };
          return items.some((row) => row.studentId === pupil.studentId);
        },
        { timeout: 30000, intervals: [1000, 2000] },
      )
      .toBe(true);
    await button(teacher, "Muat ulang").click();
    const check = teacher.getByRole("button", { name: /^Periksa tugas/ });
    await expect(check).toBeVisible();
    await show(teacher, width, "tasks");
    await check.press("Enter");
    await teacher.keyboard.press("Escape");
    await expect(check).toBeFocused();
    await check.click();
    const dialog = teacher.getByRole("dialog");
    await expect(dialog.getByText("Alpa", { exact: true }).first()).toBeVisible();
    await show(teacher, width, "follow-up");
    await button(teacher, "Tandai selesai").click();
    await expect(empty).toBeVisible();
    await head.reload();
    const row = head.getByRole("listitem").filter({ hasText: pupil.name });
    await expect(row.getByText("Selesai", { exact: true })).toBeVisible();
    await show(head, width, "rules");
    await timeline(head, width, unit, pupil.name, "head");
    await head.context().close();
    await timeline(teacher, width, unit, pupil.name, "home");
    await teacher.context().close();
    const bk = await asRole(browser, "counselor", { width });
    await timeline(bk, width, unit, pupil.name, "counselor");
    await bk.context().close();
    const ordinary = await asRole(browser, "teacher", { width });
    await ordinary.goto("/people-data/timeline?unit=" + unit);
    await expect(
      ordinary.getByText("Catatan murid belum bisa dibuka dengan akun ini"),
    ).toBeVisible();
    const refused = await ordinary.request.get("/api/v1/search/timeline", {
      headers: headers(unit),
    });
    expect(refused.status()).toBe(403);
    await ordinary.context().close();
  });
}
