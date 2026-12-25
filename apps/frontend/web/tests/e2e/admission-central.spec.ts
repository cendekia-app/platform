import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

async function shoot(page: Page, name: string, width: number) {
  expect(
    await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
  ).toBeLessThanOrEqual(0);
  const dir = process.env["SHOTS"];
  if (dir) await page.screenshot({ path: `${dir}/satu-yayasan-${name}-${width}.png` });
}

for (const width of [360, 1280]) {
  test(`a class goes on to the next school and the board sees every school at ${width}`, async ({
    page,
  }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    const unit = await openSchoolHome(page);

    await page.goto(`/admissions/onward?unit=${unit}`);
    await expect(main.getByText("Belum ada murid yang didaftarkan")).toBeVisible({
      timeout: 20_000,
    });
    await shoot(page, "1-kosong", width);
    await main.getByRole("button", { name: "Daftarkan murid" }).click();
    const next = dialog.getByRole("button", { name: "Lanjut" });
    await next.click();
    await expect(dialog.getByRole("alert")).toHaveText("Pilih gelombang tujuan.");
    await dialog.getByRole("radio", { name: /Khusus murid yayasan/ }).click();
    await shoot(page, "2-tujuan", width);
    await next.click();

    // Who cannot go is named with what is missing before anything is sent.
    await dialog.getByRole("combobox", { name: "Kelas" }).click();
    await page.getByRole("option").first().click();
    await expect(dialog.getByText("Nomor HP wali belum diisi").first()).toBeVisible();
    await next.click();
    await expect(dialog.getByRole("alert")).toHaveText("Pilih paling sedikit satu murid.");
    await dialog.getByRole("checkbox", { name: "Pilih semua" }).click();
    await next.click();
    await expect(dialog.getByRole("alert")).toHaveText(/Minta persetujuan setiap wali/);
    await dialog.getByRole("checkbox", { name: /^Wali setiap murid/ }).click();
    await shoot(page, "3-murid", width);
    await next.click();
    await shoot(page, "4-periksa", width);
    await dialog.getByRole("button", { name: /^Daftarkan \d+ murid$/ }).click();

    // The codes are shown once, so only the button closes them.
    const codes = page.getByRole("alertdialog");
    await expect(codes).toContainText("DEMO-1000-CNTH-2000");
    await shoot(page, "5-kode", width);
    await page.keyboard.press("Escape");
    await expect(codes).toBeVisible();
    await codes.getByRole("button", { name: "Selesai" }).click();
    await expect(codes).toHaveCount(0);
    await expect(main.getByText("Menunggu diperiksa sekolah").first()).toBeVisible();
    await shoot(page, "6-terkirim", width);

    await page.goto("/foundation-org/admissions");
    await expect(main.getByText("Belum ada gelombang")).toBeVisible({ timeout: 20_000 });
    await shoot(page, "7-pengurus", width);
  });

  test(`a family finds every school of the foundation at ${width}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/daftar/yayasan/bina-contoh");
    await expect(page.getByRole("heading", { name: "Daftar ke Yayasan Bina Contoh" })).toBeVisible({
      timeout: 20_000,
    });
    await expect(page.getByRole("link", { name: /^Daftar ke / })).toHaveAttribute(
      "href",
      "/daftar/sekolah-satu",
    );
    await expect(page.getByText("Belum ada pendaftaran yang dibuka.")).toBeVisible();
    await shoot(page, "8-keluarga", width);
  });
}
