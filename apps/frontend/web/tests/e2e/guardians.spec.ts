import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("guardian matching, linking, primary and history at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/students?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const within = (name: string) => dialog.getByRole("button", { name, exact: true });
    const row = (name: string) => page.getByRole("listitem").filter({ hasText: name });
    await button("Lihat Murid Contoh").press("Enter");
    await expect(row("Ibu Contoh")).toContainText("Wali utama");

    // A guardian of a sibling unit is found by an exact NIK and shown masked.
    await button("Tambah wali").press("Enter");
    await dialog.getByLabel("NIK", { exact: true }).fill("320123");
    await within("Cari").press("Enter");
    await expect(dialog.getByText("Isi NIK dengan 16 angka.")).toBeVisible();
    await dialog.getByLabel("NIK", { exact: true }).fill("3201234567890001");
    await dialog.getByLabel("NIK", { exact: true }).press("Enter");
    await expect(dialog.getByRole("radio", { name: /W\*{3} C\*{5}/ })).toBeChecked();
    await expect(dialog.getByText("Wati")).toHaveCount(0);
    await dialog.getByLabel("Hubungan dengan murid").selectOption("Wali");
    await expect(dialog.getByText("Ibu Contoh tidak lagi menjadi wali utama.")).toHaveCount(0);
    await dialog.getByLabel("Jadikan wali utama").press("Space");
    await expect(dialog.getByText("Ibu Contoh tidak lagi menjadi wali utama.")).toBeVisible();
    await shoot(page, "link-" + width);
    await within("Hubungkan").press("Enter");
    await expect(page.getByText("Data wali tersimpan.")).toBeVisible();
    await expect(row("Wati Contoh")).toContainText("Wali utama");
    await expect(row("Ibu Contoh")).not.toContainText("Wali utama");
    expect(page.url()).not.toMatch(/3201|wati|guardian/i);

    // The same phone needs a second look before a new guardian is registered.
    await button("Tambah wali").press("Enter");
    await dialog.getByLabel("Cari berdasarkan").selectOption("Nomor HP");
    await dialog.getByLabel("Nomor HP", { exact: true }).last().fill("0813 0000 0009");
    await within("Cari").press("Enter");
    await expect(dialog.getByText("Belum ada wali dengan nomor ini di yayasan.")).toBeVisible();
    await within("Daftarkan wali baru").press("Enter");
    await expect(dialog.getByLabel(/Nomor HP/)).toHaveValue("0813 0000 0009");
    await dialog.getByLabel(/Nomor HP/).fill("0812-3456-7890");
    await dialog.getByLabel("Nama lengkap").fill("Ayah Contoh");
    await dialog.getByLabel("Hubungan dengan murid").selectOption("Ayah");
    await within("Simpan").press("Enter");
    await expect(dialog.getByText(/Nomor HP ini sudah dipakai wali lain/)).toBeVisible();
    await expect(within("Simpan")).toBeDisabled();
    await dialog.getByLabel("Saya sudah memeriksa, ini orang yang berbeda").press("Space");
    await within("Simpan").press("Enter");
    await expect(row("Ayah Contoh")).toBeVisible();

    // Ending the primary link keeps it as history and leaves no primary.
    await button("Akhiri hubungan Wati Contoh").press("Enter");
    await expect(
      dialog.getByText(/Murid tidak punya wali utama sampai Anda memilih yang baru/),
    ).toBeVisible();
    await expect(within("Akhiri hubungan")).toBeDisabled();
    await dialog.getByLabel("Alasan").fill("Salah dihubungkan");
    await within("Akhiri hubungan").press("Enter");
    await expect(row("Wati Contoh")).toHaveCount(0);
    await expect(page.getByText("Wali utama", { exact: true })).toHaveCount(0);
    await page.getByLabel("Tampilkan yang sudah berakhir").press("Space");
    await expect(row("Wati Contoh")).toContainText("Berakhir");
    await expect(button("Akhiri hubungan Wati Contoh")).toHaveCount(0);
    await shoot(page, "student-" + width);

    await button("Ubah hubungan Ayah Contoh").press("Enter");
    await dialog.getByLabel("Jadikan wali utama").press("Space");
    await within("Simpan").press("Enter");
    await expect(row("Ayah Contoh")).toContainText("Wali utama");
    await fits(page, width);
  });

  test("guardian directory, contact edit and children at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/guardians?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    await page.getByLabel("Cari nama wali").fill("zz");
    await page.locator("#main-content").getByRole("button", { name: "Cari" }).press("Enter");
    await expect(page.getByText("Tidak ada wali yang cocok. Coba nama lain.")).toBeVisible();
    await button("Hapus pencarian").press("Enter");
    const open = button("Lihat Ibu Contoh");
    await open.press("Enter");
    await expect(button("Kembali")).toBeFocused();
    await expect(page.getByText("************0003")).toBeVisible();
    await expect(page.getByText("PIN belum dibuat")).toBeVisible();
    await expect(page.getByRole("listitem").filter({ hasText: "Murid Contoh" })).toContainText(
      "Ibu",
    );
    await shoot(page, "detail-" + width);
    await button("Ubah").press("Enter");
    await expect(dialog.getByRole("button", { name: "Simpan" })).toBeDisabled();
    await dialog.getByLabel(/Nomor HP/).fill("0811 1111 1111");
    await dialog.getByRole("button", { name: "Simpan" }).press("Enter");
    await expect(page.getByText("+6281111111111")).toBeVisible();
    await button("Kembali").press("Enter");
    await expect(open).toBeFocused();
    await fits(page, width);
  });
}

async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
    width,
  );
}

async function shoot(page: Page, name: string) {
  if (!process.env.GUARDIAN_SCREENSHOTS) return;
  await expect(page.locator("[data-sonner-toast]")).toHaveCount(0);
  await page.waitForTimeout(400); // the dialog has settled
  await page.screenshot({
    path: "../../../docs/specs/screenshots/0007-guardian-" + name + ".png",
    style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
  });
}
