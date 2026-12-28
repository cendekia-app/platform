import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const shot = async (page: Page, width: number, name: string, fullPage = false) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-rapor-${name}.png`,
    animations: "disabled",
    fullPage,
  });
};

const journeys: { width: number; name: string; homeroom: Role; teacher: string }[] = [
  { width: 360, name: "4A", homeroom: "homeroom_teacher", teacher: "Wati Wali Kelas" },
  { width: 1280, name: "4B", homeroom: "homeroom_4b", teacher: "Yuni Wali Kelas" },
];

/** Two scores for every pupil, typed down the column; gives the number of pupils. */
async function typeScores(subject: Page, width: number) {
  let count = 0;
  for (const [n, title] of ["Tugas pecahan", "Tugas luas"].entries()) {
    if (width < 768) await choose(subject, "Penilaian", title);
    const cells = main(subject).getByRole("textbox", { name: new RegExp(`^${title}`) });
    await expect(cells.first()).toBeVisible();
    count = await cells.count();
    await cells.first().click();
    for (let i = 0; i < count; i++) {
      await subject.keyboard.type(String(i ? 80 + i * 3 + n : 60 + n * 20));
      await subject.keyboard.press("Enter");
    }
  }
  return count;
}

for (const { width, name, homeroom, teacher } of journeys) {
  test(`class ${name} gets its report cards at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const unit = school().units[0];
    const operator = await as(browser, "operator", width);
    const form = operator.getByRole("dialog");
    const words = `Karakter ${name}`;

    // The operator fills in the national list once, adds a subject reported in words, and says who teaches the class.
    await operator.goto(`/institution/subjects?unit=${unit}`);
    if (name === "4A") {
      await expect(main(operator).getByText("Belum ada mata pelajaran")).toBeVisible();
      await shot(operator, width, "01-mapel-kosong");
    }
    await button(operator, "Isi dari daftar nasional").first().click();
    await expect(main(operator).getByText("Matematika")).toBeVisible();
    await button(operator, "Tambah mapel").first().click();
    await form.getByRole("textbox", { name: "Nama mapel" }).fill(words);
    await form.getByRole("textbox", { name: "Kode" }).fill(`kar${name}`);
    await form.getByRole("combobox", { name: "Kelompok" }).press("Enter");
    await operator.getByRole("option", { name: "Muatan lokal" }).press("Enter");
    await form.getByRole("radio", { name: /Uraian/ }).click();
    await form.getByRole("button", { name: "Tambah mapel" }).click();
    await expect(main(operator).getByText(words)).toBeVisible();
    await shot(operator, width, "02-mapel");
    await operator.goto(`/institution/teaching?unit=${unit}`);
    await row(operator, name).click();
    await choose(operator, "Pengajar Matematika", "Tari Guru Mapel");
    await choose(operator, `Pengajar ${words}`, teacher);
    await shot(operator, width, "03-pengajar");
    await form.getByRole("button", { name: "Simpan" }).click();
    await expect(row(operator, name)).toContainText("2 mapel");

    // The subject teacher sees only what they teach, plans two assessments and fills them in.
    const subject = await as(browser, "teacher", width);
    const sheet = subject.getByRole("dialog");
    await subject.goto(`/assessment/report-cards?unit=${unit}`);
    await expect(row(subject, name)).toHaveCount(0);
    await subject.goto(`/assessment/gradebook?unit=${unit}`);
    await expect(main(subject).getByText(words)).toHaveCount(0);
    await row(subject, name).click();
    await button(subject, "Buat penilaian").click();
    await sheet.getByRole("textbox", { name: "Nama penilaian" }).fill("Tugas pecahan");
    await sheet.getByRole("textbox", { name: "Materi yang dinilai" }).fill("membandingkan pecahan");
    await sheet.getByRole("button", { name: "Tambah penilaian" }).click();
    await sheet.getByRole("textbox", { name: "Nama penilaian" }).nth(1).fill("Tugas luas");
    await sheet
      .getByRole("textbox", { name: "Materi yang dinilai" })
      .nth(1)
      .fill("menghitung luas segitiga");
    await shot(subject, width, "04-penilaian");
    await sheet.getByRole("button", { name: "Simpan penilaian" }).click();
    await expect(sheet).toHaveCount(0);

    const count = await typeScores(subject, width);
    await expect(main(subject).getByText(`${count * 2} perubahan belum disimpan`)).toBeVisible();
    await shot(subject, width, "05-nilai");
    await button(subject, "Simpan nilai").click();
    await expect(main(subject).getByText(/perubahan belum disimpan/)).toHaveCount(0);

    // The first pupil tried again; the higher score counts and the words follow the scores.
    if (width < 768) await choose(subject, "Penilaian", "Tugas pecahan");
    const first = main(subject)
      .getByRole("textbox", { name: /^Tugas pecahan/ })
      .first();
    const pupil = ((await first.getAttribute("aria-label")) ?? "").split(", ").at(-1) ?? "";
    await main(subject).getByRole("button", { name: pupil, exact: true }).click();
    await sheet.getByRole("textbox", { name: "Setelah remedial" }).fill("78");
    await shot(subject, width, "06-remedial");
    await sheet.getByRole("button", { name: "Simpan nilai" }).click();
    await expect(main(subject).getByText("Remedial 78")).toBeVisible();
    await button(subject, "Kirim nilai").click();
    await confirm(subject, "Kirim nilai");
    await expect(main(subject).getByText("Terkirim", { exact: true })).toBeVisible();
    await shot(subject, width, "07-terkirim");

    // The homeroom teacher writes the words, then what only they know.
    const own = await as(browser, homeroom, width);
    const entry = own.getByRole("dialog");
    await own.goto(`/assessment/gradebook?unit=${unit}`);
    await row(own, words).click();
    const texts = main(own).getByRole("textbox", { name: /^Uraian/ });
    await expect(texts).toHaveCount(count);
    for (let i = 0; i < count; i++)
      await texts.nth(i).fill("Berani bertanya dan mau membantu teman yang kesulitan.");
    await shot(own, width, "08-uraian");
    await button(own, "Simpan nilai").click();
    await expect(main(own).getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await button(own, "Kirim nilai").click();
    await confirm(own, "Kirim nilai");
    await expect(main(own).getByText("Terkirim", { exact: true })).toBeVisible();

    await own.goto(`/assessment/report-cards?unit=${unit}`);
    await expect(main(own).getByRole("heading", { name: `Rapor ${name}` })).toBeVisible();
    await button(own, "Kirim ke kepala sekolah").click();
    await expect(own.getByRole("alertdialog")).toContainText(`Ketidakhadiran ${count} murid`);
    await own.getByRole("button", { name: "Lengkapi dulu" }).click();
    await main(own)
      .getByRole("button", { name: /Belum diisi/ })
      .first()
      .click();
    for (let i = 0; i < count; i++) {
      await expect(entry.getByText(`${i + 1} dari ${count} murid`)).toBeVisible();
      await entry.getByRole("textbox", { name: "Sakit" }).fill(String(i % 3));
      await entry.getByRole("textbox", { name: "Izin" }).fill("1");
      await entry.getByRole("textbox", { name: "Tanpa keterangan" }).fill("0");
      if (i === 0) {
        await entry.getByRole("textbox", { name: /Catatan wali kelas/ }).fill("Tekun belajar.");
        await entry.getByRole("button", { name: "Tambah ekstrakurikuler" }).click();
        await entry.getByRole("textbox", { name: "Kegiatan" }).fill("Pramuka");
        await entry
          .getByRole("textbox", { name: "Keterangan", exact: true })
          .fill("Aktif berlatih.");
        await entry.getByRole("textbox", { name: /Tinggi badan/ }).fill("131,5");
        await shot(own, width, "09-lengkapi");
      }
      await entry
        .getByRole("button", { name: i === count - 1 ? "Simpan" : "Simpan dan lanjut" })
        .click();
    }
    await expect(entry).toHaveCount(0);
    await shot(own, width, "10-lengkap");
    await button(own, "Kirim ke kepala sekolah").click();
    await confirm(own, "Kirim ke kepala sekolah");
    await expect(main(own).getByText("Menunggu kepala sekolah", { exact: true })).toBeVisible();
    await expect(button(own, "Terbitkan rapor")).toHaveCount(0);

    // The principal reads the paper before publishing it.
    const principal = await as(browser, "principal", width);
    await principal.goto(`/tasks?unit=${unit}`);
    await expect(main(principal).getByText("1 kelas menunggu diterbitkan")).toBeVisible();
    await shot(principal, width, "10-tugas");
    await main(principal).getByRole("link", { name: "Buka Rapor" }).click();
    await shot(principal, width, "11-daftar");
    await row(principal, name).click();
    await button(principal, "Lihat rapor").click();
    await expect(main(principal).getByText("Laporan Hasil Belajar")).toBeVisible();
    await expect(main(principal).getByText("Draf", { exact: true })).toBeVisible();
    for (const group of ["Kelompok Umum", "Muatan Lokal"])
      await expect(principal.getByRole("rowheader", { name: group }).first()).toBeVisible();
    await shot(principal, width, "12-draf", true);
    await button(principal, `Kembali ke rapor ${name}`).click();
    await button(principal, "Terbitkan rapor").click();
    await confirm(principal, "Terbitkan rapor");
    await expect(main(principal).getByText("Terbit", { exact: true })).toBeVisible();
    await button(principal, "Lihat rapor").click();
    await expect(main(principal).getByText(/^Revisi 1, terbit/)).toBeVisible();
    await shot(principal, width, "13-terbit", true);
    await principal.evaluate(() => {
      window.print = () => undefined;
    });
    await button(principal, `Cetak semua (${count})`).click();
    await expect(principal.locator(".doc-print .doc-sheet")).toHaveCount(count);
    if (process.env.CDK_LIVE_SHOTS)
      await principal.pdf({
        path: `${process.env.CDK_LIVE_SHOTS}/rapor-${name}.pdf`,
        preferCSSPageSize: true,
      });

    // The office finds the same card again on the student's own page.
    const child = school().students[name]![0]!.name;
    await operator.goto(`/people-data/students?unit=${unit}`);
    await main(operator).getByRole("textbox").first().fill(child);
    await row(operator, child).click();
    await button(operator, "Buka rapor").click();
    await expect(form.getByRole("article")).toContainText(child);
    await expect(form.getByText(/Revisi 1, terbit/)).toBeVisible();
    await shot(operator, width, "14-halaman-murid");
    for (const page of [operator, subject, own, principal]) await page.context().close();
  });
}

async function as(browser: Browser, role: Role, width: number) {
  return asRole(browser, role, { width });
}
const main = (page: Page) => page.getByRole("main");
const button = (page: Page, name: string) =>
  main(page).getByRole("button", { name }).filter({ visible: true });
const row = (page: Page, name: string) =>
  main(page).getByRole("button", { name: new RegExp(name) });
const confirm = (page: Page, name: string) =>
  page.getByRole("alertdialog").getByRole("button", { name }).click();

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label, exact: true }).press("Enter");
  await page.getByRole("option", { name: option, exact: true }).press("Enter");
}
