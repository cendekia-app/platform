import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

test.use({ hasTouch: true });

for (const width of [360, 1280]) {
  test(`the principal can reach an unfinished register at ${width}px`, async ({ page }) => {
    const height = width === 360 ? 780 : 800;
    await page.setViewportSize({ width, height });
    await page.clock.install({ time: new Date("2026-12-16T10:20:00+07:00") });
    const unit = await openSchoolHome(page);
    await page.goto(`/attendance/students?unit=${unit}`);
    const main = page.getByRole("main");
    const rows = main.getByRole("listitem");
    await expect(rows.first()).toContainText("Belum diisi");
    await expect(main.getByText("48 dari 53 murid")).toBeVisible();
    const date = main.getByRole("button", { name: /^Tanggal presensi:/ });
    expect(
      await date.evaluate((button) => button.getBoundingClientRect().height),
    ).toBeGreaterThanOrEqual(44);
    const visible = await rows.evaluateAll(
      (items) =>
        items.filter((item) => {
          const button = item.querySelector("button");
          if (!button) throw new Error("Expected a register button in every class row");
          const box = button.getBoundingClientRect();
          return box.top >= 0 && box.bottom <= innerHeight && box.height >= 44;
        }).length,
    );
    expect(visible).toBeGreaterThanOrEqual(width === 360 ? 2 : 3);
    await page.locator("html").evaluate((root) => (root.style.fontSize = "200%"));
    expect(await main.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
    await main.getByRole("tab", { name: "Harian" }).focus();
    await page.keyboard.press("Tab");
    await expect(rows.first().getByRole("button")).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(main.getByRole("heading", { name: "Rombel 4A" })).toBeVisible();
  });
}
