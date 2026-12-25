import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, school } from "./stack";

// AC-010 of spec 0060: a kindergarten's day from arrival to pickup, and a narrative written from an observation.
const journeys = [
  { width: 360, group: "TK A", guardian: "tk_guardian" },
  { width: 1280, group: "TK B", guardian: "tk_second_guardian" },
] as const;

for (const { width, group, guardian: role } of journeys) {
  test(`${group} gets through the day at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const { preschool: unit, classes, students, guardianPin } = school();
    const [child, friend] = students[group]!;
    const at = `unit=${unit}&kelas=${classes[group]}`;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "tk", width, name, fullPage);

    // The guardian opens the portal and lets an aunt collect the child today.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    await expect(guardian.getByRole("heading", { name: child!.name, level: 1 })).toBeVisible();
    const part = (name: string) => guardian.getByRole("region", { name });
    await expect(part("Penjemputan")).toContainText("Belum ada catatan datang atau pulang");
    await part("Penjemputan").getByRole("button", { name: "Izinkan penjemput" }).click();
    const form = guardian.getByRole("dialog");
    await form.getByLabel("Nama penjemput").fill("Sari Bibi Contoh");
    await form.getByRole("combobox", { name: "Hubungan dengan anak" }).press("Enter");
    await guardian.getByRole("option", { name: "Kerabat" }).press("Enter");
    await shot(guardian, "01-izinkan");
    await gallery(guardian, width, "izinkan");
    await form.getByRole("button", { name: "Izinkan penjemput" }).click();
    await expect(part("Penjemputan")).toContainText("Sari Bibi Contoh");
    await nobodyElse(guardian, child!.name);

    // The teacher records who came in.
    const teacher = await asRole(browser, "tk_teacher", { width });
    teacher.setDefaultTimeout(15_000);
    const main = teacher.getByRole("main");
    const sheet = teacher.getByRole("dialog");
    await teacher.goto(`/preschool/pickup?${at}`);
    await expect(main.getByRole("heading", { name: "Penjemputan" })).toBeVisible();
    await main.getByRole("button", { name: "Catat kedatangan" }).click();
    await sheet.getByText(child!.name).click();
    await sheet.getByText(friend!.name).click();
    await shot(teacher, "02-kedatangan");
    await sheet.getByRole("button", { name: "Catat kedatangan" }).click();
    await expect(main.getByText("Di sekolah", { exact: true })).toHaveCount(3);
    await shot(teacher, "03-penjemputan");
    await gallery(teacher, width, "penjemputan");

    // Somebody unknown is turned away; the aunt takes the child home after her card was checked.
    await main.getByRole("button", { name: new RegExp(child!.name) }).click();
    await expect(sheet.getByText(/belum diverifikasi sekolah/)).toBeVisible();
    await sheet.getByRole("radio", { name: "Orang lain" }).click();
    await expect(sheet.getByRole("alert")).toContainText("Jangan serahkan");
    await expect(sheet.getByRole("button", { name: "Serahkan anak" })).toHaveCount(0);
    await shot(teacher, "04-jangan-serahkan");
    await gallery(teacher, width, "jangan-serahkan");
    await sheet.getByRole("radio", { name: /Sari Bibi Contoh/ }).click();
    await expect(sheet.getByRole("button", { name: "Serahkan anak" })).toBeDisabled();
    await sheet.getByRole("checkbox").click();
    await shot(teacher, "05-serahkan");
    await sheet.getByRole("button", { name: "Serahkan anak" }).click();
    await expect(sheet).toHaveCount(0);
    await main.getByRole("button", { name: new RegExp(child!.name) }).click();
    await expect(sheet.getByText("Nia Guru Kelas")).toBeVisible();
    await shot(teacher, "06-sudah-pulang");
    await sheet.getByRole("button", { name: "Tutup" }).click();

    // The other child's mother is not there. A guardian on the phone names a neighbour, and the teacher writes that down.
    await main.getByRole("button", { name: new RegExp(friend!.name) }).click();
    await sheet.getByRole("radio", { name: "Orang lain" }).click();
    await sheet.getByRole("button", { name: "Catat izin dari wali" }).click();
    const allow = teacher.getByRole("dialog", { name: "Catat izin dari wali" });
    await allow.getByLabel("Nama penjemput").fill("Tini Tetangga Contoh");
    await allow.getByRole("combobox", { name: "Hubungan dengan anak" }).press("Enter");
    await teacher.getByRole("option", { name: "Tetangga" }).press("Enter");
    await shot(teacher, "07-izin-telepon");
    await allow.getByRole("button", { name: "Catat izin dari wali" }).click();
    await expect(sheet.getByRole("radio", { name: /Tini Tetangga Contoh/ })).toBeVisible();
    await shot(teacher, "08-izin-tercatat");
    await sheet.getByRole("button", { name: "Tutup" }).click();

    // The day in words, a draft first.
    await teacher.goto(`/preschool/daily-notes?${at}`);
    await main.getByLabel("Kegiatan rombel hari ini").fill("Mengecap daun dan bernyanyi bersama.");
    const meal = main.getByRole("group", { name: `Makan ${child!.name}` });
    await meal.getByRole("button", { name: "Habis" }).click();
    await main
      .getByRole("group", { name: `Suasana hati ${child!.name}` })
      .getByRole("button", { name: "Ceria" })
      .click();
    await main
      .getByLabel(`Catatan tentang ${child!.name}`)
      .fill("Berani bercerita di depan kelas.");
    await main.getByLabel(`Catatan tentang ${friend!.name}`).fill("Mengantuk setelah makan.");
    await shot(teacher, "09-catatan");
    await main.getByRole("button", { name: "Simpan catatan" }).click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await guardian.reload();
    await expect(part("Catatan harian")).toContainText("Belum ada catatan");
    await teacher.getByRole("button", { name: "Kirim ke wali" }).filter({ visible: true }).click();
    await teacher.getByRole("alertdialog").getByRole("button", { name: "Kirim ke wali" }).click();
    await expect(main.getByText(/^Terkirim/)).toBeVisible();
    await shot(teacher, "10-terkirim", true);
    await gallery(teacher, width, "catatan", true);

    // The guardian reads who collected the child and how the day went, and nothing about the friend.
    await guardian.reload();
    await expect(part("Penjemputan")).toContainText("Dijemput Sari Bibi Contoh");
    await expect(part("Penjemputan").getByText("Datang", { exact: true })).toBeVisible();
    await nobodyElse(guardian, child!.name);
    await shot(guardian, "11-portal", true);
    await gallery(guardian, width, "portal", true);
    await part("Catatan harian").getByRole("button").click();
    await expect(form.getByText("Berani bercerita di depan kelas.")).toBeVisible();
    await expect(form).not.toContainText("Mengantuk");
    await shot(guardian, "12-portal-catatan");
    await form.getByRole("button", { name: "Tutup" }).click();
    await part("Penjemputan").getByRole("button", { name: "Hentikan izin" }).click();
    await guardian.getByRole("alertdialog").getByRole("button", { name: "Hentikan izin" }).click();
    await expect(part("Penjemputan").getByRole("button", { name: "Hentikan izin" })).toHaveCount(0);

    // An observation, then the narrative written beside it.
    await teacher.goto(`/preschool/development?${at}`);
    await expect(main.getByRole("button", { name: new RegExp(child!.name) })).toBeVisible();
    await main.getByRole("button", { name: "Catat pengamatan" }).click();
    await sheet.getByRole("combobox", { name: "Anak" }).press("Enter");
    await teacher.getByRole("option", { name: child!.name }).press("Enter");
    await sheet
      .getByLabel("Yang terlihat")
      .fill("Menyusun sepuluh balok, lalu mengajak teman menghitung.");
    await sheet.getByText("Kognitif").click();
    await sheet.getByText("Sosial emosional").click();
    await shot(teacher, "13-pengamatan");
    await gallery(teacher, width, "pengamatan");
    await sheet.getByRole("button", { name: "Catat pengamatan" }).click();
    await expect(sheet).toHaveCount(0);
    await shot(teacher, "14-perkembangan");
    await gallery(teacher, width, "perkembangan");
    await main.getByRole("button", { name: new RegExp(child!.name) }).click();
    await expect(sheet.getByText(/Menyusun sepuluh balok/)).toBeVisible();
    await shot(teacher, "15-pengamatan-anak");

    await teacher.goto(`/assessment/gradebook?unit=${unit}`);
    await main
      .getByRole("listitem")
      .filter({ hasText: "Perkembangan anak" })
      .filter({ hasText: group })
      .getByRole("button")
      .first()
      .click();
    await main.getByRole("button", { name: "Lihat pengamatan" }).first().click();
    await expect(main.getByText(/Menyusun sepuluh balok/)).toBeVisible();
    await main
      .getByRole("textbox", { name: `Uraian ${child!.name}` })
      .fill(`${child!.name} mampu menghitung sampai sepuluh dan senang bekerja bersama teman.`);
    await shot(teacher, "16-uraian");
    await gallery(teacher, width, "uraian");
    await main.getByRole("button", { name: "Simpan nilai" }).click();
    await expect(main.getByText(/perubahan belum disimpan/)).toHaveCount(0);
    await teacher.context().close();
    await guardian.context().close();
  });
}
