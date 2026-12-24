import { expect, type Locator, type Page, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { asRole, school } from "./stack";

const press = (scope: Page | Locator, name: string | RegExp) =>
  scope
    .getByRole("button", { name, exact: typeof name === "string" })
    .filter({ visible: true })
    .first()
    .click();

async function pick(page: Page, scope: Page | Locator, label: string, option: string | RegExp) {
  await scope.getByRole("combobox", { name: label, exact: true }).click();
  await page.getByRole("option", { name: option }).first().click();
}

for (const [width, group, name, teacher, nik] of [
  [360, "4D", "Rani Prameswari", "Bayu Setiawan", "3201010101019001"],
  [1280, "4E", "Tegar Wicaksono", "Dewi Anggraini", "3201010101019002"],
] as const) {
  test(`the office registers staff, a class, a student and a guardian at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(180_000);
    const unit = school().units[0];
    const page = await asRole(browser, "operator", { width });
    page.setDefaultTimeout(15_000);
    const dialog = page.getByRole("dialog");
    const open = (path: string) => page.goto(`${path}?unit=${unit}`);
    let step = 0;
    const shot = async (label: string) => {
      step += 1;
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      await page.screenshot({
        path: `${dir}/${width}-induk-${String(step).padStart(2, "0")}-${label}.png`,
        animations: "disabled",
      });
    };

    await open("/institution/profile");
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await expect(page.getByText("NPSN")).toBeVisible();
    await shot("profil");
    await open("/institution/periods");
    await expect(page.getByRole("button", { name: /^Ubah \d{4}/ }).first()).toBeVisible();
    await shot("tahun-ajaran");

    // A new teacher.
    await open("/people-data/staff");
    await expect(page.getByRole("button", { name: /Jabatan:/ }).first()).toBeVisible();
    await shot("pegawai");
    await press(page, "Tambah pegawai");
    await dialog.getByLabel("Nama lengkap").fill(teacher);
    await dialog.getByRole("radio", { name: "Laki-laki" }).click();
    await shot("tambah-pegawai");
    await press(dialog, "Simpan");
    await expect(dialog.getByRole("combobox", { name: "Jabatan" })).toBeFocused();
    await expect(dialog.getByText("Wajib diisi.")).toHaveCount(2);
    await shot("tambah-pegawai-kurang");
    await pick(page, dialog, "Jabatan", "Guru");
    await pickDate(dialog, "Tanggal mulai", "2026-07-01");
    await press(dialog, "Simpan");
    await expect(page.getByRole("button", { name: new RegExp(`^${teacher}.*Guru`) })).toBeVisible();

    // Their class.
    await open("/institution/structure");
    await expect(page.getByRole("button", { name: /^4A/ })).toBeVisible();
    await shot("rombel");
    await press(page, "Tambah rombel");
    await dialog.getByLabel("Nama rombel").fill(group);
    await pick(page, dialog, "Tingkat", /./);
    await pick(page, dialog, "Wali kelas", teacher);
    await shot("tambah-rombel");
    await press(dialog, "Simpan");
    await press(page, new RegExp(`^${group}`));
    await expect(dialog.getByRole("list").getByText(teacher)).toBeVisible();
    await shot("riwayat-wali-kelas");
    await page.keyboard.press("Escape");

    // A student, with the form saying what is missing first.
    await open("/people-data/students");
    await expect(page.getByRole("button", { name: /NIS:/ }).first()).toBeVisible();
    await shot("murid");
    await press(page, "Tambah murid");
    await press(dialog, "Simpan");
    await expect(dialog.getByLabel("Nama lengkap")).toBeFocused();
    await shot("tambah-murid-kurang");
    await dialog.getByLabel("Nama lengkap").fill(name);
    await dialog.getByRole("radio", { name: "Perempuan" }).click();
    await dialog.getByLabel("Tanggal lahir").pressSequentially("04052016");
    await dialog.getByLabel(/^NIS\b/).fill(`N-${width}`);
    await dialog.getByLabel(/^NIK/).fill(nik);
    await shot("tambah-murid");
    await press(dialog, "Simpan");
    await expect(page.getByText("Data murid tersimpan.")).toBeVisible();
    await page.getByRole("textbox", { name: "Nama, NIS, atau NISN" }).fill(name.slice(0, 5));
    await expect(page.getByRole("button", { name: /NIS:/ })).toHaveCount(1);
    expect(page.url()).not.toContain(name.slice(0, 5));
    await press(page, new RegExp(`^${name}`));

    // The student's guardian.
    await press(page, "Tambah wali");
    await press(dialog, "Daftarkan tanpa NIK atau nomor HP");
    await dialog.getByLabel("Nama lengkap").fill(`Wali ${name}`);
    await pick(page, dialog, "Hubungan dengan murid", "Ibu");
    await shot("daftar-wali");
    await press(dialog, "Simpan");
    await expect(page.getByRole("button", { name: `Lihat Wali ${name}` })).toBeVisible();
    await shot("rincian-murid");
    await press(page, `Lihat Wali ${name}`);
    await expect(page.getByText("PIN belum dibuat")).toBeVisible();
    await shot("rincian-wali");

    // The office sees the family card, so the mother may decide for her child.
    await expect(page.getByText("Kewenangan belum diperiksa")).toBeVisible();
    await press(page, `Periksa kewenangan ${name}`);
    await dialog.getByRole("radio", { name: "Kartu keluarga (KK)" }).click();
    await dialog.getByRole("checkbox").click();
    await shot("periksa-kewenangan");
    await press(dialog, "Simpan pemeriksaan");
    await expect(page.getByText("Kewenangan sudah diperiksa")).toBeVisible();
    await expect(page.getByText(/Kartu keluarga \(KK\), diperiksa/)).toBeVisible();
    await shot("kewenangan-diperiksa");

    // Into the class, then to another one.
    await open("/people-data/enrolments");
    await expect(page.getByRole("button", { name: /Rombel:/ }).first()).toBeVisible();
    await shot("daftar-kelas");
    await press(page, "Tambahkan murid");
    await pick(page, dialog, "Rombel", group);
    await dialog.getByRole("searchbox").fill(name);
    await dialog.getByRole("radio", { name: new RegExp(name) }).click();
    await shot("masuk-kelas");
    await press(dialog, "Simpan");
    await expect(page.getByText("Murid sudah masuk daftar kelas.")).toBeVisible();
    await pick(page, page, "Rombel", group);
    await expect(page.getByRole("button", { name: /Rombel:/ })).toHaveCount(1);
    await press(page, new RegExp(`^${name}`));
    await expect(dialog.getByRole("heading", { name })).toBeVisible();
    await shot("pindah-kelas");
    await page.keyboard.press("Escape");

    await open("/people-data/guardians");
    await expect(page.getByRole("button", { name: /PIN:/ }).first()).toBeVisible();
    await shot("wali");
    await page.getByRole("tab", { name: "Belum diperiksa" }).click();
    await expect(page.getByText("Semua wali sudah diperiksa")).toBeVisible();
    await page.getByRole("tab", { name: "Semua" }).click();
    await expect(page.getByRole("button", { name: /PIN:/ }).first()).toBeVisible();
    await open("/data-quality/transfers");
    await expect(page.getByText("Tidak ada mutasi dengan status ini.")).toBeVisible();
    await shot("mutasi");
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
    await page.context().close();
  });
}
