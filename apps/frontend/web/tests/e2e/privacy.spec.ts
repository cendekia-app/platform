import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("the office answers requests about personal data at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/integration/privacy?unit=" + unit);
    const rows = page.getByRole("main").getByRole("listitem");
    // The one due first is on top, and the words say how urgent it is (UX-004).
    await expect(rows.nth(0)).toContainText("Terlambat 2 jam");
    await expect(rows.nth(1)).toContainText("Jatuh tempo dalam 5 jam");
    await expect(rows.nth(2)).toContainText("Jatuh tempo dalam 2 hari");
    await shoot(page, "permintaan-" + width);

    await rows.nth(1).getByRole("button").click();
    const sheet = page.getByRole("dialog");
    await expect(sheet.getByRole("heading", { name: "Melihat data" })).toBeVisible();
    await sheet.getByRole("button", { name: "Mulai proses" }).click();
    await expect(sheet.getByText("Diproses")).toBeVisible();
    await shoot(page, "rincian-" + width);
    await sheet.getByRole("button", { name: "Selesaikan" }).click();
    // Closing a request needs the outcome in words.
    await sheet.getByRole("button", { name: "Selesaikan" }).click();
    await expect(sheet.getByRole("textbox", { name: "Hasil" })).toBeFocused();
    await expect(sheet.getByText("Wajib diisi.")).toBeVisible();
    await sheet.getByRole("textbox", { name: "Hasil" }).fill("Salinan data diserahkan langsung.");
    await sheet.getByRole("button", { name: "Selesaikan" }).click();
    await expect(sheet.getByText("Selesai", { exact: true })).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(rows).toHaveCount(2);

    await page.getByRole("button", { name: "Catat permintaan" }).click();
    await sheet.getByRole("button", { name: "Simpan permintaan" }).click();
    await expect(sheet.getByText("Wajib diisi.").first()).toBeVisible();
    await pickStudent(page);
    await choose(page, "Permintaan", "Membatasi penggunaan data");
    await choose(page, "Pemeriksaan identitas", "Kartu identitas diperiksa");
    await shoot(page, "catat-" + width);
    await sheet.getByRole("button", { name: "Simpan permintaan" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(rows.filter({ hasText: "Membatasi penggunaan data" })).toHaveCount(1);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });

  test("the office records and withdraws a guardian's consent at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/integration/privacy?unit=" + unit);
    await page.getByRole("tab", { name: "Persetujuan" }).click();
    await pickStudent(page);
    const row = page.getByRole("listitem").filter({ hasText: "Foto kegiatan" });
    await expect(row).toContainText("Belum ditanya");
    await row.getByRole("button").click();
    const sheet = page.getByRole("dialog");
    await expect(sheet.getByText("Versi 2")).toBeVisible();
    await sheet.getByRole("radio", { name: "Setuju", exact: true }).click();
    // No proof, no record (UX-003).
    await sheet.getByRole("button", { name: "Simpan jawaban" }).click();
    await expect(sheet.getByText("Lampirkan foto formulir yang ditandatangani.")).toBeVisible();
    await sheet.locator('input[type="file"]').setInputFiles({
      name: "formulir.png",
      mimeType: "image/png",
      buffer: Buffer.from(
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
        "base64",
      ),
    });
    await shoot(page, "jawaban-" + width);
    const form = page.waitForRequest(/document\/uploads$/);
    await sheet.getByRole("button", { name: "Simpan jawaban" }).click();
    expect((await form).postDataJSON()).toMatchObject({
      purpose: "privacy.consent_form",
      contentType: "image/jpeg",
    });
    await expect(sheet).toHaveCount(0);
    await expect(row).toContainText("Setuju");
    await shoot(page, "persetujuan-" + width);

    await row.getByRole("button").click();
    await sheet.getByRole("radio", { name: "Disaksikan langsung" }).click();
    await shoot(page, "cabut-" + width);
    await sheet.getByRole("button", { name: "Cabut persetujuan" }).click();
    await expect(row).toContainText("Dicabut");

    await page.getByRole("tab", { name: "Pemberitahuan" }).click();
    await expect(page.getByText("Versi 2, berlaku mulai 13 Juli 2026")).toBeVisible();
    const download = page.waitForEvent("download");
    await page.getByRole("button", { name: "Unduh PDF" }).click();
    expect((await download).suggestedFilename()).toBe("pemberitahuan-privasi-v2.pdf");
    await shoot(page, "pemberitahuan-" + width);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });
}

async function pickStudent(page: Page) {
  await page.getByRole("searchbox", { name: /[Mm]urid/ }).fill("murid");
  await page.getByRole("button", { name: /Murid Contoh/ }).click();
}
async function choose(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label, exact: true }).click();
  await page.getByRole("option", { name: option, exact: true }).click();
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
