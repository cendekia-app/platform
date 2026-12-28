import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-009 of spec 0066: from the agreement with a partner to the competency test. The internship lasts one day, so its
// journal, the visit and the assessment can all happen today.
const journeys = [
  { width: 360, group: "XI Otomotif", guardian: "smk_guardian", student: "smk_student" },
  {
    width: 1280,
    group: "XII Otomotif",
    guardian: "smk_second_guardian",
    student: "smk_second_student",
  },
] as const;

const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();
const todayText = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" });

/** Looks in the form only: a step of the dialog can have the name of its field. */
async function find(page: Page, field: string, name: string) {
  await dialog(page).locator("form").getByRole("button", { name: field, exact: true }).click();
  await page.getByPlaceholder("Cari").last().fill(name);
  await page.getByRole("option", { name: new RegExp(name) }).click();
}

async function choose(page: Page, field: string, option: string) {
  await dialog(page).getByRole("combobox", { name: field }).press("Enter");
  await page.getByRole("option", { name: option, exact: true }).press("Enter");
}

async function pickDay(page: Page, field: string, which: "today" | "last") {
  await dialog(page).getByRole("button", { name: field, exact: true }).click();
  await (
    which === "today"
      ? page.locator(`[data-date="${todayText.format(new Date())}"]`)
      : page.locator("[data-date]:enabled").last()
  ).click();
  await expect(page.locator("[data-date]")).toHaveCount(0); // the popover fades out before the next one opens
}

/** Ticks pupils of one class. */
async function tick(page: Page, group: string, names: readonly string[]) {
  await choose(page, "Pilih murid dari rombel", group);
  for (const name of names) await dialog(page).getByRole("checkbox", { name }).click();
  await expect(dialog(page)).toContainText(`${names.length} murid dipilih`);
}

for (const { width, group, guardian: guardianRole, student: studentRole } of journeys) {
  test(`a pupil of ${group} does an internship and a competency test at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(300_000);
    const { vocational: unit, students, guardianPin } = school();
    const [child, friend] = [students[group]![0]!, students[group]![1]!];
    const partner = `Bengkel Contoh ${width}`;
    let step = 0;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "vocational", width, `${String(++step).padStart(2, "0")}-${name}`, fullPage);
    const look = async (page: Page, name: string, fullPage = false) => {
      await shot(page, name, fullPage);
      await gallery(page, width, name, fullPage);
    };
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };

    // Opens a paper, looks at it, and keeps the pages the printer gets.
    const print = async (page: Page, name: string, file: string) => {
      await button(page, name).click();
      await expect(dialog(page).getByRole("article")).toBeVisible();
      await look(page, file);
      await page.evaluate(() => {
        window.print = () => undefined;
      });
      await send(page, "Cetak");
      await expect(page.locator(".doc-print")).toBeAttached();
      const pdf = await page.pdf({
        path: process.env.CDK_LIVE_SHOTS && `${process.env.CDK_LIVE_SHOTS}/${file}-${width}.pdf`,
        preferCSSPageSize: true,
      });
      expect(pdf.toString("latin1").match(/\/Type\s*\/Page\b/g)).toHaveLength(1);
      await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
      await send(page, "Kembali");
    };

    // The office adds a partner. Without an agreement nobody can be placed there, except at a unit of the school.
    const office = await as("smk_operator");
    await office.goto(`/vocational/partners?unit=${unit}`);
    if (width === 360) await look(office, "belum-ada-mitra");
    await button(office, "Tambah mitra").first().click();
    await dialog(office).getByLabel("Nama mitra").fill(partner);
    await choose(office, "Jenis mitra", "Usaha");
    await dialog(office).getByLabel("Alamat").fill("Jalan Contoh 12, Bandung");
    await dialog(office).getByLabel("Kontak").fill("Bu Wulan, 022 555 0100");
    await send(office, "Simpan mitra");
    const row = button(office, new RegExp(partner)).first();
    await expect(row).toContainText("Tanpa perjanjian");
    if (width === 360) {
      await office.goto(`/vocational/placements?unit=${unit}`);
      await look(office, "belum-ada-pkl");
      await button(office, "Tempatkan murid").click();
      await expect(dialog(office)).toContainText("Belum ada mitra dengan perjanjian");
      await send(office, "Batal");
      await office.goto(`/vocational/partners?unit=${unit}`);
    }
    await button(office, "Tambah mitra").first().click();
    await dialog(office).getByLabel("Nama mitra").fill(`Teaching factory ${width}`);
    await choose(office, "Jenis mitra", "Unit usaha sekolah");
    await expect(dialog(office).getByLabel("Nomor perjanjian kerja sama")).toHaveCount(0);
    await look(office, "unit-sekolah");
    await send(office, "Simpan mitra");
    await expect(button(office, new RegExp(`Teaching factory ${width}`)).first()).toContainText(
      "Milik sekolah",
    );
    await row.click();
    await dialog(office).getByLabel("Nomor perjanjian kerja sama").fill(`PKS/${width}/2026`);
    await pickDay(office, "Perjanjian sampai", "last");
    await look(office, "ubah-mitra");
    await send(office, "Simpan mitra");
    await expect(row).toContainText("Berlaku");
    await button(office, "Pasang lowongan").click();
    await find(office, "Mitra", partner);
    await dialog(office).getByLabel("Pekerjaan").fill(`Teknisi sepeda motor ${width}`);
    await dialog(office).getByLabel("Penjelasan").fill("Servis ringan dan ganti oli.");
    await dialog(office).getByLabel("Cara melamar").fill("Datang ke bengkel dengan surat lamaran.");
    await pickDay(office, "Lamaran paling lambat", "last");
    await look(office, "pasang-lowongan");
    await send(office, "Pasang lowongan");
    await expect(main(office)).toContainText(`Teknisi sepeda motor ${width}`);
    await look(office, "mitra", true);

    // Two pupils are placed together; the first cannot be placed a second time.
    await office.goto(`/vocational/placements?unit=${unit}`);
    const place = async (names: readonly string[], before?: () => Promise<void>) => {
      await button(office, "Tempatkan murid").first().click();
      await find(office, "Mitra", partner);
      await pickDay(office, "Hari pertama", "today");
      await pickDay(office, "Hari terakhir", "today");
      await send(office, "Lanjut");
      await find(office, "Guru pembimbing", "Agus");
      await dialog(office).getByLabel("Pembimbing dari mitra").fill("Joko Contoh");
      await send(office, "Lanjut");
      await tick(office, group, names);
      await before?.();
      await send(office, "Lanjut");
      for (const name of names) await expect(dialog(office)).toContainText(name);
      await send(office, "Tempatkan murid");
    };
    await place([child.name, friend.name], () => look(office, "tempatkan-murid", true));
    await expect(dialog(office)).toHaveCount(0);
    await place([child.name]);
    await expect(dialog(office).getByRole("alert")).toContainText(
      `${child.name}: Murid ini sudah punya tempat PKL`,
    );
    await shot(office, "sudah-ditempatkan");
    await dialog(office).press("Escape");
    await office.getByRole("alertdialog").getByRole("button", { name: "Buang isian" }).click();
    await look(office, "pkl", true);

    // The friend changes places: the office cancels, and the reason stays.
    await button(office, new RegExp(friend.name)).click();
    await button(office, "Batalkan PKL").click();
    await dialog(office).getByLabel("Alasan").fill("Pindah ke mitra lain");
    await shot(office, "batalkan-pkl");
    await send(office, "Batalkan PKL");
    await expect(main(office)).toContainText("Pindah ke mitra lain");
    await expect(button(office, "Ubah penempatan")).toHaveCount(0);

    // The pupil writes today's journal from their own account.
    const invited = await office.request.post("/api/v1/auth/student-invitations", {
      headers: { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() },
      data: { studentId: child.studentId, email: `${studentRole}@example.test` },
    });
    expect(invited.status(), await invited.text()).toBe(201);
    const own = await openMail(browser, studentRole, `${studentRole}@example.test`, width);
    const pupil = own.page;
    await pupil.goto(own.link);
    await pupil.getByLabel("Tanggal lahir").pressSequentially("04032009");
    await pupil.getByRole("button", { name: "Buka data saya" }).click();
    const mine = pupil.getByRole("region", { name: "PKL dan uji kompetensi" });
    await expect(mine).toContainText(partner, { timeout: 20_000 });
    const write = async (text: string) => {
      await mine.getByRole("button", { name: "Isi jurnal" }).click();
      await dialog(pupil).getByLabel("Kegiatan hari itu").fill(text);
    };
    await write("Membantu ganti oli.");
    await send(pupil, "Simpan jurnal");
    await expect(dialog(pupil)).toHaveCount(0);
    await write("Membantu ganti oli dan memeriksa rem.");
    await look(pupil, "isi-jurnal");
    await send(pupil, "Simpan jurnal");
    await expect(dialog(pupil)).toHaveCount(0);
    await mine.scrollIntoViewIfNeeded();
    await look(pupil, "siswa", true);

    // Another teacher sees nobody. The supervisor reads, visits and copies the assessment.
    const colleague = await as("smk_colleague");
    await colleague.goto(`/vocational/placements?unit=${unit}`);
    await expect(main(colleague)).toContainText("Belum ada murid PKL");
    await expect(main(colleague)).not.toContainText(child.name);
    await colleague.context().close();
    const teacher = await as("smk_teacher");
    await teacher.goto(`/vocational/placements?unit=${unit}`);
    await expect(button(teacher, "Tempatkan murid")).toHaveCount(0);
    await look(teacher, "pkl-guru");
    await button(teacher, new RegExp(child.name)).click();
    await expect(main(teacher)).toContainText("memeriksa rem");
    await expect(main(teacher).getByText("Perlu penilaian")).toBeVisible();
    await look(teacher, "penempatan", true);
    await button(teacher, "Tandai 1 jurnal sudah dibaca").click();
    await expect(button(teacher, /Tandai/)).toHaveCount(0);
    await button(teacher, "Catat pemantauan").click();
    await dialog(teacher).getByLabel("Hasil pemantauan").fill("Rajin, dan memakai alat pelindung.");
    await look(teacher, "catat-pemantauan");
    await send(teacher, "Simpan pemantauan");
    await expect(main(teacher)).toContainText("memakai alat pelindung");
    await print(teacher, "Cetak lembar kosong", "lembar-kosong");
    await print(teacher, "Cetak jurnal", "jurnal");

    // The school puts its own goal in place of the last one of the ministry, then copies the scores.
    await button(teacher, "Catat penilaian").click();
    await look(teacher, "nilai-kosong", true);
    await send(teacher, "Ubah tujuan");
    const goal = "Merawat rem dan sistem kemudi sepeda motor sesuai prosedur bengkel";
    await dialog(teacher).getByRole("textbox", { name: "Tujuan 4" }).fill(goal);
    for (const [index, score] of ["90", "82", "88", "79"].entries()) {
      await dialog(teacher).getByRole("spinbutton", { name: "Nilai" }).nth(index).fill(score);
    }
    await dialog(teacher)
      .getByRole("group", { name: goal })
      .getByLabel("Deskripsi")
      .fill("Runtut, perlu lebih teliti saat menyetel rem.");
    await look(teacher, "ubah-tujuan", true);
    await send(teacher, "Lanjut");
    await dialog(teacher).getByLabel("Hari tanpa keterangan").fill("0");
    await dialog(teacher).getByLabel("Nomor sertifikat").fill(`PKL-${width}`);
    await look(teacher, "penilai");
    await send(teacher, "Lanjut");
    await expect(dialog(teacher)).toContainText("Sakit 0, izin 0, tanpa keterangan 0");
    await look(teacher, "periksa-penilaian");
    await send(teacher, "Simpan penilaian");
    await expect(main(teacher)).toContainText(`PKL-${width}`);
    await expect(main(teacher)).toContainText("Sudah dinilai");
    await expect(main(teacher)).toContainText(goal);
    await look(teacher, "penempatan-dinilai", true);
    await print(teacher, "Cetak daftar nilai", "daftar-nilai");
    await teacher.context().close();

    // A competency test: the pupil is competent, the friend stayed away.
    await office.goto(`/vocational/tests?unit=${unit}`);
    if (width === 360) await look(office, "belum-ada-uji");
    await button(office, "Rencanakan uji").first().click();
    const scheme = `Servis ringan ${width}`;
    await dialog(office).getByLabel("Skema").fill(scheme);
    await pickDay(office, "Tanggal uji", "today");
    await dialog(office).getByLabel("Lembaga penguji").fill("LSP Contoh Otomotif");
    await dialog(office).getByLabel("Penguji", { exact: true }).fill("Dewi Contoh");
    await send(office, "Lanjut");
    await tick(office, group, [child.name, friend.name]);
    await look(office, "rencanakan-uji", true);
    await send(office, "Lanjut");
    await send(office, "Simpan rencana");
    await expect(main(office)).toContainText("Perlu hasil");
    const result = (name: string, outcome: string) =>
      main(office)
        .getByRole("group", { name })
        .getByRole("button", { name: outcome, exact: true })
        .click();
    await result(child.name, "Kompeten");
    await expect(main(office).getByRole("alert")).toContainText("Pilih hasil untuk semua peserta");
    await main(office).getByLabel(`Nilai ${child.name}`).fill("79");
    await result(friend.name, "Tidak hadir");
    await expect(button(office, "Simpan hasil")).toBeDisabled();
    await main(office).getByLabel(`Nilai ${child.name}`).fill("86");
    await main(office).getByLabel(`Nomor sertifikat ${child.name}`).fill(`LSP-${width}`);
    await look(office, "hasil-uji", true);
    await button(office, "Simpan hasil").click();
    await expect(main(office)).toContainText("Ada hasil");
    await expect(button(office, "Simpan hasil")).toHaveCount(0);
    await office.context().close();

    // The principal reads all of it and changes nothing.
    const principal = await as("smk_principal");
    await principal.goto(`/vocational/tests?unit=${unit}`);
    await expect(button(principal, new RegExp(scheme))).toContainText("Ada hasil");
    await look(principal, "uji");
    await button(principal, new RegExp(scheme)).click();
    await expect(main(principal)).toContainText("Tidak hadir");
    await expect(button(principal, "Ubah rencana")).toHaveCount(0);
    await shot(principal, "hasil-kepala", true);
    await principal.goto(`/vocational/placements?unit=${unit}`);
    await main(principal).getByRole("tab", { name: "Semua" }).click();
    await button(principal, new RegExp(child.name)).click();
    await expect(main(principal)).toContainText("memakai alat pelindung");
    await expect(button(principal, /Catat|Batalkan|Ubah/)).toHaveCount(0);
    await principal.context().close();

    // The pupil and the guardian see how it ended; the journal is closed.
    await pupil.reload();
    await expect(mine).toContainText("Kompeten", { timeout: 20_000 });
    await expect(mine.getByRole("button", { name: "Isi jurnal" })).toHaveCount(0);
    await nobodyElse(pupil, child.name);
    await pupil.context().close();
    const { page: guardian, link } = await openMail(
      browser,
      guardianRole,
      `${guardianRole}@example.test`,
      width,
    );
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "PKL dan uji kompetensi" });
    await expect(card).toContainText("Sudah dinilai", { timeout: 20_000 });
    await expect(card).toContainText(`Teknisi sepeda motor ${width}`);
    await expect(card.getByRole("button", { name: "Isi jurnal" })).toHaveCount(0);
    await card.scrollIntoViewIfNeeded();
    await look(guardian, "portal-pkl", true);
    await card
      .getByRole("button", { name: new RegExp(partner) })
      .first()
      .click();
    await expect(dialog(guardian)).toContainText("memeriksa rem");
    await expect(dialog(guardian)).toContainText("memakai alat pelindung");
    await expect(dialog(guardian)).toContainText(`PKL-${width}`);
    await expect(dialog(guardian)).toContainText("perlu lebih teliti saat menyetel rem");
    await look(guardian, "portal-pkl-rincian");
    await nobodyElse(guardian, child.name);
    await guardian.context().close();
  });
}
