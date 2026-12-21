import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("student detail, NIK reveal, transfer and reinstatement at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/students?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const open = button("Lihat Murid Contoh");
    await open.press("Enter");
    await expect(button("Kembali")).toBeFocused();
    await expect(page.getByText("************0001")).toBeVisible();
    await expect(page.getByText("Melihat NIK dicatat di log aktivitas")).toBeVisible();
    await button("Tampilkan").press("Enter");
    await expect(page.getByText("3201010101010001")).toBeVisible();
    await button("Sembunyikan").press("Enter");
    await expect(page.getByText("3201010101010001")).toHaveCount(0);
    const classes = page.locator("ol").first().getByRole("listitem");
    await expect(classes.nth(0)).toContainText("4A");
    await expect(classes.nth(1)).toContainText("30 Juni 2026");
    expect(page.url()).not.toContain("0001");

    await button("Pindahkan sekolah").press("Enter");
    await dialog
      .getByLabel("Sekolah tujuan", { exact: true })
      .selectOption("Sekolah lain di luar yayasan");
    await expect(dialog.getByLabel("Nama sekolah tujuan")).toBeVisible();
    await dialog.getByLabel("Sekolah tujuan", { exact: true }).selectOption("MTs Contoh");
    await dialog.getByLabel("Tanggal berlaku").fill("2027-01-12");
    if (process.env.STUDENT_SCREENSHOTS) await shoot("transfer-" + width);
    await dialog.getByRole("button", { name: "Pindahkan sekolah" }).press("Enter");
    await expect(page.getByText("Data siswa ini hanya bisa dilihat.")).toBeVisible();
    await expect(page.getByText("Pindah ke MTs Contoh pada 12 Januari 2027.")).toBeVisible();
    await expect(button("Ubah")).toHaveCount(0);
    await expect(button("Pindahkan sekolah")).toHaveCount(0);
    if (process.env.STUDENT_SCREENSHOTS) await shoot("detail-" + width);

    await button("Kembali").click();
    await expect(open).toHaveCount(0);
    await page.getByLabel("Status murid").selectOption("Pindah sekolah");
    await open.press("Enter");
    await button("Aktifkan kembali").press("Enter");
    await dialog.getByLabel("Alasan").fill("Mutasi salah dicatat");
    await dialog.getByRole("button", { name: "Aktifkan kembali" }).press("Enter");
    await expect(button("Ubah")).toBeVisible();
    await expect(page.locator("ol").last().getByRole("listitem")).toHaveCount(3);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );

    async function shoot(name: string) {
      await expect(page.locator("[data-sonner-toast]")).toHaveCount(0);
      await page.waitForTimeout(400); // the dialog has settled
      await page.screenshot({
        path: "../../../docs/specs/screenshots/0007-student-" + name + ".png",
        style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
      });
    }
  });

  test("incoming transfer is checked, then accepted at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/data-quality/transfers?lens=kelola&unit=" + unit);
    const dialog = page.getByRole("dialog");
    await expect(page.getByText("Dari MI Contoh, pindah 15 Januari 2027")).toBeVisible();
    await page.getByRole("button", { name: "Periksa" }).press("Enter");
    await expect(dialog.getByText("17 Agustus 2014")).toBeVisible();
    await dialog.getByRole("button", { name: "Tolak" }).press("Enter");
    await expect(dialog.getByLabel("Alasan")).toBeVisible();
    await dialog.getByRole("button", { name: "Kembali" }).press("Enter");
    await dialog.getByLabel(/NIS baru/).fill("M-01");
    await dialog.getByRole("button", { name: "Terima murid" }).press("Enter");
    await expect(page.getByText("Murid diterima dan sekarang aktif di unit ini.")).toBeVisible();
    await page.getByLabel("Status mutasi").selectOption("Diterima");
    await expect(page.getByRole("heading", { name: "Diterima" })).toBeVisible();
    await expect(page.getByText("Murid Pindahan")).toHaveCount(0);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
  });
}
