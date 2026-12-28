import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(`a school sees what waits, what it owes and what moved at ${width}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.clock.setFixedTime(new Date("2026-12-14T09:00:00+07:00"));
    const shot = async (name: string) => {
      const dir = process.env["SHOTS"];
      if (dir)
        await page.screenshot({ path: `${dir}/transfer-${name}-${width}.png`, fullPage: true });
    };
    const main = page.getByRole("main");
    const unit = await openSchoolHome(page);
    await page.goto(`/accounting/transfers?unit=${unit}`);
    await expect(
      main.getByRole("heading", { level: 1, name: "Transfer antarlembaga" }),
    ).toBeVisible({ timeout: 20_000 });
    await expect(main.getByRole("button", { name: "Uang sudah masuk" })).toBeVisible();
    await shot("halaman");
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);

    // The rest of a month that was partly sent, not the whole month again.
    await main.getByRole("button", { name: "Kirim Iuran yayasan November 2026" }).click();
    const form = page.getByRole("dialog");
    await expect(form.getByLabel("Nominal")).toHaveValue(/410\.000/);
    await expect(form.getByLabel("Keterangan")).toHaveValue("Iuran yayasan November 2026");
    await shot("kirim");
    await form.getByRole("button", { name: "Batal" }).click();

    await main.getByRole("button", { name: "Uang sudah masuk" }).click();
    await expect(form.getByRole("heading")).toContainText("7.500.000 dari Kantor Yayasan");
    await shot("terima");
    await form.getByRole("button", { name: "Batal" }).click();

    await main.getByRole("button", { name: /Buku cerita bersama/ }).click();
    await expect(form).toContainText("Uangnya belum ada di rekening kami");
    await shot("rincian");
  });
}
