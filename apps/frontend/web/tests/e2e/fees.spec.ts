import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(
    "the treasurer bills a month and takes a family's money to the bank at " + width,
    async ({ page }) => {
      test.setTimeout(90_000);
      // The demo counts days late from today.
      await page.clock.setFixedTime(new Date("2026-12-24T09:00:00+07:00"));
      const unit = await open(page, width, "invoices");
      const main = page.getByRole("main");
      const sheet = page.getByRole("dialog");
      await expect(main.getByText("Lewat 105 hari").filter({ visible: true })).toBeVisible();
      await shoot(page, "penagihan-" + width);
      await fits(page, width);

      // Nothing is issued before the treasurer sees who is billed and who is not.
      await main.getByRole("button", { name: "Terbitkan tagihan" }).click();
      await choose(page, "Periode", "Januari 2027");
      await shoot(page, "terbitkan-" + width);
      await sheet.getByRole("button", { name: "Periksa tagihan" }).click();
      await expect(sheet.getByText("5 murid akan ditagih")).toBeVisible();
      await expect(sheet.getByText("Persetujuan wali belum tercatat")).toBeVisible();
      await shoot(page, "periksa-" + width);
      await sheet.getByRole("button", { name: "Terbitkan 5 tagihan" }).click();
      await expect(sheet.getByText("Memproses 3 dari 5 murid")).toBeVisible();
      await shoot(page, "menerbitkan-" + width);
      await expect(sheet).toHaveCount(0);
      await expect(main.getByText("SPP Januari 2027")).toHaveCount(5);

      // One family, two children, one payment and a receipt each.
      await go(page, "payments", unit);
      await pick(page, "Alya", "Alya Ramadhan");
      await main.getByRole("button", { name: "Tambah anak lain" }).click();
      await pick(page, "Farhan", "Farhan Ramadhan");
      await expect(main.getByRole("status").getByText("Rp 525.000")).toBeVisible();
      await main.getByRole("textbox", { name: "Uang diterima" }).fill("600000");
      await expect(main.getByText("Rp 75.000")).toBeVisible();
      await shoot(page, "loket-" + width);
      await fits(page, width);
      await main.getByRole("button", { name: "Simpan pembayaran" }).click();
      await expect(main.getByRole("heading", { name: "Pembayaran tersimpan" })).toBeVisible();
      await expect(main.getByRole("button", { name: /Unduh kuitansi/ })).toHaveCount(2);
      await shoot(page, "tersimpan-" + width);

      // The cash leaves the desk; the one who holds it cannot count it.
      await go(page, "cash", unit);
      await main.getByRole("button", { name: "Setor ke brankas" }).click();
      await shoot(page, "setor-" + width);
      await page.getByRole("alertdialog").getByRole("button", { name: "Setor ke brankas" }).click();
      await expect(main.getByText("Sedang dihitung")).toBeVisible();
      await main.getByRole("button", { name: /^Anda/ }).click();
      await expect(sheet.getByText("Setoran Anda dihitung oleh petugas lain.")).toBeVisible();
      await expect(sheet.getByRole("textbox")).toHaveCount(0);
      await page.keyboard.press("Escape");
      await fits(page, width);

      await page.getByRole("tab", { name: "Setoran ke bank" }).click();
      await main.getByRole("button", { name: "Setor ke bank" }).click();
      await sheet.getByRole("textbox", { name: "Jumlah disetor" }).fill("9000000");
      await expect(sheet.getByText("Melebihi isi brankas.")).toBeVisible();
      await sheet.getByRole("textbox", { name: "Jumlah disetor" }).fill("2000000");
      await sheet.getByRole("textbox", { name: "Nomor slip setoran" }).fill("SLIP-20261224-01");
      await shoot(page, "bank-" + width);
      await sheet.getByRole("button", { name: "Simpan setoran" }).click();
      await expect(sheet).toHaveCount(0);
      await expect(main.getByText("Rp 2.000.000")).toBeVisible();
    },
  );

  test("another officer counts blind and the principal decides at " + width, async ({ page }) => {
    test.setTimeout(90_000);
    const unit = await open(page, width, "cash");
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog");
    await main.getByRole("button", { name: /Dewi Lestari/ }).click();
    await expect(sheet.getByText("Jumlah tercatat")).toHaveCount(0);
    await sheet.getByRole("textbox", { name: "Uang yang dihitung" }).fill("650000");
    await shoot(page, "hitung-" + width);
    await sheet.getByRole("button", { name: "Simpan hitungan" }).click();
    await expect(sheet.getByText("Kurang Rp 50.000")).toBeVisible();
    await shoot(page, "selisih-" + width);
    await sheet.getByRole("button", { name: "Putuskan selisih" }).click();
    await sheet.getByRole("button", { name: "Putuskan selisih" }).click();
    await expect(sheet.getByRole("textbox", { name: "Catatan" })).toBeFocused();
    await sheet.getByRole("textbox", { name: "Catatan" }).fill("Kekurangan diganti besok pagi.");
    await shoot(page, "putuskan-" + width);
    await sheet.getByRole("button", { name: "Putuskan selisih" }).click();
    await expect(sheet).toHaveCount(0);

    await go(page, "fees", unit);
    await main.getByRole("button", { name: /Studi wisata kelas 5/ }).click();
    await shoot(page, "biaya-" + width);
    await sheet.getByRole("button", { name: "Setujui" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByText("Studi wisata kelas 5")).toBeVisible();
    await fits(page, width);

    await go(page, "relief", unit);
    await main.getByRole("button", { name: /Bagas Hidayat/ }).click();
    await shoot(page, "keringanan-" + width);
    await sheet.getByRole("button", { name: "Setujui" }).click();
    await expect(sheet).toHaveCount(0);

    await go(page, "payments", unit);
    await page.getByRole("tab", { name: "Koreksi" }).click();
    await main.getByRole("button", { name: /Bagas Hidayat/ }).click();
    await expect(
      sheet.getByText("Sisa tagihan berkurang Rp 350.000 setelah disetujui."),
    ).toBeVisible();
    await shoot(page, "koreksi-" + width);
    await sheet.getByRole("button", { name: "Setujui" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByText("Tidak ada koreksi yang menunggu keputusan")).toBeVisible();
  });

  test(
    "money on the wrong bill is recorded again on the right one at " + width,
    async ({ page }) => {
      test.setTimeout(90_000);
      await open(page, width, "payments");
      const main = page.getByRole("main");
      const sheet = page.getByRole("dialog");
      await page.getByRole("tab", { name: "Kuitansi" }).click();
      await main.getByRole("button", { name: /Nadia/ }).click();
      await sheet.getByRole("button", { name: "Ajukan pembatalan" }).click();
      await choose(page, "Alasan", "Salah memilih tagihan");
      await sheet.getByRole("textbox", { name: "Nomor berkas bukti" }).fill("021/KOR/2026");
      await expect(sheet.getByText(/uangnya tetap di sekolah/)).toBeVisible();
      await shoot(page, "ajukan-pindah-" + width);
      await sheet.getByRole("button", { name: "Ajukan", exact: true }).click();
      await expect(sheet).toHaveCount(0);

      await page.getByRole("tab", { name: "Koreksi" }).click();
      await main.getByRole("button", { name: /Nadia/ }).click();
      await sheet.getByRole("button", { name: "Setujui" }).click();
      await expect(sheet).toHaveCount(0);

      // The money is still at school; only the bill it belongs to is missing.
      await main.getByRole("tab", { name: "Perlu dicatat ulang" }).click();
      await main.getByRole("button", { name: /Nadia/ }).click();
      await shoot(page, "perlu-catat-ulang-" + width);
      await sheet.getByRole("button", { name: "Catat ulang" }).click();
      await expect(main.getByText("Masih Rp 350.000 belum masuk tagihan.")).toBeVisible();
      await expect(main.getByRole("button", { name: "Catat ulang" })).toBeDisabled();
      await main.getByRole("checkbox", { name: /Uang pangkal, cicilan 3/ }).click();
      await expect(main.getByText("Jumlahnya sudah pas.")).toBeVisible();
      await shoot(page, "catat-ulang-" + width);
      await fits(page, width);
      await main.getByRole("button", { name: "Catat ulang" }).click();
      await expect(main.getByRole("heading", { name: "Pembayaran tersimpan" })).toBeVisible();
      await shoot(page, "tercatat-ulang-" + width);
      await main.getByRole("button", { name: "Pembayaran baru" }).click();
      await page.getByRole("tab", { name: "Koreksi" }).click();
      await main.getByRole("tab", { name: "Perlu dicatat ulang" }).click();
      await expect(main.getByText("Tidak ada pembayaran yang perlu dicatat ulang")).toBeVisible();
    },
  );

  test("proposals start from the record they change at " + width, async ({ page }) => {
    test.setTimeout(90_000);
    const unit = await open(page, width, "fees");
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog");
    await main.getByRole("button", { name: "Tambah biaya" }).click();
    await shoot(page, "tambah-biaya-1-" + width);
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    await expect(sheet.getByText("Wajib diisi.").first()).toBeVisible();
    await sheet.getByRole("textbox", { name: "Jumlah per bulan" }).fill("350000");
    await shoot(page, "tambah-biaya-2-" + width);
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    await shoot(page, "tambah-biaya-3-" + width);
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    await shoot(page, "tambah-biaya-4-" + width);
    await sheet.getByRole("button", { name: "Kembali" }).click();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Buang isian" }).click();
    await expect(sheet).toHaveCount(0);

    await go(page, "invoices", unit);
    await main.getByRole("button", { name: /Citra Wijaya.*November/ }).click();
    await shoot(page, "rincian-" + width);
    await sheet.getByRole("button", { name: "Ajukan pengurangan" }).click();
    await shoot(page, "pengurangan-" + width);
    // Leaving the proposal goes back to the bill it is about.
    await page.keyboard.press("Escape");
    await expect(sheet.getByRole("heading", { name: "Citra Wijaya" })).toBeVisible();
    await page.keyboard.press("Escape");

    await go(page, "relief", unit);
    await main.getByRole("button", { name: "Ajukan keringanan" }).click();
    await pick(page, "Citra", "Citra Wijaya");
    await shoot(page, "ajukan-keringanan-" + width);
    await sheet.getByRole("button", { name: "Batal" }).click();

    await go(page, "contributions", unit);
    await main.getByRole("button", { name: "Catat sumbangan" }).click();
    await sheet.getByRole("textbox", { name: "Jumlah sumbangan" }).fill("250000");
    await shoot(page, "sumbangan-" + width);
    await sheet.getByRole("button", { name: "Simpan sumbangan" }).click();
    await expect(sheet.getByRole("button", { name: "Unduh kuitansi" })).toBeVisible();
    await shoot(page, "kuitansi-" + width);
    await page.keyboard.press("Escape");

    await go(page, "receivables", unit);
    await expect(main.getByText("Rp 4.775.000").first()).toBeVisible();
    await shoot(page, "piutang-" + width);
    await fits(page, width);
    await page.getByRole("tab", { name: "Ringkasan bulanan" }).click();
    await expect(main.getByText("Perubahan piutang")).toBeVisible();
    await shoot(page, "ringkasan-" + width);
    await fits(page, width);
  });
}

async function open(page: Page, width: number, route: string) {
  await page.setViewportSize({ width, height: 900 });
  await page.clock.install({ time: new Date("2026-12-24T09:00:00+07:00") }); // the bills are overdue by this day
  const unit = await openSchoolHome(page);
  await page.goto(`/billing/${route}?unit=${unit}`);
  return unit;
}
/** Moves inside the app: a reload would start the demo's records again. */
async function go(page: Page, route: string, unit: string) {
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.evaluate((to) => history.pushState({}, "", to), `/billing/${route}?unit=${unit}`);
}
async function pick(page: Page, term: string, name: string) {
  await page.getByRole("searchbox", { name: "Murid" }).fill(term);
  await page.getByRole("button", { name }).click();
}
async function choose(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label, exact: true }).click();
  await page.getByRole("option", { name: option, exact: true }).click();
}
async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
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
