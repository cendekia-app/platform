import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("a family goes from the counter to the student list at " + width, async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto(`/admissions/waves?unit=${unit}`);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    await expect(main.getByText("Gelombang 1")).toBeVisible();
    await shoot(page, "1-gelombang-" + width);
    await fits(page, width);

    await main.getByRole("button", { name: /Gelombang 1/ }).click();
    await expect(main.getByText("8 pendaftar siap diputuskan")).toBeVisible();
    await shoot(page, "2-isi-gelombang-" + width);
    await fits(page, width);

    // The counter: what is missing is named under its field, then the family gets its number.
    await button(page, "Daftarkan anak").click();
    await dialog.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await expect(dialog.getByText("Wajib diisi.").first()).toBeVisible();
    await shoot(page, "3-daftar-kosong-" + width);
    await fill(page, "Bintang Contoh");
    await dialog.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await expect(dialog.getByRole("alert")).toHaveText(/Minta persetujuan wali/);
    await dialog.getByRole("checkbox", { name: /Wali setuju/ }).click();
    await shoot(page, "4-daftar-isi-" + width);
    await dialog.getByRole("button", { name: "Daftarkan", exact: true }).click();
    await expect(dialog.getByText("34", { exact: true })).toBeVisible();
    await shoot(page, "5-nomor-" + width);
    await dialog.getByRole("button", { name: "Daftarkan berikutnya" }).click();
    await expect(dialog.getByRole("textbox", { name: "Nama lengkap" }).first()).toHaveValue("");
    await dialog.getByRole("button", { name: "Batal" }).click();

    // The operator proposes; the principal reads the order and approves once for everyone.
    await button(page, "Ajukan keputusan").click();
    await expect(dialog.getByText("Akan ditawari kursi")).toBeVisible();
    await shoot(page, "6-ajukan-" + width);
    await dialog.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await expect(main.getByText("Usulan penerimaan menunggu keputusan Anda")).toBeVisible();
    await button(page, "Tinjau usulan").click();
    await expect(dialog.getByText(/^Ditawari kursi \(/)).toBeVisible();
    await shoot(page, "7-keputusan-" + width);
    await dialog.getByRole("button", { name: "Kembalikan" }).click();
    await shoot(page, "8-kembalikan-" + width);
    await dialog.getByRole("button", { name: "Batal" }).click();
    await dialog.getByRole("button", { name: "Setujui" }).click();
    await expect(dialog).toHaveCount(0);

    // A family that gives up frees a seat for the reserve who waits longest.
    await main.getByRole("combobox", { name: "Status pendaftar" }).press("Enter");
    await page.getByRole("option", { name: /^Ditawari kursi/ }).press("Enter");
    await main
      .getByRole("button", { name: /Ditawari kursi/ })
      .first()
      .click();
    await expect(dialog.getByText("Batas ambil kursi")).toBeVisible();
    await shoot(page, "9-pendaftar-" + width);
    await dialog.getByRole("button", { name: "Mundur" }).click();
    await dialog.getByRole("textbox", { name: "Alasan" }).fill("Pindah kota");
    await dialog.getByRole("button", { name: "Mundur" }).click();
    await expect(dialog.getByText("Pindah kota")).toBeVisible();
    await page.keyboard.press("Escape");
    await button(page, "Tawarkan kursi").click();
    await shoot(page, "10-tawarkan-" + width);
    await dialog.getByRole("button", { name: "Tawarkan kursi" }).click();
    await expect(dialog).toHaveCount(0);

    // A child who looks like a pupil the school has waits for an answer; the others become students.
    await button(page, "Jadikan murid").click();
    await shoot(page, "11-jadikan-" + width);
    await dialog.getByRole("button", { name: "Jadikan 4 murid" }).click();
    await expect(dialog.getByRole("alert")).toHaveText(/Sudah ada murid dengan nama/);
    await shoot(page, "12-mirip-" + width);
    await dialog.getByRole("checkbox", { name: /Ini anak lain/ }).click();
    await dialog.getByRole("button", { name: "Jadikan 1 murid" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(main.getByText(/sudah mengambil kursi dan belum/)).toHaveCount(0);
    await fits(page, width);
  });

  test("a wave is prepared, opened and decided by score at " + width, async ({ page }) => {
    test.setTimeout(90_000);
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto(`/admissions/waves?unit=${unit}`);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    await button(page, "Buat gelombang").click();
    await expect(dialog.getByRole("textbox", { name: "Nama gelombang" })).toBeVisible();
    await dialog.getByRole("button", { name: "Lanjut" }).click();
    await expect(dialog.getByText("Wajib diisi.").first()).toBeVisible();
    await shoot(page, "13-buat-" + width);
    await dialog.getByRole("textbox", { name: "Nama gelombang" }).fill("Gelombang 3");
    await dialog.getByRole("combobox", { name: "Masuk ke kelas" }).click();
    await page.getByRole("option").first().click();
    await dialog.getByRole("button", { name: "Lanjut" }).click();
    await shoot(page, "13-kursi-" + width);
    // The cross asks before it throws the answers away.
    await page.keyboard.press("Escape");
    await shoot(page, "13-buang-" + width);
    await page.getByRole("button", { name: "Buang isian" }).click();
    await expect(dialog).toHaveCount(0);

    await main.getByRole("button", { name: /Gelombang 2/ }).click();
    await expect(main.getByText("Ketentuan gelombang")).toBeVisible();
    await shoot(page, "14-draf-" + width);
    await button(page, "Buka pendaftaran").click();
    const ask = page.getByRole("alertdialog");
    await shoot(page, "15-buka-" + width);
    await ask.getByRole("button", { name: "Buka pendaftaran" }).click();
    await expect(main.getByText("Segera dibuka")).toBeVisible();
    await main.getByRole("button", { name: "Kembali ke daftar gelombang" }).click();

    // Two children with the same score meet at the last seat, so the operator says who goes first and why.
    await main.getByRole("button", { name: /Pindahan kelas 4/ }).click();
    await button(page, "Ajukan keputusan").click();
    await dialog.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await expect(dialog.getByText("Urutan anak yang sama")).toBeVisible();
    await dialog
      .getByRole("button", { name: /^Turunkan/ })
      .first()
      .click();
    await dialog
      .getByRole("textbox", { name: "Alasan urutan" })
      .fill("Saudara kandung sudah di sini");
    await shoot(page, "16-seri-" + width);
    await dialog.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await button(page, "Tinjau usulan").click();
    await expect(dialog.getByText("Saudara kandung sudah di sini")).toBeVisible();
    await shoot(page, "17-nilai-" + width);
    await fits(page, width);
  });
}

async function fill(page: Page, name: string) {
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("textbox", { name: "Nama lengkap" }).first().fill(name);
  await dialog.getByRole("radio", { name: "Laki-laki" }).click();
  await dialog.getByRole("textbox", { name: "Tanggal lahir" }).pressSequentially("02042021");
  await dialog.getByRole("textbox", { name: "Nama lengkap" }).last().fill("Wali Contoh");
  await pick(dialog, "Hubungan dengan anak", "Ibu");
  await dialog.getByRole("textbox", { name: "Nomor HP" }).fill("0812 0000 1234");
  for (const paper of ["Akta kelahiran", "Kartu keluarga", "KTP wali"])
    await dialog.getByRole("checkbox", { name: paper }).click();
}

const button = (page: Page, name: string) =>
  page.getByRole("main").getByRole("button", { name }).filter({ visible: true }).first();

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/spmb-${name}.png` });
}

async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
}
