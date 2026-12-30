import { expect, type Page, test } from "@playwright/test";

import { letStudentIn, openMail, recordConsent, shot } from "./family";
import { asRole, school } from "./stack";

const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
const button = (page: Page, name: string) => main(page).getByRole("button", { name, exact: true });

async function choose(page: Page, label: string, option: string, index = 0) {
  await page.getByRole("combobox", { name: label, exact: true }).nth(index).press("Enter");
  await page.getByRole("option", { name: option, exact: true }).press("Enter");
}

async function pictures(page: Page, name: string, text: string) {
  for (const width of [360, 1280]) {
    await page.setViewportSize({ width, height: 800 });
    await expect(page.getByText(text, { exact: true }).first()).toBeVisible();
    await shot(page, "kelompok", width, name, true);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  }
}

// A fresh stack has neither the report card journey's subjects nor the timetable journey's hours.
async function prepare(page: Page, unit: string) {
  await page.goto(`/institution/subjects?unit=${unit}`);
  const maths = main(page).getByText("Matematika", { exact: true });
  const empty = main(page).getByText("Belum ada mata pelajaran");
  await expect(maths.or(empty)).toBeVisible();
  if (await empty.isVisible()) {
    await button(page, "Isi dari daftar nasional").first().click();
    await expect(maths).toBeVisible();
  }
  await page.goto(`/institution/teaching?unit=${unit}`);
  const row = main(page).getByRole("button", { name: /4B/ });
  await row.click();
  const teacher = dialog(page).getByRole("combobox", { name: "Pengajar Matematika" });
  await expect(teacher).toBeVisible();
  if (!(await teacher.innerText()).includes("Tari Guru Mapel")) {
    await choose(page, "Pengajar Matematika", "Tari Guru Mapel");
    await dialog(page).getByRole("button", { name: "Simpan" }).click();
    await expect(row).toContainText("1 mapel");
  }
  await page.goto(`/institution/hours?unit=${unit}`);
  const week = main(page).getByRole("heading", { name: "Senin–Minggu" });
  const setup = button(page, "Atur jam pelajaran");
  await expect(week.or(setup).first()).toBeVisible();
  if (!(await week.isVisible())) {
    await setup.click();
    for (const day of ["Jumat", "Sabtu", "Minggu"])
      await dialog(page).getByRole("button", { name: day, exact: true }).click();
    await dialog(page).getByRole("button", { name: "Simpan" }).click();
    await expect(week).toBeVisible();
  }
}

test("a divided hour reaches both teachers and each child's own week", async ({ browser }) => {
  test.setTimeout(300_000);
  const unit = school().units[0];
  const pupils = school().students["4B"]!;
  const student = pupils[0]!;
  const child = pupils[4]!;
  const office = await asRole(browser, "operator", { width: 360 });
  await prepare(office, unit);
  const form = dialog(office);
  const query = `unit=${unit}&rombel=${school().classes["4B"]}`;
  await office.goto(`/curriculum/groups?${query}`);
  await button(office, "Bagi rombel").click();
  await form.getByRole("textbox", { name: "Nama pembagian" }).fill("Latihan");
  for (const [i, name] of ["Pagi", "Siang"].entries()) {
    await form.getByRole("textbox", { name: "Nama kelompok" }).nth(i).fill(name);
    await choose(office, "Mata pelajaran", "Matematika", i);
    await choose(office, "Guru", i ? "Yuni Wali Kelas" : "Tari Guru Mapel", i);
  }
  await choose(office, `Kelompok ${student.name}`, "Pagi");
  await choose(office, `Kelompok ${child.name}`, "Siang");
  await pictures(office, "form", "Kelompok tiap murid");
  await form.getByRole("button", { name: "Simpan pembagian" }).click();
  await expect(form).toHaveCount(0);
  await expect(main(office).getByText(new RegExp(pupils[1]!.name))).toBeVisible();
  await pictures(office, "rombel", "3 murid belum punya kelompok");

  await office.goto(`/curriculum/schedule?${query}`);
  await expect(main(office).getByText(/3 murid 4B belum punya kelompok/)).toBeVisible();
  await button(office, "Ubah jadwal").click();
  const today = new Intl.DateTimeFormat("id-ID", {
    weekday: "long",
    timeZone: "Asia/Jakarta",
  }).format(new Date());
  const cell = main(office).getByRole("button", { name: new RegExp(`^${today} jam ke-3,`) });
  for (const group of ["Pagi", "Siang"]) {
    await main(office)
      .getByRole("radio", { name: new RegExp(`Matematika · ${group}`) })
      .press("Space");
    await cell.click();
  }
  await expect(cell).toContainText("Pagi");
  await expect(cell).toContainText("Siang");
  await button(office, "Simpan jadwal").click();
  await expect(office.getByText("Jadwal 4B disimpan")).toBeVisible();
  await pictures(office, "jadwal", "Matematika · Pagi");

  const head = await asRole(browser, "principal", { width: 360 });
  await head.goto(`/curriculum/load?unit=${unit}`);
  for (const teacher of ["Tari Guru Mapel", "Yuni Wali Kelas"])
    await main(head).getByText(teacher, { exact: true }).click();
  await expect(main(head).getByText("4B · Matematika · Pagi").locator("..")).toContainText(
    "1 jam pelajaran · 40 menit",
  );
  await pictures(head, "beban", "4B · Matematika · Siang");
  await button(head, "Ekspor").click();
  const download = head.waitForEvent("download");
  await head.getByRole("menuitem", { name: /Excel/ }).first().click();
  expect((await download).suggestedFilename()).toMatch(/\.xlsx$/);
  await head.context().close();

  const teacher = await asRole(browser, "teacher", { width: 360 });
  for (const path of ["groups", "load"]) {
    await teacher.goto(`/curriculum/${path}?unit=${unit}`);
    await pictures(teacher, `ditolak-${path}`, "Halaman tidak ditemukan");
  }
  await teacher.goto(`/curriculum/journal?unit=${unit}`);
  await main(teacher)
    .getByRole("button", { name: /Isi jurnal 4B, Matematika · Pagi, Jam ke-3/ })
    .click();
  await dialog(teacher).getByRole("textbox", { name: "Materi" }).fill("Hitung pecahan");
  await dialog(teacher).getByRole("button", { name: "Simpan jurnal" }).click();
  await pictures(teacher, "jurnal", "Hitung pecahan");
  await teacher.context().close();

  const pupil = await letStudentIn(browser, "student", student.name, 360);
  await pictures(pupil, "siswa", "Matematika · Pagi");
  await expect(pupil.getByText("Matematika · Siang")).toHaveCount(0);
  const other = await pupil.request.get("/api/v1/academic/family/timetable", {
    headers: { "X-Child-ID": child.studentId },
  });
  expect(other.status()).toBe(404);
  await pupil.context().close();

  const openGuardian = async () => {
    await office.goto(`/people-data/guardians?unit=${unit}`);
    const search = office.getByRole("textbox", { name: "Cari nama wali" });
    await search.fill(child.guardian);
    await search.press("Enter");
    await office
      .getByRole("button", { name: new RegExp(child.guardian) })
      .first()
      .click();
  };
  await openGuardian();
  const card = office.locator('[data-slot="card"]').filter({ hasText: "Akses portal wali" });
  await card.getByRole("link", { name: "Catat persetujuan" }).click();
  await recordConsent(office, child.name, "Melihat data anak di portal wali");
  await openGuardian();
  await card.getByRole("button", { name: "Undang wali" }).click();
  const email = "guardian@example.test";
  await form.getByLabel("Email wali").fill(email);
  await form.getByRole("button", { name: "Kirim undangan" }).click();
  await expect(card).toContainText("Menunggu");
  await office.context().close();
  const { page, link } = await openMail(browser, "guardian", email, 360);
  await page.goto(link);
  await page.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
  await page.getByRole("button", { name: "Buka data anak" }).click();
  await pictures(page, "wali", "Matematika · Siang");
  await expect(page.getByText("Matematika · Pagi")).toHaveCount(0);
  await page.context().close();
});
