import { expect, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("student detail, NIK reveal, transfer and reinstatement at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/students?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const open = page.getByRole("button", { name: /^Murid Contoh/ });
    const change = async (name: string) => {
      await button("Ubah status").press("Enter");
      await page.getByRole("menuitem", { name }).press("Enter");
    };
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

    await button("Buka rapor").click();
    await expect(dialog.getByRole("article")).toContainText("2026/2027");
    await pick(dialog, "Semester", "Semester 2, 2025/2026");
    await expect(dialog.getByRole("article")).toContainText("3A");
    if (process.env.SHOTS)
      await page.screenshot({ path: `${process.env.SHOTS}/rapor-murid-${width}.png` });
    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);

    await change("Pindahkan sekolah");
    await pick(dialog, "Sekolah tujuan", "Sekolah lain di luar yayasan");
    await expect(dialog.getByLabel("Nama sekolah tujuan")).toBeVisible();
    await pick(dialog, "Sekolah tujuan", "MTs Contoh");
    await pickDate(dialog, "Tanggal berlaku", "2027-01-12");
    if (process.env.STUDENT_SCREENSHOTS) await shoot("transfer-" + width);
    await dialog.getByRole("button", { name: "Pindahkan sekolah" }).press("Enter");
    await expect(page.getByText("Data murid ini hanya bisa dilihat.")).toBeVisible();
    await expect(page.getByText("Pindah ke MTs Contoh pada 12 Januari 2027.")).toBeVisible();
    await expect(button("Ubah")).toHaveCount(0);
    await expect(button("Ubah status")).toHaveCount(0);
    if (process.env.STUDENT_SCREENSHOTS) await shoot("detail-" + width);

    await button("Kembali").click();
    await expect(open).toHaveCount(0);
    await pick(page, "Status murid", "Pindah sekolah");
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
    await page.getByRole("button", { name: /^Murid Pindahan/ }).press("Enter");
    await expect(dialog.getByText("MI Contoh")).toBeVisible();
    await expect(
      dialog.getByRole("definition").filter({ hasText: "15 Januari 2027" }),
    ).toBeVisible();
    await expect(dialog.getByText("17 Agustus 2014")).toBeVisible();
    await dialog.getByRole("button", { name: "Tolak" }).press("Enter");
    await expect(dialog.getByLabel("Alasan")).toBeVisible();
    await dialog.getByRole("button", { name: "Kembali" }).press("Enter");
    await dialog.getByLabel(/NIS baru/).fill("M-01");
    await dialog.getByRole("button", { name: "Terima murid" }).press("Enter");
    await expect(page.getByText("Murid diterima dan sekarang aktif di unit ini.")).toBeVisible();
    await pick(page, "Status mutasi", "Diterima");
    await expect(page.getByRole("listitem").filter({ hasText: "Diterima" })).toBeVisible();
    await expect(page.getByText("Murid Pindahan")).toHaveCount(0);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
  });
}
