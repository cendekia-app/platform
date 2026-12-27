import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("guardian matching, linking, primary and history at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/students?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const within = (name: string) => dialog.getByRole("button", { name, exact: true });
    const row = (name: string) => page.getByRole("listitem").filter({ hasText: name });
    const act = async (name: string, action: string) => {
      await button("Pilihan untuk " + name).press("Enter");
      await page.getByRole("menuitem", { name: action }).press("Enter");
    };
    await page.getByRole("button", { name: /^Murid Contoh/ }).press("Enter");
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
    await pick(dialog, "Hubungan dengan murid", "Wali");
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
    await dialog.getByRole("radio", { name: "Nomor HP" }).press("Space");
    await dialog.getByLabel("Nomor HP", { exact: true }).last().fill("0813 0000 0009");
    await within("Cari").press("Enter");
    await expect(dialog.getByText("Belum ada wali dengan nomor ini di yayasan.")).toBeVisible();
    await within("Daftarkan wali baru").press("Enter");
    await expect(dialog.getByLabel(/Nomor HP/)).toHaveValue("0813 0000 0009");
    await dialog.getByLabel(/Nomor HP/).fill("0812-3456-7890");
    await dialog.getByLabel("Nama lengkap").fill("Ayah Contoh");
    await pick(dialog, "Hubungan dengan murid", "Ayah");
    await within("Simpan").press("Enter");
    await expect(dialog.getByText(/Nomor HP ini sudah dipakai wali lain/)).toBeVisible();
    await expect(within("Simpan")).toBeDisabled();
    await dialog.getByLabel("Saya sudah memeriksa, ini orang yang berbeda").press("Space");
    await within("Simpan").press("Enter");
    await expect(row("Ayah Contoh")).toBeVisible();

    // Ending the primary link keeps it as history and leaves no primary.
    await act("Wati Contoh", "Akhiri hubungan");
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
    await expect(button("Pilihan untuk Wati Contoh")).toHaveCount(0);
    await shoot(page, "student-" + width);

    await act("Ayah Contoh", "Ubah hubungan");
    await dialog.getByLabel("Jadikan wali utama").press("Space");
    await within("Simpan").press("Enter");
    await expect(row("Ayah Contoh")).toContainText("Wali utama");
    await fits(page, width);
  });

  test("the office checks and withdraws a guardian's authority at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/students?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const within = (name: string) => dialog.getByRole("button", { name, exact: true });
    const row = (name: string) => page.getByRole("listitem").filter({ hasText: name });
    const save = within("Simpan pemeriksaan");
    await page.getByRole("button", { name: /^Murid Contoh/ }).press("Enter");
    await expect(row("Ibu Contoh")).toContainText("Kartu keluarga (KK), diperiksa 13 Juli 2026");

    // A new guardian who is no parent can only be accepted with the court's order.
    await button("Tambah wali").press("Enter");
    await dialog.getByLabel("NIK", { exact: true }).fill("3201234567890001");
    await dialog.getByLabel("NIK", { exact: true }).press("Enter");
    await pick(dialog, "Hubungan dengan murid", "Wali");
    await within("Hubungkan").press("Enter");
    await expect(row("Wati Contoh")).toContainText("Kewenangan belum diperiksa");
    await shoot(page, "authority-list-" + width);
    await button("Periksa kewenangan Wati Contoh").press("Enter");
    await expect(dialog.getByRole("radio")).toHaveCount(1);
    await expect(dialog.getByRole("radio")).toBeChecked();
    await expect(save).toBeDisabled();
    await dialog.getByRole("checkbox").press("Space");
    await shoot(page, "authority-check-" + width);
    await save.press("Enter");
    await expect(row("Wati Contoh")).toContainText("Putusan atau penetapan pengadilan, diperiksa");
    await expect(button("Periksa kewenangan Wati Contoh")).toHaveCount(0);

    // Withdrawing it puts the guardian back among those to check.
    await button("Pilihan untuk Wati Contoh").press("Enter");
    await page.getByRole("menuitem", { name: "Cabut kewenangan" }).press("Enter");
    await shoot(page, "authority-revoke-" + width);
    await within("Cabut kewenangan").press("Enter");
    await expect(row("Wati Contoh")).toContainText("Kewenangan dicabut");
    await fits(page, width);
  });

  test("guardian directory, contact edit and children at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/guardians?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    await page.getByLabel("Cari nama wali").fill("zz");
    await expect(page.getByText("Tidak ada wali yang cocok. Coba nama lain.")).toBeVisible();
    await button("Hapus pencarian").press("Enter");
    const open = page.getByRole("button", { name: /^Ibu Contoh/ });
    await page.getByRole("tab", { name: "Belum diperiksa" }).click();
    await expect(page.getByText("Semua wali sudah diperiksa")).toBeVisible();
    await shoot(page, "authority-done-" + width);
    await page.getByRole("tab", { name: "Semua" }).click();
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

  test("guardian chooses a PIN on a handed-over screen at " + width, async ({ page }) => {
    await page.clock.install();
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/guardians?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const type = (pin: string) => page.keyboard.type(pin);
    const start = button("Saya wali murid, mulai");
    await page.getByRole("button", { name: /^Ibu Contoh/ }).click();
    await button("Buat PIN").press("Enter");
    await expect(dialog.getByText("Serahkan perangkat kepada wali murid")).toBeVisible();
    await expect.poll(async () => (await dialog.boundingBox())?.width).toBe(width);
    await start.press("Enter");

    await type("123456");
    await button("Lanjut").press("Enter");
    await expect(dialog.getByText(/PIN ini mudah ditebak/)).toBeVisible();
    await button("5").click();
    await button("3").click();
    await type("021");
    await expect(button("Lanjut")).toBeDisabled();
    await button("9").click();
    await expect(dialog.getByText("6 dari 6 angka terisi")).toBeAttached();
    await expect(dialog.locator("input")).toHaveCount(0);
    await shoot(page, "pin-" + width);
    await button("Lanjut").press("Enter");
    await type("530218");
    await button("Simpan PIN").press("Enter");
    await expect(dialog.getByText("Kedua PIN tidak sama. Buat PIN dari awal.")).toBeVisible();

    // Nothing typed survives a minute without a key.
    await type("5302");
    await expect(dialog.getByText("4 dari 6 angka terisi")).toBeAttached();
    await page.clock.runFor(61_000);
    await expect(dialog.getByText(/PIN dikosongkan karena layar tidak dipakai/)).toBeVisible();
    await start.press("Enter");
    await expect(dialog.getByText("0 dari 6 angka terisi")).toBeAttached();

    await type("530219");
    await button("Lanjut").press("Enter");
    await type("530219");
    await button("Simpan PIN").press("Enter");
    await expect(dialog.getByText("Kembalikan perangkat kepada petugas.")).toBeVisible();
    await button("Tutup").press("Enter");
    await expect(page.getByText("PIN tersimpan.")).toBeVisible();
    await expect(page.getByText("PIN aktif")).toBeVisible();
    await expect(button("Buat PIN")).toHaveCount(0);
    const kept = await page.evaluate(() => JSON.stringify([localStorage, sessionStorage]));
    expect(kept + page.url()).not.toContain("5302");
    await fits(page, width);
  });

  test("a locked PIN says until when and is reset in person at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/people-data/students?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    await page.getByRole("button", { name: /^Murid Contoh/ }).click();
    await button("Tambah wali").click();
    await dialog.getByLabel("NIK", { exact: true }).fill("3201234567890001");
    await dialog.getByRole("button", { name: "Cari", exact: true }).click();
    await pick(dialog, "Hubungan dengan murid", "Ibu");
    await button("Hubungkan").click();
    await button("Lihat Wati Contoh").click();
    await expect(
      page.getByText(
        "PIN terkunci sampai 10.45 WIB. Wali murid dapat meminta reset PIN ke operator.",
      ),
    ).toBeVisible();
    await button("Reset PIN").press("Enter");
    await expect(button("Saya wali murid, mulai")).toBeDisabled();
    await pick(dialog, "Identitas diperiksa dengan", "KTP");
    await shoot(page, "reset-" + width);
    await button("Saya wali murid, mulai").press("Enter");
    await page.keyboard.type("530219");
    await button("Lanjut").press("Enter");
    await page.keyboard.type("530219");
    await button("Simpan PIN").press("Enter");
    await button("Tutup").press("Enter");
    await expect(page.getByText("PIN aktif")).toBeVisible();
    await expect(page.getByText(/PIN terkunci/)).toHaveCount(0);
    await button("Kembali").press("Enter");
    await expect(button("Lihat Wati Contoh")).toBeFocused();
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
