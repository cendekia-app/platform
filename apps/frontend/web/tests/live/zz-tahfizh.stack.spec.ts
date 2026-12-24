import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, school } from "./stack";

// AC-008 of spec 0061: a circle from two classes, what its pupils recite, an exam, the printed report and the portal.
const journeys = [
  { width: 360, group: "MI 5", other: "MI 6", guardian: "mi_guardian" },
  { width: 1280, group: "MI 6", other: "MI 5", guardian: "mi_second_guardian" },
] as const;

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
    // The office arranges circles and reads no memorisation.
    const refused = await office.request.get(
      `/api/v1/tahfizh/students/${child!.studentId}/progress`,
      { headers: { "X-Unit-ID": unit } },
    );
    expect(refused.status()).toBe(403);
    await office.context().close();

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
    await shot(teacher, "05-daftar");
    await gallery(teacher, width, "hafalan");

    // A goal and an exam, from everything about the pupil.
    await pupil.click();
    await sheet.getByRole("button", { name: "Lihat hafalan" }).click();
    await expect(sheet.getByText("Selesai: 30")).toBeVisible();
    await expect(sheet.getByText("575", { exact: true })).toBeVisible();
    await sheet.getByRole("button", { name: "Atur target" }).click();
    await sheet.getByRole("button", { name: "Paling lambat" }).click();
    await teacher.getByRole("button", { name: "Bulan berikutnya" }).click();
    await teacher.locator('[data-date$="-20"]').click();
    await sheet.getByRole("button", { name: "Atur target" }).click();
    await expect(sheet.getByText(/^2 juz sampai/)).toBeVisible();
    await sheet.getByRole("button", { name: "Catat ujian juz" }).click();
    for (const name of ["Dari juz", "Sampai juz"]) {
      await sheet.getByRole("combobox", { name }).press("Enter");
      await teacher.getByRole("option", { name: "Juz 30" }).press("Enter");
    }
    await sheet.getByLabel("Nilai 0–100").fill("92");
    await sheet.getByRole("button", { name: "Lulus", exact: true }).click();
    await shot(teacher, "06-ujian");
    await gallery(teacher, width, "ujian");
    await sheet.getByRole("button", { name: "Catat ujian juz" }).click();
    await expect(sheet.getByText(/^Nilai 92/)).toBeVisible();
    await shot(teacher, "07-hafalan-murid");
    await gallery(teacher, width, "hafalan-murid");

    // A mistake is taken back with a reason, and the report prints with Arabic names.
    await sheet.getByRole("button", { name: "Batalkan Al-Mulk 12–20" }).click();
    await sheet.getByLabel("Alasan").fill("Salah memilih ayat");
    await sheet.getByRole("button", { name: "Batalkan setoran" }).click();
    await expect(sheet.getByText("Dibatalkan: Salah memilih ayat")).toBeVisible();
    await sheet.getByRole("button", { name: "Cetak laporan" }).click();
    await expect(sheet.getByText("الملك – المرسلات")).toBeVisible();
    await expect(sheet.getByText("Umar Guru Tahfizh")).toBeVisible();
    await shot(teacher, "08-laporan");
    await gallery(teacher, width, "laporan");
    await teacher.context().close();

    // The guardian reads the same progress, without the record that was taken back.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "Hafalan" });
    await expect(card).toContainText("Al-Mulk 1–11");
    await expect(card).toContainText("Perbaiki mad pada ayat 3.");
    await expect(card).toContainText("Lulus, Nilai 92");
    await expect(card).not.toContainText("Al-Mulk 12");
    await expect(card).not.toContainText("Salah memilih");
    await nobodyElse(guardian, child!.name);
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, "09-portal", true);
    await gallery(guardian, width, "portal-hafalan", true);
    await guardian.context().close();
  });
}
