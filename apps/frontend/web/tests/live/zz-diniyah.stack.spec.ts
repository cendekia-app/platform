import { type Browser, expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-008 of spec 0062: from the subjects of the ministry's guide to the printed report book, the portal and the calendar.
const journeys = [
  { width: 360, group: "Ula 1", guardian: "mdt_guardian" },
  { width: 1280, group: "Ula 2", guardian: "mdt_second_guardian" },
] as const;
const teacherName = "Hasan Guru Diniyah";
// The mean is 76.2, so the card says 76. The score to reach is 75, and the guide gives A above 92.
const scores = ["94", "80", "77", "70", "60"];
const hijri = /\d{1,2} \S+( \S+)? 14\d{2} H/;

for (const { width, group, guardian: role } of journeys) {
  test(`class ${group} gets a diniyah report book at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { diniyah: unit, students, guardianPin } = school();
    const pupils = students[group]!;
    const child = pupils[0]!.name;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "diniyah", width, name, fullPage);

    // The office takes the subjects from the guide and says who teaches two of them.
    const office = await as(browser, "mdt_operator", width);
    await office.goto(`/institution/subjects?unit=${unit}`);
    if (width === 360) await button(office, "Isi dari daftar nasional").first().click();
    await expect(main(office).getByText("Arab Pegon")).toBeVisible();
    await shot(office, "01-mapel");
    await main(office).getByRole("button", { name: /Fikih/ }).click();
    await expect(dialog(office).getByLabel("Nama dalam huruf Arab")).toHaveValue("الفقه");
    await shot(office, "02-nama-arab");
    await gallery(office, width, "mapel-arab");
    await office.keyboard.press("Escape");
    await office.goto(`/institution/teaching?unit=${unit}`);
    await row(office, group).click();
    await choose(office, "Pengajar Fikih", teacherName);
    await choose(office, "Pengajar Imla", teacherName);
    await dialog(office).getByRole("button", { name: "Simpan" }).click();
    await expect(row(office, group)).toContainText("2 mapel");

    // The school shows Hijri dates from today, and the calendar follows.
    if (width === 360) {
      await office.goto(`/calendar?unit=${unit}`);
      await expect(main(office).getByRole("button", { name: /\d{4}/ }).first()).toBeVisible();
      await expect(main(office).getByRole("button", { name: hijri })).toHaveCount(0);
      await office.goto(`/configuration/policies?topik=calendar&unit=${unit}`);
      await button(office, "Ubah Tanggal Hijriah").click();
      await dialog(office).getByRole("radio", { name: "Menurut Kemenag", exact: true }).click();
      await dialog(office).getByLabel("Alasan").fill("Orang tua memakai kalender Hijriah.");
      await shot(office, "03-kebijakan");
      await dialog(office).getByRole("button", { name: "Simpan perubahan" }).click();
      await expect(dialog(office).getByText("Perubahan tersimpan")).toBeVisible();
      await dialog(office).getByRole("button", { name: "Selesai" }).click();
    }
    await office.goto(`/calendar?unit=${unit}`);
    const today = main(office).locator('[aria-current="date"]');
    await expect(today).toHaveAccessibleName(hijri);
    const spills = await main(office)
      .locator("[data-day]")
      .evaluateAll((days) => days.filter((d) => d.scrollWidth > d.clientWidth).length);
    expect(spills, "days whose two dates do not fit").toBe(0);
    await expect(office.getByText("MDT_ULA")).toHaveCount(0);
    await today.click();
    await shot(office, "04-kalender", true);
    await gallery(office, width, "kalender-hijriah", true);
    await office.context().close();

    // The teacher scores both subjects and hands them in.
    const teacher = await as(browser, "mdt_teacher", width);
    for (const subject of ["Fikih", "Imla"]) await score(teacher, unit, group, subject);
    await shot(teacher, "05-nilai");

    // Without the words for conduct the class stays with the teacher.
    await teacher.goto(`/assessment/report-cards?unit=${unit}`);
    await row(teacher, group).click();
    await expect(main(teacher).getByRole("heading", { name: `Rapor ${group}` })).toBeVisible();
    await button(teacher, "Kirim ke kepala sekolah").click();
    await expect(teacher.getByRole("alertdialog")).toContainText(
      `Kepribadian ${pupils.length} murid belum diisi.`,
    );
    await shot(teacher, "06-belum-lengkap");
    await teacher.getByRole("button", { name: "Lengkapi dulu" }).click();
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
      await mark(entry, "Kelakuan", "Baik sekali");
      await mark(entry, "Kerajinan", "Baik");
      await mark(entry, "Kebersihan", i ? "Cukup" : "Baik");
      if (i === 0) {
        await entry
          .getByRole("textbox", { name: /Catatan wali kelas/ })
          .fill("Rajin mengulang pelajaran di rumah.");
        await shot(teacher, "07-kepribadian");
        await gallery(teacher, width, "kepribadian");
      }
      await entry
        .getByRole("button", { name: i === pupils.length - 1 ? "Simpan" : "Simpan dan lanjut" })
        .click();
    }
    await expect(entry).toHaveCount(0);
    await button(teacher, "Kirim ke kepala sekolah").click();
    await confirm(teacher, "Kirim ke kepala sekolah");
    await expect(main(teacher).getByText("Menunggu kepala sekolah", { exact: true })).toBeVisible();
    await teacher.context().close();

    // The principal reads the book, publishes it and prints the class.
    const principal = await as(browser, "mdt_principal", width);
    await principal.goto(`/assessment/report-cards?unit=${unit}`);
    await row(principal, group).click();
    await button(principal, "Terbitkan rapor").click();
    await confirm(principal, "Terbitkan rapor");
    await expect(main(principal).getByText("Terbit", { exact: true })).toBeVisible();
    await button(principal, "Lihat rapor").click();
    await choose(principal, "Murid", child);
    const paper = main(principal).getByRole("article");
    await expect(paper).toContainText("Rapor Madrasah Diniyah Takmiliyah");
    for (const text of ["الفقه", "الإملاء", "Rata-rata kelas", "Kelakuan", "A (Baik sekali)"])
      await expect(paper).toContainText(text);
    await expect(paper).toContainText(hijri);
    await expect(paper).not.toContainText("Capaian Kompetensi");
    await expect(paper.getByRole("row", { name: /Fikih/ })).toContainText(/94\s*A\s*76/);
    await shot(principal, "08-rapor", true);
    await gallery(principal, width, "rapor-diniyah", true);
    await principal.evaluate(() => {
      window.print = () => undefined;
    });
    await button(principal, `Cetak semua (${pupils.length})`).click();
    await expect(principal.locator(".doc-print .doc-sheet")).toHaveCount(pupils.length);
    if (process.env.CDK_LIVE_SHOTS)
      await principal.pdf({
        path: `${process.env.CDK_LIVE_SHOTS}/rapor-diniyah-${width}.pdf`,
        preferCSSPageSize: true,
      });
    await principal.context().close();

    // The guardian reads the same letters and averages, and no other child's name.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    await guardian.getByRole("region", { name: "Rapor" }).getByRole("button").click();
    const card = dialog(guardian);
    await expect(card.getByRole("heading", { name: /Fikih/ })).toContainText("الفقه");
    await expect(card.getByText("Huruf A, rata-rata kelas 76")).toHaveCount(2);
    await expect(card).toContainText("A (Baik sekali)");
    await nobodyElse(guardian, child);
    await shot(guardian, "09-portal");
    await gallery(guardian, width, "portal-rapor-diniyah");
    await guardian.context().close();
  });
}

/** One assessment in one subject, a score for everybody, then handed in. */
async function score(page: Page, unit: string, group: string, subject: string) {
  const sheet = dialog(page);
  await page.goto(`/assessment/gradebook?unit=${unit}`);
  await main(page)
    .getByRole("button", { name: new RegExp(`${subject}.*${group}`) })
    .click();
  await button(page, "Buat penilaian").click();
  await sheet.getByRole("textbox", { name: "Nama penilaian" }).fill("Ujian lisan");
  await sheet.getByRole("textbox", { name: "Materi yang dinilai" }).fill(`bab pertama ${subject}`);
  await sheet.getByRole("button", { name: "Simpan penilaian" }).click();
  await expect(sheet).toHaveCount(0);
  // The book lists pupils by name, and the child with a guardian gets the best score.
  const child = school().students[group]![0]!.name;
  const cells = main(page).getByRole("textbox", { name: /^Ujian lisan/ });
  await expect(cells).toHaveCount(scores.length);
  const rest = scores.slice(1);
  for (const cell of await cells.all()) {
    const best = (await cell.getAttribute("aria-label"))?.includes(child);
    await cell.fill(best ? scores[0]! : rest.shift()!);
  }
  await button(page, "Simpan nilai").click();
  await expect(main(page).getByText(/perubahan belum disimpan/)).toHaveCount(0);
  await button(page, "Kirim nilai").click();
  await confirm(page, "Kirim nilai");
  await expect(main(page).getByText("Terkirim", { exact: true })).toBeVisible();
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
const mark = (sheet: ReturnType<typeof dialog>, question: string, answer: string) =>
  sheet
    .getByRole("group", { name: question })
    .getByRole("button", { name: answer, exact: true })
    .click();

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label, exact: true }).press("Enter");
  await page.getByRole("option", { name: option, exact: true }).press("Enter");
}
