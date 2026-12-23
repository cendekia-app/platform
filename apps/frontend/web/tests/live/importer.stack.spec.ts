import { expect, test, type Page } from "@playwright/test";

import { asRole, school } from "./stack";

async function capture(page: Page, name: string, width: number) {
  const out = process.env.IMPORT_SHOTS;
  if (!out) return;
  const sizes = width === 360 ? [360, 320, 390] : [1280, 768, 1024, 1440];
  for (const w of sizes) {
    await page.setViewportSize({ width: w, height: w < 600 ? 780 : 900 });
    for (const mode of ["light", "dark"] as const) {
      await page.emulateMedia({ colorScheme: mode, reducedMotion: "reduce" });
      await page.evaluate(async (theme) => {
        document.documentElement.classList.toggle("dark", theme === "dark");
        await document.fonts.ready;
        await Promise.all(
          document
            .getAnimations()
            .filter((a) => a.effect?.getComputedTiming().iterations === 1)
            .map((a) => a.finished.catch(() => undefined)),
        );
      }, mode);
      await page.screenshot({
        path: out + "/" + name + "-" + w + "-" + mode + ".png",
        fullPage: true,
      });
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        w,
      );
    }
  }
  await page.setViewportSize({ width, height: 800 });
}
for (const width of [360, 1280]) {
  test("operator checks and corrects a spreadsheet " + width, async ({ browser }) => {
    test.setTimeout(120000);
    const page = await asRole(browser, "operator", { width });
    try {
      const unit = school().units[0];
      await page.goto("/data-quality/import?unit=" + unit);
      await expect(page.getByText("Jenis data", { exact: true })).toBeVisible();
      await capture(page, "upload", width);
      const template = page.waitForEvent("download");
      await page.getByRole("button", { name: "Unduh templat" }).click();
      expect(await (await template).failure()).toBeNull();
      await page.getByRole("combobox").first().click();
      await page.getByRole("option", { name: "Murid", exact: true }).click();
      await page.locator("input[type=file]").setInputFiles({
        name: "sekolah.csv",
        mimeType: "text/csv",
        buffer: Buffer.from(
          "Nama Lengkap,Jenis Kelamin,Tanggal Lahir,NIS\nMurid Uji,L,2014-01-12,89" +
            width +
            "\nBaris Uji,L,31/02/2015,99" +
            width +
            "\n",
        ),
      });
      await page.getByRole("button", { name: "Periksa berkas" }).click();
      const omit = page.getByRole("button", { name: "Lewati baris" });
      await expect(omit).toHaveCount(1);
      await capture(page, "review", width);
      await page.reload();
      await expect(omit).toHaveCount(1);
      const file = page.waitForEvent("download");
      await page.getByRole("button", { name: "CSV", exact: true }).click();
      expect(await (await file).failure()).toBeNull();
      await omit.click();
      const save = page.getByRole("button", { name: "Simpan", exact: true });
      await expect(page.getByText("Murid (Baris 2)", { exact: true })).toBeVisible();
      const warning = page.getByRole("checkbox", { name: "Saya sudah memeriksa peringatan ini" });
      if (await warning.isVisible()) {
        await expect(save).toBeDisabled();
        await warning.press("Space");
        await expect(warning).toBeChecked();
      }
      await expect(save).toBeEnabled();
      await save.click();
      await page.getByRole("button", { name: "Simpan data" }).click();
      await expect(page.getByText("Data sudah tersimpan.")).toBeVisible();
      await capture(page, "committed", width);
      await page.goto("/data-quality/readiness?unit=" + unit);
      await expect(page.getByText("Data yang sudah terisi")).toBeVisible();
      await capture(page, "completeness", width);
    } finally {
      await page.context().close();
    }
  });
  test("operator exports a filtered list " + width, async ({ browser }) => {
    test.setTimeout(90000);
    const page = await asRole(browser, "operator", { width });
    try {
      await page.goto("/people-data/students?unit=" + school().units[0]);
      await page.getByRole("button", { name: "Ekspor", exact: true }).click();
      await page.getByRole("menuitem", { name: "Excel" }).click();
      const download = page.waitForEvent("download");
      await page.getByRole("button", { name: "Unduh", exact: true }).click();
      expect(await (await download).failure()).toBeNull();
      await page.getByText("Lihat ekspor").click();
      await expect(page.getByText("Siap diunduh").first()).toBeVisible();
      await capture(page, "exports", width);
    } finally {
      await page.context().close();
    }
  });
}
