import { expect, test, type Locator, type Page } from "@playwright/test";

async function moveFocus(page: Page, target: Locator, key: "Tab", limit = 14) {
  await expect(target).toBeVisible();
  async function advance(remaining: number): Promise<void> {
    if (await target.evaluate((element) => element === document.activeElement)) return;
    if (remaining === 0) {
      await expect(target).toBeFocused();
      return;
    }
    await page.keyboard.press(key);
    await advance(remaining - 1);
  }
  await advance(limit);
}

async function chooseWorkspace(
  page: Page,
  current: string,
  next: string,
  itemName: string | RegExp = next,
) {
  const workspace = (unit: string) =>
    page.getByRole("button", { name: `Pilih lembaga, sekarang ${unit}`, exact: true });
  await workspace(current).press("Enter");
  const menu = page.getByRole("menu");
  const choices = menu.getByRole("menuitemradio");
  const item = menu.getByRole("menuitemradio", { name: itemName });
  await expect(item).toBeVisible();
  // Roving focus changes asynchronously; do not send a second arrow until the first takes effect.
  const count = await choices.count();
  async function advance(index: number): Promise<void> {
    await expect(choices.nth(index)).toBeFocused();
    if (
      index + 1 === count ||
      (await item.evaluate((element) => element === document.activeElement))
    ) {
      return;
    }
    await page.keyboard.press("ArrowDown");
    await advance(index + 1);
  }
  await advance(0);
  await expect(item).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(workspace(next)).toBeVisible();
  await expect(item).toHaveCount(0);
}

function attendanceTicks(page: Page) {
  const chart = page.locator("section").filter({
    has: page.getByRole("heading", { name: /^Kehadiran murid,/i }),
  });
  return chart.locator("svg text").filter({ hasText: /^\d{1,2} Des$/ });
}

async function expectNoHorizontalOverflow(page: Page) {
  const main = page.getByRole("main");
  expect(await main.evaluate((node) => node.scrollWidth - node.clientWidth)).toBeLessThanOrEqual(0);
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
  ).toBeLessThanOrEqual(0);
}

for (const theme of ["light", "dark"]) {
  test(`school range and foundation snapshot can be reached by keyboard (${theme})`, async ({
    page,
    isMobile,
  }) => {
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    if (isMobile) await page.setViewportSize({ width: 320, height: 704 });
    // December 14 in UTC, December 15 in Jakarta.
    await page.clock.setFixedTime(new Date("2026-12-14T17:30:00Z"));
    await page.goto("/?lens=kelas");
    const sourceDate = page.getByText("Ringkasan per 15 Des 2026", { exact: true });
    const reportTerm = page.getByText("Semester ganjil 2026/2027", { exact: true });
    const picker = page.getByRole("button", { name: /^Periode kehadiran:/i });
    await expect(sourceDate).toHaveAttribute("datetime", "2026-12-15");
    await expect(reportTerm).toBeVisible();
    await expect(page.getByText("Desember 2026", { exact: true })).toBeVisible();
    await expect(picker).toHaveCount(0);
    await expectNoHorizontalOverflow(page);

    await chooseWorkspace(page, "Semua lembaga", "SD Bina Bangsa");
    await expect(picker).toHaveAccessibleName(/30 hari terakhir$/);
    await picker.focus();
    await page.keyboard.press("Shift+Tab");
    await page.keyboard.press("Tab");
    await expect(picker).toBeFocused();
    await page.keyboard.press("Enter");
    const today = page.getByRole("button", { name: "Hari ini", exact: true });
    await moveFocus(page, today, "Tab");
    await page.keyboard.press("Enter");
    await expect(picker).toHaveAccessibleName(/hari ini$/i);
    await expect(today).toHaveCount(0);
    await expect(picker).toBeFocused();
    await expect(attendanceTicks(page)).toHaveText(["15 Des"]);
    const todayCard = page.getByRole("link", { name: /Kehadiran murid.*hari ini/ });
    const todayValue = await todayCard.textContent();
    const todayDate = page.getByText("Selasa, 15 Desember 2026", { exact: true });
    await expect(todayDate).toBeVisible();

    await picker.press("Space");
    const custom = page.getByRole("button", { name: "Rentang khusus", exact: true });
    await moveFocus(page, custom, "Tab");
    await page.keyboard.press("Enter");
    const calendarToday = page.getByRole("button", { name: "15 Desember 2026", exact: true });
    await moveFocus(page, calendarToday, "Tab");
    const apply = page.getByRole("button", { name: "Terapkan", exact: true });
    await expect(apply).toBeDisabled();
    await page.keyboard.press("ArrowUp");
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("ArrowRight");
    await expect(page.getByRole("button", { name: "10 Desember 2026", exact: true })).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(apply).toBeDisabled();
    await page.keyboard.press("ArrowRight");
    await page.keyboard.press("ArrowRight");
    await expect(page.getByRole("button", { name: "12 Desember 2026", exact: true })).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(apply).toBeEnabled();
    await page.keyboard.press("Tab");
    await expect(apply).toBeFocused();
    await expect(apply).toBeInViewport();
    await page.keyboard.press("Enter");
    await expect(apply).toHaveCount(0);
    await expect(picker).toBeFocused();
    await expect(attendanceTicks(page)).toHaveText(["10 Des", "11 Des", "12 Des"]);
    await expectNoHorizontalOverflow(page);

    const trend = page.locator("section").filter({
      has: page.getByRole("heading", { name: /^Kehadiran murid,/i }),
    });
    const trendDelta = trend.getByText("dari periode lalu", { exact: true });
    await expect(trendDelta).toBeVisible();
    const trendPoints = trend.getByText(/^[+−]\d+(,\d)? \p{L}+ persentase$/u);
    await expect(trendPoints).toBeVisible();
    await expect(todayCard).not.toContainText("dibanding periode lalu");
    await expect(todayCard).toHaveText(todayValue ?? "", { useInnerText: false });
    await picker.press("Enter");
    const compare = page.getByRole("switch", { name: "Bandingkan dengan periode lalu" });
    await compare.press("Space");
    await expect(compare).not.toBeChecked();
    await expect(trendDelta).toHaveCount(0);
    await expect(trendPoints).toHaveCount(0);
    await expect(todayCard).toHaveText(todayValue ?? "", { useInnerText: false });
    await expect(todayDate).toBeVisible();
    await compare.press("Space");
    await expect(compare).toBeChecked();
    await compare.press("Escape");
    await expect(compare).toHaveCount(0);
    await expect(picker).toBeFocused();

    await picker.press("Enter");
    await moveFocus(
      page,
      page.getByRole("button", { name: "10 Desember 2026", exact: true }),
      "Tab",
    );
    await page.keyboard.press("ArrowLeft");
    await page.keyboard.press("Enter");
    await expect(apply).toBeDisabled();
    await page.keyboard.press("Escape");
    await expect(picker).toBeFocused();
    await expect(attendanceTicks(page)).toHaveText(["10 Des", "11 Des", "12 Des"]);

    await chooseWorkspace(page, "SD Bina Bangsa", "SMP Bina Bangsa");
    await expect(picker).toHaveAccessibleName(/10 Des – 12 Des 2026$/);
    await expect(attendanceTicks(page)).toHaveText(["10 Des", "11 Des", "12 Des"]);

    await chooseWorkspace(page, "SMP Bina Bangsa", "Semua lembaga", /^Semua lembaga/);
    await expect(sourceDate).toBeVisible();
    await expect(reportTerm).toBeVisible();
    await expect(picker).toHaveCount(0);
    await expect(page.getByRole("switch", { name: "Bandingkan dengan periode lalu" })).toHaveCount(
      0,
    );
    await expectNoHorizontalOverflow(page);
  });
}

test("a 367-day draft stays uncommitted and announces the date-range limit", async ({
  page,
  isMobile,
}) => {
  await page.setViewportSize({ width: isMobile ? 320 : 360, height: 704 });
  await page.clock.setFixedTime(new Date("2025-01-02T04:00:00Z"));
  await page.goto("/");
  await chooseWorkspace(page, "Semua lembaga", "SD Bina Bangsa");
  if (!isMobile)
    await page.locator("html").evaluate((root) => {
      root.style.fontSize = "200%";
    });

  const picker = page.getByRole("button", { name: /^Periode kehadiran:/i });
  await expect(picker).toHaveAccessibleName(/30 hari terakhir$/);
  await picker.press("Enter");
  await page.getByRole("button", { name: "Rentang khusus", exact: true }).press("Enter");
  const range = page.getByRole("group", { name: "Rentang khusus", exact: true });
  await expect(page.getByRole("switch", { name: "Bandingkan dengan periode lalu" })).toBeChecked();
  await range.getByRole("button", { name: "1 Januari 2025", exact: true }).click();
  async function stepBack(months: number): Promise<void> {
    if (months === 0) return;
    await range.getByRole("button", { name: "Bulan sebelumnya" }).click();
    await stepBack(months - 1);
  }
  await stepBack(12);
  await range.getByRole("button", { name: "1 Januari 2024", exact: true }).click();

  const error = range.getByRole("alert");
  await expect(error).toContainText("maksimal 366 hari");
  await expect(error).toHaveCSS("font-size", isMobile ? "14px" : "28px");
  await expect(range).toHaveAccessibleDescription(/maksimal 366 hari/);
  await expect(range).toHaveAttribute("aria-invalid", "true");
  await expect(range.getByRole("button", { name: "Terapkan", exact: true })).toBeDisabled();
  await expect(picker).toHaveAccessibleName(/30 hari terakhir$/);
  await range.getByRole("button", { name: "1 Januari 2024", exact: true }).press("Escape");
  await expect(range).toHaveCount(0);
  await expect(picker).toBeFocused();
  await expect(picker).toHaveAccessibleName(/30 hari terakhir$/);
});
