import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("cards are printed for a class, replaced and blocked at " + width, async ({ page }) => {
    await page.addInitScript(() => {
      window.print = () => undefined;
    });
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    const paper = page.locator(".doc-print .doc-card");
    const printed = async () => {
      await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
      await expect(paper).toHaveCount(0);
    };
    await page.goto(`/people-data/cards?unit=${unit}`);
    await expect(main.getByText("Belum ada kartu").filter({ visible: true }).first()).toBeVisible();
    await shoot(page, "1-daftar-" + width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    const everyone = page
      .getByRole("button", { name: /^Cetak kartu .*\(\d+\)$/ })
      .filter({ visible: true });
    const count = Number(/\((\d+)\)/.exec((await everyone.textContent()) ?? "")?.[1]);
    await everyone.click();
    await expect(paper).toHaveCount(count);
    await page.emulateMedia({ media: "print" });
    const box = await paper.first().boundingBox();
    expect(((box?.width ?? 0) / 96) * 25.4).toBeCloseTo(85.6, 0);
    expect(((box?.height ?? 0) / 96) * 25.4).toBeCloseTo(54, 0);
    if (width === 1280) await shoot(page, "cetak");
    if (width === 1280 && process.env.SHOTS)
      await page.pdf({ path: `${process.env.SHOTS}/kartu.pdf`, preferCSSPageSize: true });
    await page.emulateMedia({ media: null });
    await printed();
    await expect(
      main.getByText("Aktif", { exact: true }).filter({ visible: true }).first(),
    ).toBeVisible();

    const first = main.getByRole("button", { name: /Aktif/ }).first();
    await first.click();
    await shoot(page, "2-kartu-" + width);
    await dialog.getByRole("button", { name: "Ganti kartu" }).click();
    await dialog.getByRole("radio", { name: "rusak" }).click();
    await shoot(page, "3-ganti-" + width);
    await dialog.getByRole("button", { name: "Ganti kartu" }).click();
    await expect(paper).toHaveCount(1);
    await printed();
    await first.click();
    await dialog.getByRole("button", { name: "Blokir kartu" }).click();
    await dialog.getByRole("button", { name: "Blokir kartu" }).click();
    await expect(main.getByText("Diblokir: hilang").filter({ visible: true })).toBeVisible();
    await main.getByRole("tab", { name: "Pegawai" }).click();
    await expect(main.getByText("Belum ada kartu").filter({ visible: true }).first()).toBeVisible();
    await shoot(page, "4-pegawai-" + width);
  });
}

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/kartu-${name}.png` });
}
