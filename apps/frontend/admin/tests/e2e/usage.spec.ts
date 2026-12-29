import { expect, test } from "@playwright/test";

import { id, serveConsole } from "./console-api";

const foundationId = id(1, 0);
const url = `/foundations/${foundationId}?tab=usage`;

test("weekly use shows warnings, holidays and monthly incident age", async ({ page }, info) => {
  await page.setViewportSize({ width: info.project.name === "mobile" ? 360 : 1280, height: 800 });
  await serveConsole(page);
  await page.clock.setFixedTime(new Date("2027-01-17T17:30:00Z"));
  await page.route("**/console/pilot-metrics?*", (route) => {
    const params = new URL(route.request().url()).searchParams;
    const week = {
      unitId: id(3, 0),
      weekStart: "2027-01-11",
      state: "below_target",
      activeShare: 7500,
      treasurersActive: 3,
      treasurersTotal: 4,
      homeroomActive: 0,
      homeroomTotal: 0,
      openDays: 5,
      dailyCloses: 5,
      depositsCount: 140,
      depositsTotal: 4200000,
      unexplainedDifferences: 2,
      cleanWeek: false,
    };
    return route.fulfill({
      json: {
        ...Object.fromEntries(params),
        weeks: [
          week,
          {
            ...week,
            weekStart: "2027-01-18",
            state: "no_school",
            activeShare: 0,
            openDays: 0,
            dailyCloses: 0,
            depositsCount: 0,
            depositsTotal: 0,
            unexplainedDifferences: 0,
          },
        ],
        months: [
          {
            month: "2027-01",
            criticalOpened: 1,
            criticalOverThreeWorkingDays: 1,
            maxCriticalAgeWorkingDays: 4,
          },
        ],
      },
    });
  });
  await page.goto(url);
  const tab = page.getByRole("tab", { name: "Tabungan" });
  await expect(tab).toHaveAttribute("aria-selected", "true");
  const school = page.getByRole("row").filter({ hasText: "Di bawah target 80%" });
  await expect(school).toContainText("TK Al-Hikmah");
  await expect(school).toContainText("75%");
  await expect(school).toContainText("4.200.000");
  const holiday = page.getByRole("row").filter({ hasText: "Libur" });
  await expect(holiday).toBeVisible();
  await expect(holiday).not.toContainText("%");
  await expect(
    page.getByRole("row").filter({ hasText: "Januari 2027" }).getByRole("cell"),
  ).toHaveText(["Januari 2027", "1", "1", "4"]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  const earlier = page.getByRole("button", { name: "4 minggu sebelumnya" });
  await earlier.focus();
  const request = page.waitForRequest("**/console/pilot-metrics?*");
  await page.keyboard.press("Enter");
  const params = new URL((await request).url()).searchParams;
  expect(params.get("foundationId")).toBe(foundationId);
  expect(params.get("to")).toBe("2026-12-28");
});

test("weekly use distinguishes loading, no records, refusal and retry", async ({ page }) => {
  await serveConsole(page);
  let release!: () => void;
  const ready = new Promise<void>((resolve) => {
    release = resolve;
  });
  let status = 200;
  await page.route("**/console/pilot-metrics?*", async (route) => {
    await ready;
    await route.fulfill({
      status,
      json: status === 200 ? { weeks: [], months: [] } : { status, title: "Error" },
    });
  });
  await page.goto(url);
  const panel = page.getByRole("tabpanel");
  await expect(panel.locator('[aria-busy="true"]')).toBeVisible();
  release();
  await expect(panel.getByText("Belum ada catatan mingguan")).toBeVisible();
  status = 403;
  await page.reload();
  await expect(panel.getByText("Akun ini tidak memiliki akses ke halaman ini.")).toBeVisible();
  status = 503;
  await page.reload();
  await expect(panel.getByRole("alert")).toBeVisible();
  status = 200;
  await panel.getByRole("button", { name: "Coba lagi" }).click();
  await expect(panel.getByText("Belum ada catatan mingguan")).toBeVisible();
});
