import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(`a school judges itself and records spending of its grant at ${width}`, async ({ page }) => {
    test.setTimeout(90_000);
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    const press = (name: string) => main.getByRole("button", { name, exact: true }).click();
    const opened = async (name: string) => {
      await expect(main.getByRole("heading", { level: 1, name })).toBeVisible({ timeout: 20_000 });
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
      ).toBeLessThanOrEqual(0);
    };
    const unit = await openSchoolHome(page);

    await page.goto(`/quality/self-eval?unit=${unit}`);
    await opened("Evaluasi Diri");
    await expect(main).toContainText("3 dari 6 butir sudah dinilai");
    await press("Lanjutkan");
    await opened("Butir 3 dari 6");
    await main.getByRole("radio", { name: "Baik", exact: true }).click();
    await press("Simpan dan lanjut");
    await opened("Butir 4 dari 6");
    await press("Kembali ke daftar butir");
    await expect(main).toContainText("4 dari 6 butir sudah dinilai");

    await page.goto(`/quality/rkas?unit=${unit}`);
    await expect(main).toContainText("Honor guru kelas", { timeout: 20_000 });
    await opened("RKAS");

    await page.goto(`/quality/bku?unit=${unit}`);
    await main
      .getByRole("button", { name: "Catat belanja Kertas HVS A4" })
      .click({ timeout: 20_000 });
    await dialog.getByLabel("Nominal").fill("7000000");
    await expect(dialog).toContainText("Melebihi sisa rencana Rp 6.600.000");
    await dialog.getByLabel("Nominal").fill("550000");
    await dialog.getByLabel("Toko atau penerima").fill("Toko Sinar");
    await dialog.getByLabel("Nomor bukti").fill("002");
    await dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(main).toContainText("Sisa Rp 6.050.000 dari Rp 6.600.000");
  });
}
