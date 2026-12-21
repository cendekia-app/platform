import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

test("register, change and end a staff assignment, then confirm a masked match", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: info.project.name === "mobile" ? 360 : 1280, height: 900 });
  const unit = await openSchoolHome(page);
  await page.goto("/people-data/staff?lens=kelola&unit=" + unit);
  const dialog = page.getByRole("dialog");
  const press = async (name: string) => {
    const button = page.getByRole("button", { name, exact: true }).last();
    await expect(button).toBeEnabled();
    await button.focus();
    await page.keyboard.press("Enter");
  };
  const fillAssignment = async () => {
    await dialog.locator('[name="position"]').selectOption("teacher");
    await dialog.getByLabel("Tanggal mulai").fill("2026-07-01");
  };
  await press("Tambah pegawai");
  await dialog.getByLabel("Nama lengkap").fill("Rina Susanti");
  await dialog.locator('[name="gender"]').selectOption("female");
  await fillAssignment();
  const number = dialog.getByLabel("NUPTK", { exact: true });
  await number.fill("123456789012345");
  await press("Simpan");
  await expect(number).toBeFocused();
  await number.fill("9999999999999999");
  await press("Simpan");
  await expect(dialog.getByRole("alert")).toContainText("sudah terdaftar");
  await number.fill("1234567890123456");
  await press("Simpan");
  const person = page.getByRole("listitem").filter({ hasText: "Rina Susanti" }).last();
  await expect(person).toContainText("Guru");
  await press("Tugas Rina Susanti");
  await fillAssignment();
  await press("Tambah tugas");
  await expect(dialog.getByRole("alert")).toContainText("sudah memiliki");
  await press("Ubah jabatan");
  await dialog.locator('[name="position"]').selectOption("treasurer");
  await press("Ubah jabatan");
  await expect(person).toContainText("Bendahara");
  await press("Tugas Rina Susanti");
  await press("Akhiri tugas");
  await dialog.getByLabel("Tanggal selesai").fill("2027-03-31");
  await press("Akhiri tugas");
  await expect(person).toContainText("Tidak ada tugas aktif");
  await press("Cari di yayasan");
  await dialog.locator('[name="nuptk"]').fill("9999999999999999");
  await press("Cari di yayasan");
  await expect(dialog).toContainText("S*** P****");
  await expect(dialog).not.toContainText("Sari Putri");
  await fillAssignment();
  await press("Tambah tugas");
  await expect(page.getByText("Sari Putri", { exact: true })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});
