import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, school } from "./stack";

// AC-008 and AC-012 of spec 0061: a circle from two classes, what its pupils recite and read, a test of a book, one goal
// for several pupils, an exam, the printed report and the portal.
const journeys = [
  { width: 360, group: "MI 5", other: "MI 6", guardian: "mi_guardian" },
  { width: 1280, group: "MI 6", other: "MI 5", guardian: "mi_second_guardian" },
] as const;

async function printPaper(page: Page, width: number, who: string, original: string) {
  await page.evaluate(() => {
    window.print = () => undefined;
  });
  const print = page.getByRole("button", { name: "Cetak", exact: true });
  await expect(print).toBeVisible();
  expect((await print.boundingBox())?.height).toBeGreaterThanOrEqual(44);
  await print.click();
  const output = page.locator(".doc-print article");
  await expect(output).toContainText(original);
  await expect(output).toContainText("Berlaku");
  await page.emulateMedia({ media: "print" });
  await expect(output.getByText(original, { exact: true })).toBeVisible();
  await expect(output.getByText(/SYH-\d+/)).toBeVisible();
  await expect(output.getByText("Kepala Contoh", { exact: true })).toBeVisible();
  const dir = process.env.CDK_LIVE_SHOTS;
  const pdf = await page.pdf({
    preferCSSPageSize: true,
    ...(dir && { path: `${dir}/${width}-${who}.pdf` }),
  });
  const text = pdf.toString("latin1");
  expect(text.match(/\/Type\s*\/Page\b/g)).toHaveLength(1);
  expect(text).toMatch(/\/MediaBox\s*\[0 0 84\d(?:\.\d+)? 59\d(?:\.\d+)?\]/);
  await page.emulateMedia({ media: "screen" });
  await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
}

async function rename(page: Page, unit: string, student: string, fullName: string) {
  const path = `/api/v1/people/students/${student}`;
  const headers = { "X-Unit-ID": unit };
  const current = await page.request.get(path, { headers });
  expect(current.status()).toBe(200);
  const { version } = (await current.json()) as { version: number };
  const response = await page.request.patch(path, {
    headers: { ...headers, "If-Match": `"${version}"` },
    data: { fullName },
  });
  expect(response.status()).toBe(200);
}

for (const { width, group, other, guardian: role } of journeys) {
  test(`a circle for ${group} recites and is examined at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const { madrasah: unit, students, guardianPin } = school();
    const [child, friend] = students[group]!;
    const guest = students[other]![2]!;
    const circle = `Halaqah ${group}`;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "tahfizh", width, name, fullPage);

    // The office makes the circle with pupils of two classes.
    const office = await asRole(browser, "mi_operator", { width });
    office.setDefaultTimeout(15_000);
    await office.goto(`/tahfizh/circles?unit=${unit}`);
    await office.getByRole("main").getByRole("button", { name: "Buat halaqah" }).click();
    const form = office.getByRole("dialog");
    await form.getByLabel("Nama halaqah").fill(circle);
    await form.getByRole("button", { name: "Guru" }).click();
    await office.getByRole("option", { name: /Umar Guru Tahfizh/ }).click();
    const inClass = form.getByRole("combobox", { name: "Pilih murid dari rombel" });
    const openClass = async (name: string) => {
      await inClass.press("Enter");
      await office.getByRole("option", { name }).press("Enter");
    };
    await openClass(other);
    await form.getByText(guest.name).click();
    await openClass(group);
    await form.getByText(child!.name).click();
    await form.getByText(friend!.name).click();
    await expect(form.getByText("3 murid dipilih")).toBeVisible();
    await shot(office, "01-buat-halaqah");
    await gallery(office, width, "buat-halaqah");
    await form.getByRole("button", { name: "Buat halaqah" }).click();
    await expect(office.getByRole("main").getByRole("button", { name: circle })).toContainText("3");
    await shot(office, "02-halaqah");
    await gallery(office, width, "halaqah");

    // The school lists the books its pupils learn to read from. The second journey finds them there.
    await office.getByRole("main").getByRole("button", { name: "Buku membaca" }).click();
    const names = form.getByRole("textbox", { name: /^Nama buku/ });
    for (const name of ["Jilid 1", "Jilid 2"]) {
      const number = Number(name.at(-1));
      if ((await names.count()) < number) {
        await form.getByRole("button", { name: "Tambah buku" }).click();
        await form.getByRole("textbox", { name: `Nama buku ${number}` }).fill(name);
        await form.getByLabel(`Jumlah halaman buku ${number}`).fill("40");
      }
    }
    await shot(office, "02-buku-membaca");
    await gallery(office, width, "buku-membaca");
    await form.getByRole("button", { name: "Simpan buku" }).click();
    await expect(form).toHaveCount(0);

    // The office arranges circles and reads no memorisation.
    const refused = await office.request.get(
      `/api/v1/tahfizh/students/${child!.studentId}/progress`,
      { headers: { "X-Unit-ID": unit } },
    );
    expect(refused.status()).toBe(403);
    const studentRole = width === 360 ? "mi_student" : "mi_second_student";
    const invited = await office.request.post("/api/v1/auth/student-invitations", {
      headers: { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() },
      data: { studentId: child!.studentId, email: `${studentRole}@example.test` },
    });
    expect(invited.status()).toBe(201);

    // The teacher notes what the pupil knew before, then what they recite today.
    const teacher = await asRole(browser, "mi_teacher", { width });
    teacher.setDefaultTimeout(15_000);
    const main = teacher.getByRole("main");
    const sheet = teacher.getByRole("dialog");
    const pupil = main.getByRole("button", { name: new RegExp(child!.name) });
    const ayah = (index: number) => sheet.getByLabel("Ayat").nth(index);
    await teacher.goto(`/tahfizh/memorisation?unit=${unit}`);
    await main.getByRole("combobox", { name: "Halaqah atau rombel" }).press("Enter");
    await teacher.getByRole("option", { name: circle }).press("Enter");
    await expect(pupil).toContainText("Belum pernah");
    if (width === 360) {
      await teacher.setViewportSize({ width: 320, height: 800 });
      const last = pupil
        .getByText("Terakhir setor: Belum pernah", { exact: true })
        .filter({ visible: true });
      await expect(last).toBeVisible();
      const row = await pupil.boundingBox();
      const date = await last.boundingBox();
      expect(row!.height).toBeGreaterThanOrEqual(44);
      expect(date!.x + date!.width).toBeLessThanOrEqual(row!.x + row!.width);
      await shoot(teacher, "tahfizh", 320, "03-kompak");
      await teacher.setViewportSize({ width, height: 780 });
    }
    await pupil.click();
    await sheet.getByRole("button", { name: "Sudah hafal" }).click();
    await sheet.getByRole("combobox", { name: "Isi satu juz penuh" }).press("Enter");
    await teacher.getByRole("option", { name: "Juz 30" }).press("Enter");
    await expect(ayah(1)).toHaveValue("6");
    await shot(teacher, "03-sudah-hafal");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet).toHaveCount(0);

    await pupil.click();
    await sheet.getByRole("button", { name: "Dari surah" }).click();
    await teacher.getByPlaceholder("Cari").fill("mulk");
    await teacher.getByRole("option", { name: /Al-Mulk/ }).click();
    await ayah(1).fill("40");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet.getByText("Surah ini punya 30 ayat")).toBeVisible();
    await ayah(1).fill("11");
    await sheet.getByLabel("Catatan").fill("Perbaiki mad pada ayat 3.");
    await shot(teacher, "04-setoran", true);
    await gallery(teacher, width, "setoran");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(pupil).toContainText("Hari ini");

    // The next deposit starts where this one ended. It did not go well, so it does not count.
    await pupil.click();
    await expect(sheet.getByText("Terakhir: Al-Mulk 1–11, lancar")).toBeVisible();
    await expect(ayah(0)).toHaveValue("12");
    await ayah(1).fill("20");
    await sheet.getByRole("button", { name: "Ulang" }).click();
    await expect(sheet.getByText(/belum dihitung/)).toBeVisible();
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet).toHaveCount(0);

    // The same pupil reads the first book to its end. The kind stays for the next pupil who comes to read.
    const page = (which: "Dari" | "Sampai") => sheet.getByLabel(`${which} halaman`);
    await pupil.click();
    await sheet.getByRole("button", { name: "Membaca", exact: true }).click();
    await expect(page("Dari")).toHaveValue("1");
    await page("Sampai").fill("3");
    await shot(teacher, "05-membaca", true);
    await gallery(teacher, width, "membaca");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(pupil).toContainText("Jilid 1, hal. 4");
    const second = main.getByRole("button", { name: new RegExp(friend!.name) });
    await second.click();
    await expect(page("Dari")).toHaveValue("1");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(second).toContainText("Jilid 1, hal. 2");
    await pupil.click();
    await expect(sheet.getByText("Terakhir: Jilid 1, hal. 1–3, lancar")).toBeVisible();
    await page("Sampai").fill("41");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet.getByText("Buku ini punya 40 halaman")).toBeVisible();
    await page("Sampai").fill("40");
    await sheet.getByRole("button", { name: "Catat setoran" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(pupil).toContainText("Jilid 1 selesai, siap tes");

    // The next book opens after the test of this one.
    await pupil.click();
    await expect(sheet.getByText(/^Jilid 1 sudah dibaca sampai akhir/)).toBeVisible();
    await shot(teacher, "05-siap-tes", true);
    await gallery(teacher, width, "siap-tes");
    await sheet.getByRole("button", { name: "Catat tes" }).click();
    await expect(sheet.getByRole("combobox", { name: "Buku" })).toContainText("Jilid 1");
    await sheet.getByLabel("Nilai 0–100").fill("88");
    await sheet.getByRole("button", { name: "Lulus", exact: true }).click();
    await shot(teacher, "05-tes-buku", true);
    await sheet.getByRole("button", { name: "Catat ujian" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(pupil).toContainText("Jilid 2, hal. 1");

    // One goal for the two pupils of this class.
    for (const { name } of [child!, friend!])
      await main
        .getByRole("listitem")
        .filter({ hasText: name })
        .getByRole("checkbox", { name: "Pilih baris" })
        .click();
    await shot(teacher, "05-pilih-murid");
    await main.page().getByRole("toolbar").getByRole("button", { name: "Atur target" }).click();
    await expect(sheet.getByText("2 murid")).toBeVisible();
    await sheet.getByRole("button", { name: "Keduanya" }).click();
    await sheet.getByLabel("Sampai halaman").fill("40");
    await sheet.getByRole("button", { name: "Paling lambat" }).click();
    await teacher.getByRole("button", { name: "Bulan berikutnya" }).click();
    await teacher.locator('[data-date$="-20"]').click();
    await shot(teacher, "05-target", true);
    await gallery(teacher, width, "target");
    await sheet.getByRole("button", { name: "Atur target" }).click();
    await expect(sheet).toHaveCount(0);
    await shot(teacher, "05-daftar");
    await gallery(teacher, width, "daftar");

    // An exam of a juz, from everything about the pupil.
    await pupil.click();
    await sheet.getByRole("button", { name: "Lihat perkembangan" }).click();
    await expect(sheet.getByText("Selesai: 30")).toBeVisible();
    await expect(sheet.getByText("575", { exact: true })).toBeVisible();
    await expect(sheet.getByText(/^An-Nas – Ad-Duha, 100%|^Ad-Duha – An-Nas, 100%/)).toBeVisible();
    await expect(sheet.getByText(/^Jilid 1, hal. 40 \(sampai/)).toBeVisible();
    await sheet.getByRole("button", { name: "Catat ujian" }).click();
    for (const name of ["Dari juz", "Sampai juz"]) {
      await sheet.getByRole("combobox", { name }).press("Enter");
      await teacher.getByRole("option", { name: "Juz 30" }).press("Enter");
    }
    await sheet.getByLabel("Nilai 0–100").fill("92");
    await sheet.getByRole("button", { name: "Lulus", exact: true }).click();
    await shot(teacher, "06-ujian");
    await gallery(teacher, width, "ujian");
    await sheet.getByRole("button", { name: "Catat ujian" }).click();
    await expect(sheet.getByText(/nilai 92/)).toBeVisible();
    await shot(teacher, "07-hafalan-murid");
    await gallery(teacher, width, "hafalan-murid");

    // A mistake is taken back with a reason, and the report prints with Arabic names.
    await sheet.getByRole("button", { name: "Batalkan Al-Mulk 12–20" }).click();
    await sheet.getByLabel("Alasan").fill("Salah memilih ayat");
    await sheet.getByRole("button", { name: "Batalkan setoran" }).click();
    await expect(sheet.getByText("Dibatalkan: Salah memilih ayat")).toBeVisible();
    await sheet.getByRole("button", { name: "Cetak laporan" }).click();
    await expect(sheet.getByText("الملك – المرسلات")).toBeVisible();
    await expect(sheet.getByRole("cell", { name: "Tes Jilid 1" })).toBeVisible();
    await expect(sheet.getByText("Umar Guru Tahfizh")).toBeVisible();
    await shot(teacher, "08-laporan");
    await gallery(teacher, width, "laporan");
    await teacher.context().close();

    const principal = await asRole(browser, "mi_principal", { width });
    principal.setDefaultTimeout(15000);
    const original = `${child!.name} ${"Contoh ".repeat(10)}`
      .slice(0, 60)
      .trimEnd()
      .padEnd(60, "A");
    await rename(office, unit, child!.studentId, original);
    await principal.goto(`/?unit=${unit}`);
    await principal.getByRole("button", { name: "Cari", exact: true }).click();
    await principal.getByRole("option", { name: /Setoran Al-Qur’an/ }).click();
    await expect(principal).toHaveURL(/\/tahfizh\/memorisation/);
    const desk = principal.getByRole("main");
    const search = desk.getByRole("button", { name: "Cari nomor syahadah" });
    await search.press("Enter");
    const dialog = principal.getByRole("dialog").last();
    const find = dialog.getByRole("textbox", { name: "Cari nomor syahadah" });
    await find.fill("SYH-000000");
    await find.press("Enter");
    await expect(dialog.getByRole("alert")).toContainText("Syahadah tidak ditemukan");
    await shot(principal, "10-tidak-ada");
    await dialog.press("Escape");
    await expect(search).toBeFocused();
    const groups = desk.getByRole("combobox", { name: "Halaqah atau rombel" });
    if (await groups.isVisible()) {
      await groups.press("Enter");
      await principal.getByRole("option", { name: circle }).press("Enter");
    }
    await desk.getByRole("button", { name: new RegExp(child!.name) }).click();
    const detail = dialog.getByRole("button", { name: "Lihat perkembangan" });
    if (await detail.isVisible()) await detail.click();
    const certificate = dialog
      .getByRole("listitem")
      .filter({ hasText: "nilai 92" })
      .getByRole("button", { name: "Syahadah" });
    await certificate.press("Enter");
    await expect(dialog).toContainText("Nomor dibuat saat diterbitkan.");
    await expect(dialog).toContainText(original);
    await shot(principal, "11-tinjau");
    const issue = async (label: string) => {
      await dialog.getByRole("button", { name: label }).click();
      await principal.getByRole("alertdialog").getByRole("button", { name: label }).click();
      await expect(dialog.getByRole("article")).toContainText("Berlaku");
    };
    await issue("Terbitkan syahadah");
    const number = (await dialog.getByRole("article").innerText()).match(/SYH-\d+/)?.[0];
    expect(number).toBeTruthy();
    await shot(principal, "12-terbit");
    await principal.evaluate(() => document.documentElement.classList.add("dark"));
    await shot(principal, "12-terbit-dark");
    await principal.evaluate(() => document.documentElement.classList.remove("dark"));
    await rename(office, unit, child!.studentId, child!.name);
    await office.context().close();
    await printPaper(principal, width, "kepala", original);
    await dialog.getByRole("button", { name: "Kembali" }).click();
    await expect(certificate).toBeFocused();
    await dialog.press("Escape");
    await search.click();
    await find.fill(number!);
    await find.press("Enter");
    await expect(dialog.getByRole("article")).toContainText(original);
    await shot(principal, "13-cari");

    // The guardian reads the same progress, without the record that was taken back.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "Al-Qur’an" });
    await expect(card).toContainText("Al-Mulk 1–11");
    await expect(card).toContainText("Perbaiki mad pada ayat 3.");
    await expect(card).toContainText("Lulus, nilai 92");
    await expect(card).toContainText("Jilid 2, hal. 1");
    await expect(card).toContainText("Tes Jilid 1");
    await expect(card).not.toContainText("Al-Mulk 12");
    await expect(card).not.toContainText("Salah memilih");
    await nobodyElse(guardian, child!.name);
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, "09-portal", true);
    await gallery(guardian, width, "portal-hafalan", true);
    await card.getByRole("button", { name: "Syahadah" }).click();
    await printPaper(guardian, width, "wali", original);
    await shot(guardian, "14-wali");
    const own = await openMail(browser, studentRole, `${studentRole}@example.test`, width);
    await own.page.goto(own.link);
    await own.page.getByLabel("Tanggal lahir").pressSequentially("06052016");
    await own.page.getByRole("button", { name: "Buka data saya" }).click();
    await own.page
      .getByRole("region", { name: "Al-Qur’an" })
      .getByRole("button", { name: "Syahadah" })
      .click();
    await printPaper(own.page, width, "murid", original);
    await shot(own.page, "15-murid");
    await own.page.context().close();
    await dialog.getByRole("button", { name: "Batalkan syahadah" }).click();
    await dialog.getByLabel("Alasan").fill("Salah pilih ujian");
    await dialog.getByRole("button", { name: "Batalkan syahadah" }).click();
    await expect(dialog.getByRole("article")).toContainText("Dibatalkan");
    await shot(principal, "16-batal");
    await guardian.getByRole("button", { name: "Cetak", exact: true }).click();
    await expect(guardian.getByRole("alert")).toContainText("Syahadah tidak ditemukan");
    await expect(guardian.locator(".doc-print")).toHaveCount(0);
    await shot(guardian, "17-ditolak");
    await guardian.context().close();
    await dialog.press("Escape");
    await desk.getByRole("button", { name: new RegExp(child!.name) }).click();
    if (await detail.isVisible()) await detail.click();
    await certificate.click();
    await issue("Terbitkan pengganti");
    await expect(dialog.getByRole("article")).not.toContainText(number!);
    await shot(principal, "18-pengganti");
    await principal.context().close();
  });
}
