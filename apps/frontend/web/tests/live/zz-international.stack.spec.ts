import { type Browser, expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-008 of spec 0067: from the scale of a subject to the printed card in two languages and the portal in English.
const journeys = [
  {
    width: 360,
    group: "Year 8 Maple",
    guardian: "spk_guardian",
    subject: { name: "Fisika", english: "Physics", code: "PHY", scale: "Cambridge IGCSE A*–G" },
    // The first pupil scores 86, the second 41.
    grades: ["A", "E"],
  },
  {
    width: 1280,
    group: "Year 9 Cedar",
    guardian: "spk_second_guardian",
    subject: { name: "Kimia", english: "Chemistry", code: "CHE", scale: "IB Middle Years" },
    grades: ["6", "3"],
  },
] as const;
const teacherName = "Arif Guru Fisika";

for (const { width, group, guardian: role, subject, grades } of journeys) {
  test(`class ${group} gets a report card in two languages at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { international: unit, students, guardianPin } = school();
    const pupils = students[group]!;
    const child = pupils[0]!.name;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "international", width, name, fullPage);

    // The office adds a subject with its scale. Limits that do not fall are refused.
    const office = await as(browser, "spk_operator", width);
    await office.goto(`/institution/subjects?unit=${unit}`);
    await button(office, "Tambah mapel").first().click();
    const form = dialog(office);
    await form.getByRole("textbox", { name: "Nama mapel" }).fill(subject.name);
    await form.getByRole("textbox", { name: "Nama dalam bahasa Inggris" }).fill(subject.english);
    await form.getByRole("textbox", { name: "Kode" }).fill(subject.code);
    await expect(form.getByText("Nilai paling rendah untuk setiap predikat")).toHaveCount(0);
    await choose(office, "Skala nilai kurikulum asing", subject.scale);
    const second = form.getByRole("textbox", { name: width === 360 ? "A" : "6", exact: true });
    const usual = await second.inputValue();
    await second.fill("95");
    await form.getByRole("button", { name: "Tambah mapel" }).click();
    await expect(form.getByRole("alert")).toContainText("Batas harus turun");
    await shot(office, "01-batas-salah");
    await second.fill(usual);
    await gallery(office, width, "mapel-skala");
    await form.getByRole("button", { name: "Tambah mapel" }).click();
    await expect(form).toHaveCount(0);
    await office.goto(`/institution/teaching?unit=${unit}`);
    await row(office, group).click();
    await choose(office, `Pengajar ${subject.name}`, teacherName);
    await dialog(office).getByRole("button", { name: "Simpan" }).click();
    await expect(row(office, group)).toContainText("1 mapel");
    await office.context().close();

    // The teacher types scores and reads the grade beside each final score.
    const teacher = await as(browser, "spk_teacher", width);
    await teacher.goto(`/assessment/gradebook?unit=${unit}`);
    await row(teacher, `${subject.name}.*${group}`).click();
    await button(teacher, "Buat penilaian").click();
    const sheet = dialog(teacher);
    await sheet.getByRole("textbox", { name: "Nama penilaian" }).fill("Unit test");
    await sheet.getByRole("textbox", { name: "Materi yang dinilai" }).fill("forces and motion");
    await sheet.getByRole("button", { name: "Simpan penilaian" }).click();
    await expect(sheet).toHaveCount(0);
    const cells = main(teacher).getByRole("textbox", { name: /^Unit test/ });
    await expect(cells).toHaveCount(pupils.length);
    for (const cell of await cells.all())
      await cell.fill((await cell.getAttribute("aria-label"))?.includes(child) ? "86" : "41");
    if (width === 360) await choose(teacher, "Penilaian", "Nilai akhir");
    const book = main(teacher);
    await expect(book.getByText(grades[0], { exact: true })).toBeVisible();
    await expect(book.getByText(grades[1], { exact: true })).toBeVisible();
    await shot(teacher, "02-nilai");
    await gallery(teacher, width, "nilai-predikat");
    await button(teacher, "Simpan nilai").click();
    await expect(main(teacher).getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await button(teacher, "Kirim nilai").click();
    await confirm(teacher, "Kirim nilai");
    await expect(main(teacher).getByText("Terkirim", { exact: true })).toBeVisible();

    // As homeroom teacher they count the days away and send the class to the principal.
    await teacher.goto(`/assessment/report-cards?unit=${unit}`);
    await row(teacher, group).click();
    await main(teacher)
      .getByRole("button", { name: /belum diisi/i })
      .first()
      .click();
    const entry = dialog(teacher);
    for (let i = 0; i < pupils.length; i++) {
      await expect(entry.getByText(`${i + 1} dari ${pupils.length} murid`)).toBeVisible();
      await entry.getByRole("textbox", { name: "Sakit" }).fill("1");
      await entry.getByRole("textbox", { name: "Izin" }).fill("0");
      await entry.getByRole("textbox", { name: "Tanpa keterangan" }).fill("0");
      await entry
        .getByRole("button", { name: i === pupils.length - 1 ? "Simpan" : "Simpan dan lanjut" })
        .click();
    }
    await expect(entry).toHaveCount(0);
    await button(teacher, "Kirim ke kepala sekolah").click();
    await confirm(teacher, "Kirim ke kepala sekolah");
    await expect(main(teacher).getByText("Menunggu kepala sekolah", { exact: true })).toBeVisible();
    await teacher.context().close();

    // The principal publishes and prints a card that reads in both languages.
    const principal = await as(browser, "spk_principal", width);
    await principal.goto(`/assessment/report-cards?unit=${unit}`);
    await row(principal, group).click();
    await button(principal, "Terbitkan rapor").click();
    await confirm(principal, "Terbitkan rapor");
    await expect(main(principal).getByText("Terbit", { exact: true })).toBeVisible();
    await button(principal, "Lihat rapor").click();
    await choose(principal, "Murid", child);
    const paper = main(principal).getByRole("article");
    for (const text of [
      "Laporan Hasil Belajar",
      "Student Report",
      "Predikat",
      "Homeroom Teacher",
      "Menunjukkan penguasaan yang baik dalam forces and motion.",
      "Shows good mastery of forces and motion.",
      `Grade scale: ${subject.scale}.`,
    ])
      await expect(paper).toContainText(text);
    const line = paper.getByRole("row", { name: new RegExp(subject.name) });
    await expect(line).toContainText(subject.english);
    await expect(line.getByRole("cell", { name: "86", exact: true })).toBeVisible();
    await expect(line.getByRole("cell", { name: grades[0], exact: true })).toBeVisible();
    await shot(principal, "03-rapor", true);
    await gallery(principal, width, "rapor-dua-bahasa", true);
    await principal.evaluate(() => {
      window.print = () => undefined;
    });
    await button(principal, `Cetak semua (${pupils.length})`).click();
    await expect(principal.locator(".doc-print .doc-sheet")).toHaveCount(pupils.length);
    if (process.env.CDK_LIVE_SHOTS)
      await principal.pdf({
        path: `${process.env.CDK_LIVE_SHOTS}/rapor-dua-bahasa-${width}.pdf`,
        preferCSSPageSize: true,
      });
    await principal.context().close();

    // The guardian reads the grade in Indonesian, and all of it in English after changing the language.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const cards = (name: string) => guardian.getByRole("region", { name }).getByRole("button");
    await cards("Rapor").click();
    await expect(dialog(guardian)).toContainText(`Predikat ${grades[0]}, ${subject.scale}`);
    await expect(dialog(guardian).getByRole("heading", { name: subject.name })).toBeVisible();
    await shot(guardian, "04-portal");
    await guardian.keyboard.press("Escape");
    const portal = guardian.url();
    await guardian.goto("/my-account/appearance");
    await choose(guardian, "Bahasa", "English");
    await expect(guardian.getByRole("heading", { name: "Appearance", level: 1 })).toBeVisible({
      timeout: 20_000,
    });
    await guardian.goto(portal);
    await cards("Report Cards").click();
    const card = dialog(guardian);
    await expect(card.getByRole("heading", { name: subject.english })).toBeVisible();
    await expect(card).toContainText(`Grade ${grades[0]}, ${subject.scale}`);
    await expect(card).toContainText("Shows good mastery of forces and motion.");
    await expect(card).toContainText("Absence");
    await nobodyElse(guardian, child);
    await shot(guardian, "05-portal-inggris");
    await gallery(guardian, width, "portal-rapor-inggris");
    await guardian.context().close();
  });
}

async function as(browser: Browser, role: Role, width: number) {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  return page;
}
const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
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
