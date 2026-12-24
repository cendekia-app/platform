import { expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

for (const { width, group, homeroom } of [
  { width: 360, group: "4A", homeroom: "homeroom_teacher" },
  { width: 1280, group: "4B", homeroom: "homeroom_4b" },
] as const) {
  const journey = `for ${group} at ${width} px`;
  const unit = () => school().units[0];
  const open = (page: Page, path: string) => page.goto(`${path}?unit=${unit()}`);
  const pupil = (index: number) => {
    const found = school().students[group]?.[index]?.name;
    if (!found) throw new Error(`The stack has pupils in ${group}`);
    return found;
  };

  /** What the journeys do on a page of one person. */
  const at = (page: Page) => {
    const main = page.getByRole("main");
    const sheet = page.getByRole("dialog").last();
    const pick = async (label: string, option: string | RegExp) => {
      await sheet.getByRole("combobox", { name: label }).press("Enter");
      await page.getByRole("option", { name: option }).first().press("Enter");
    };
    const search = async (label: string, option: string) => {
      await sheet.getByRole("button", { name: label, exact: true }).click();
      await page.getByRole("option", { name: option }).click();
    };
    return {
      page,
      main,
      sheet,
      pick,
      search,
      field: (name: string | RegExp) => sheet.getByRole("textbox", { name }),
      button: (name: string | RegExp) =>
        main.getByRole("button", { name }).filter({ visible: true }).first(),
      send: async (name: string) => {
        await sheet.getByRole("button", { name, exact: true }).click();
        await expect(page.getByRole("dialog")).toHaveCount(0);
      },
      choosePupil: async (index: number) => {
        await pick("Rombel", group);
        await search("Murid", pupil(index));
      },
      shot: async (name: string) => {
        if (process.env.CDK_LIVE_SHOTS) {
          await page.waitForTimeout(350);
          await page.screenshot({
            path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.png`,
            animations: "disabled",
          });
        }
        expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      },
    };
  };
  const as = async (browser: Parameters<typeof asRole>[0], role: Role) =>
    at(await asRole(browser, role, { width }));

  test(`a breach is reported, concluded and counted ${journey}`, async ({ browser }) => {
    test.setTimeout(150_000);
    const operator = await as(browser, "operator");
    await open(operator.page, "/student-affairs/rules");
    const edit = operator.button("Ubah tata tertib");
    await expect(edit).toBeVisible();
    if (await operator.main.getByText("Tata tertib belum diisi").isVisible()) {
      await operator.shot("01-tata-tertib-kosong");
      await operator.button("Impor").click();
      await operator.sheet
        .getByRole("textbox")
        .last()
        .fill("Aturan\tPoin\nTerlambat masuk sekolah\t5\nMerusak barang sekolah\t25");
      await expect(operator.sheet.getByText("2 aturan terbaca")).toBeVisible();
      await operator.shot("02-impor-aturan");
      await operator.sheet.getByRole("button", { name: /^Masukkan ke/ }).click();
      await operator.sheet.getByRole("button", { name: "Tambah tindak lanjut" }).click();
      await operator.field("Tindak lanjut 1").fill("Memanggil orang tua atau wali");
      await operator.field("Mulai poin 1").fill("25");
      await operator.shot("03-ubah-aturan");
      await operator.send("Simpan tata tertib");
    }
    await expect(operator.main.getByText("Merusak barang sekolah")).toBeVisible();
    await expect(operator.main.getByText("Memanggil orang tua atau wali")).toBeVisible();
    await operator.shot("04-tata-tertib");

    // A subject teacher reports a pupil and corrects the report.
    const teacher = await as(browser, "teacher");
    await open(teacher.page, "/student-affairs/rules");
    await expect(teacher.main.getByText("Merusak barang sekolah")).toBeVisible();
    await expect(teacher.main.getByRole("button", { name: "Ubah tata tertib" })).toHaveCount(0);
    await open(teacher.page, "/student-affairs/conduct");
    for (const [index, rule] of [
      [0, "Merusak barang sekolah"],
      [1, "Terlambat masuk sekolah"],
    ] as const) {
      await teacher.button("Catat pelanggaran").click();
      await teacher.choosePupil(index);
      await teacher.search("Aturan", rule);
      await teacher.field("Yang terjadi").fill("Terlihat saat istirahat pertama.");
      if (!index) await teacher.shot("05-catat");
      await teacher.send("Simpan catatan");
    }
    await teacher.button(new RegExp(pupil(0))).click();
    await expect(teacher.sheet.getByRole("button", { name: "Tindak lanjuti" })).toHaveCount(0);
    await teacher.sheet.getByRole("button", { name: "Ubah" }).click();
    await teacher.field("Yang terjadi").fill("Mematahkan penggaris kelas saat istirahat.");
    await teacher.send("Simpan catatan");
    await teacher.shot("06-catatan-guru");

    // The homeroom teacher concludes one with guidance and finds the other unfounded.
    const own = await as(browser, homeroom);
    await open(own.page, "/student-affairs/conduct");
    await own.button(new RegExp(pupil(0))).click();
    await expect(own.sheet.getByText("Mematahkan penggaris kelas")).toBeVisible();
    await own.shot("07-rincian");
    await own.sheet.getByRole("button", { name: "Tindak lanjuti" }).click();
    await expect(own.sheet.getByRole("radio", { name: /Dirujuk/ })).toHaveCount(0);
    await own.sheet.getByRole("radio", { name: /^Terbukti/ }).click();
    await own.sheet.getByRole("button", { name: "Simpan hasil" }).click();
    await expect(own.sheet.getByText("Isi pembinaan yang disepakati")).toBeVisible();
    await own.field("Pembinaan").fill("Mengganti penggaris dan meminta maaf.");
    await own.shot("08-tindak-lanjut");
    await own.send("Simpan hasil");
    await own.button(new RegExp(pupil(1))).click();
    await own.sheet.getByRole("button", { name: "Tindak lanjuti" }).click();
    await own.sheet.getByRole("radio", { name: /^Tidak terbukti/ }).click();
    await own.send("Simpan hasil");
    await own.main.getByRole("tab", { name: "Selesai" }).click();
    await own.shot("09-selesai");

    // Only the confirmed one counts in the record; nobody else's class can be opened.
    await own.button("Catatan murid").click();
    await own.choosePupil(0);
    await own.sheet.getByRole("button", { name: "Buka catatan murid" }).click();
    await expect(own.main.getByRole("heading", { name: pupil(0) })).toBeVisible();
    await expect(own.main.getByText("Memanggil orang tua atau wali")).toBeVisible();
    await own.shot("10-catatan-murid");
    await own.button("Kembali ke perilaku").click();

    // The principal refers a breach of the law; the teacher no longer changes it.
    const principal = await as(browser, "principal");
    await open(principal.page, "/student-affairs/conduct");
    await principal.main.getByRole("tab", { name: "Selesai" }).click();
    await principal.button(new RegExp(pupil(0))).click();
    await principal.sheet.getByRole("button", { name: "Ubah hasil" }).click();
    await principal.sheet.getByRole("radio", { name: /Dirujuk/ }).click();
    await principal.shot("11-rujuk");
    await principal.send("Simpan hasil");
    await teacher.page.reload();
    await teacher.main.getByRole("tab", { name: "Selesai" }).click();
    await teacher.button(new RegExp(pupil(0))).click();
    await expect(teacher.sheet.getByText("Dirujuk")).toBeVisible();
    await expect(teacher.sheet.getByRole("button", { name: "Ubah" })).toHaveCount(0);
    for (const { page } of [operator, teacher, own, principal]) await page.context().close();
  });

  test(`a team achievement and a club are kept ${journey}`, async ({ browser }) => {
    test.setTimeout(150_000);
    const title = `Juara 2 futsal ${group}`;
    const teacher = await as(browser, "teacher");
    await open(teacher.page, "/student-affairs/achievements");
    await teacher.button("Catat prestasi").click();
    await teacher.field("Nama prestasi").fill(title);
    await teacher.field("Penyelenggara").fill("Dinas Pendidikan");
    await teacher.pick("Tingkat", "Kabupaten atau kota");
    await teacher.pick("Bidang", "Olahraga");
    await teacher.pick("Rombel", group);
    await teacher.sheet.getByRole("checkbox", { name: pupil(0) }).click();
    await teacher.sheet.getByRole("checkbox", { name: pupil(1) }).click();
    await expect(teacher.sheet.getByText("2 murid dipilih")).toBeVisible();
    await teacher.shot("20-catat-prestasi");
    await teacher.send("Simpan prestasi");
    await teacher.shot("21-prestasi");
    await teacher.button(new RegExp(title)).click();
    await expect(teacher.sheet.getByText(pupil(1))).toBeVisible();
    await teacher.shot("22-rincian-prestasi");

    // A colleague reads it and cannot change it.
    const own = await as(browser, homeroom);
    await open(own.page, "/student-affairs/achievements");
    await own.button(new RegExp(title)).click();
    await expect(own.sheet.getByText(pupil(1))).toBeVisible();
    await expect(own.sheet.getByRole("button", { name: "Ubah" })).toHaveCount(0);

    const club = `Pramuka ${group}`;
    const operator = await as(browser, "operator");
    await open(operator.page, "/student-affairs/extracurricular");
    await operator.button("Tambah ekstrakurikuler").click();
    await operator.field("Nama kegiatan").fill(club);
    await operator.search("Pembina", "Tari Guru Mapel");
    await operator.pick("Hari", "Jumat");
    await operator.sheet.getByLabel("Mulai", { exact: true }).fill("14:00");
    await operator.sheet.getByLabel("Selesai", { exact: true }).fill("13:00");
    await operator.field("Tempat").fill("Lapangan");
    await operator.sheet.getByRole("button", { name: "Simpan ekstrakurikuler" }).click();
    await expect(operator.sheet.getByText("Jam selesai harus setelah")).toBeVisible();
    await operator.sheet.getByLabel("Selesai", { exact: true }).fill("15:30");
    await operator.shot("23-tambah-ekskul");
    await operator.send("Simpan ekstrakurikuler");
    await expect(operator.main.getByText("Belum ada anggota")).toBeVisible();
    await operator.shot("24-ekskul-baru");

    // The coach chooses the members and records who came.
    await open(teacher.page, "/student-affairs/extracurricular");
    await expect(teacher.main.getByText("Tambah ekstrakurikuler")).toHaveCount(0);
    await teacher.button(new RegExp(club)).click();
    await teacher.button("Atur anggota").click();
    await teacher.pick("Rombel", group);
    await teacher.sheet.getByRole("button", { name: `Pilih semua murid ${group}` }).click();
    await teacher.shot("25-anggota");
    await teacher.send("Simpan anggota");
    await teacher.button("Catat pertemuan").click();
    await teacher.field("Kegiatan").fill("Latihan baris-berbaris");
    await teacher.sheet
      .getByRole("tablist", { name: `Kehadiran ${pupil(1)}` })
      .getByRole("tab", { name: "Alpa" })
      .click();
    await teacher.shot("26-pertemuan");
    await teacher.send("Simpan kehadiran");
    await expect(teacher.main.getByText("4 dari 5 hadir")).toBeVisible();
    await teacher.shot("27-ekskul");
    await teacher.button("Catat pertemuan").click();
    await teacher.sheet.getByRole("button", { name: "Simpan kehadiran" }).click();
    await expect(teacher.sheet.getByText("sudah dicatat")).toBeVisible();
    await teacher.sheet.getByRole("button", { name: "Batal" }).click();
    await teacher.button(/baris-berbaris/).click();
    await expect(teacher.sheet.getByText("Alpa")).toBeVisible();
    await teacher.shot("28-rincian-pertemuan");
    await teacher.sheet.getByRole("button", { name: "Ubah" }).click();
    await teacher.sheet
      .getByRole("tablist", { name: `Kehadiran ${pupil(1)}` })
      .getByRole("tab", { name: "Izin" })
      .click();
    await teacher.send("Simpan kehadiran");
    await teacher.button("Kembali ke daftar ekstrakurikuler").click();
    await expect(teacher.button(new RegExp(club))).toBeVisible();
    await teacher.shot("29-daftar-ekskul");
    for (const { page } of [operator, teacher, own]) await page.context().close();
  });

  test(`only the counsellor opens counselling notes ${journey}`, async ({ browser }) => {
    test.setTimeout(120_000);
    const text = `Sulit memulai tugas di rumah ${group}`;
    const counsellor = await as(browser, "counselor");
    await open(counsellor.page, "/counseling/cases");
    await counsellor.button("Tulis catatan").click();
    await counsellor.choosePupil(2);
    await counsellor.sheet.getByRole("tab", { name: "Belajar" }).click();
    await counsellor.field("Catatan pertemuan").fill(text);
    await counsellor.field("Rencana tindak lanjut").fill("Menyusun jadwal belajar bersama.");
    await counsellor.shot("40-tulis");
    await counsellor.send("Simpan catatan");
    await expect(counsellor.main.getByText(text)).toBeVisible();
    // The address names the note, never the pupil.
    const { studentId } = school().students[group]?.[2] ?? {};
    expect(studentId).toBeTruthy();
    expect(counsellor.page.url()).not.toContain(studentId);
    await counsellor.shot("41-berkas");
    await counsellor.button(/^Ubah catatan/).click();
    await counsellor.field("Catatan pertemuan").fill(`${text}, sudah membaik`);
    await counsellor.send("Simpan catatan");
    await expect(counsellor.main.getByText("sudah membaik")).toBeVisible();
    await counsellor.button("Kembali ke daftar konseling").click();
    await expect(counsellor.button(new RegExp(pupil(2)))).toBeVisible();
    await counsellor.shot("42-konseling");

    const teacher = await as(browser, "teacher");
    await open(teacher.page, "/counseling/cases");
    await expect(teacher.main.getByText("Hanya guru BK yang bisa membuka")).toBeVisible();
    await teacher.shot("43-tertutup");
    for (const role of ["operator", "principal"] as const) {
      const { page, main } = await as(browser, role);
      await open(page, "/counseling/cases");
      await expect(main).toBeVisible();
      await expect(page.getByText(pupil(2))).toHaveCount(0);
      await page.context().close();
    }
    for (const { page } of [counsellor, teacher]) await page.context().close();
  });
}
