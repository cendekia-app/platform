import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("the office changes how a document is numbered at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/configuration/numbering?unit=" + unit);
    const row = page.getByRole("main").getByRole("listitem").filter({ hasText: "Kuitansi" });
    await expect(row).toContainText("KW/2026/004813");
    await shoot(page, "daftar-" + width);

    await row.getByRole("button").press("Enter");
    const form = page.getByRole("dialog");
    await form.getByRole("textbox", { name: "Format" }).fill("KWT/{romawi}/{tahun}/{urut:5}");
    await expect(form.getByText(/^Contoh: KWT\/[IVX]+\/20\d\d\/00001$/)).toBeVisible();
    await shoot(page, "ubah-" + width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    await form.getByRole("button", { name: "Simpan nomor" }).click();
    await expect(form).toHaveCount(0);
    await expect(row).toContainText(/KWT\/[IVX]+\/20\d\d\/00001/);
  });
}

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(400); // the sheet has settled
  await page.screenshot({
    path: `${dir}/${name}.png`,
    style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
  });
}
