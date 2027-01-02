import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(`overdue invoices precede the aging detail at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: width === 360 ? 780 : 800 });
    await page.clock.install({ time: new Date("2026-12-16T10:20:00+07:00") });
    const unit = await openSchoolHome(page);
    await page.goto(`/billing/receivables?unit=${unit}`);
    const main = page.getByRole("main");
    const rows = main.getByRole("listitem").filter({ has: page.getByRole("button") });
    await expect(rows).toHaveCount(6);
    await expect(rows.nth(width === 360 ? 0 : 2)).toBeInViewport({ ratio: 1 });
    const date = main.getByText("Per 16 Desember 2026", { exact: true });
    await expect(date).toBeVisible();
    expect(await date.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
    await expect(main.getByText(/Cocok dengan buku besar sampai 15 Desember 2026/)).toBeVisible();
    await expect(main.getByText("Rp 1.775.000", { exact: true })).toBeVisible();
    const details = main.locator("summary");
    await main.getByRole("tab", { name: "Umur tunggakan" }).focus();
    await page.keyboard.press("Tab");
    await expect(details).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(main.getByText("Belum jatuh tempo", { exact: true })).toBeVisible();
    await page.keyboard.press("Space");
    await expect(rows.first()).toBeInViewport({ ratio: 1 });
    await page.keyboard.press("Tab");
    await expect(main.getByRole("combobox")).toBeFocused();
    await page.keyboard.press("Tab");
    await expect(rows.first().getByRole("button")).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(page.getByRole("dialog")).toBeVisible();
  });
}
