import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

for (const [width, month] of [
  [360, "2026-01"],
  [1280, "2026-03"],
] as const) {
  test(`record delivery of a monthly report at ${width} px`, async ({ browser }) => {
    test.setTimeout(120000);
    const page = await asRole(browser, "console", { width });
    const shot = async (name: string) => {
      const dir = process.env.CDK_LIVE_SHOTS;
      if (dir)
        await page.screenshot({
          path: `${dir}/${width}-report-${name}.png`,
          animations: "disabled",
          fullPage: true,
        });
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(
        true,
      );
    };
    await page.goto(`/foundations/${school().foundation}?tab=reports`);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    await expect(button("Buat laporan")).toBeVisible();
    await shot("list");
    await button("Buat laporan").click();
    const form = page.getByRole("dialog");
    await form.locator('input[name="month"]').fill(month);
    await form.getByLabel("Ketersediaan layanan").fill("99,87");
    await form.getByLabel("Hari pencadangan berhasil").fill("31");
    await form.getByRole("combobox", { name: "Uji pemulihan" }).click();
    await page.getByRole("option", { name: "Berhasil", exact: true }).click();
    await form.getByLabel("Catatan").fill("Uji pemulihan berikutnya bulan depan.");
    await shot("make");
    await form.getByRole("button", { name: "Buat laporan" }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Buat laporan" }).click();
    await expect(page.getByText("99,87%", { exact: true })).toBeVisible();
    await expect(page.getByText("Uji pemulihan berikutnya bulan depan.")).toBeVisible();
    await shot("detail");
    const pending = page.waitForEvent("download");
    await button("Unduh PDF").click();
    const file = await pending;
    expect(file.suggestedFilename()).toBe(`laporan-${month}.pdf`);
    expect(await file.failure()).toBeNull();
    await button("Catat pengiriman").click();
    await form.getByRole("combobox", { name: "Cara pengiriman" }).click();
    await page.getByRole("option", { name: "Email", exact: true }).click();
    await shot("delivery");
    await form.getByRole("button", { name: "Catat pengiriman" }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Catat pengiriman" }).click();
    await expect(page.getByText(/Dikirim melalui Email/)).toBeVisible();
    await expect(button("Catat pengiriman")).toHaveCount(0);
    await shot("sent");
    await button("Kembali ke daftar").click();
    await expect(page.getByRole("tabpanel").getByText("Terkirim").first()).toBeVisible();
    await page.context().close();
  });
}
