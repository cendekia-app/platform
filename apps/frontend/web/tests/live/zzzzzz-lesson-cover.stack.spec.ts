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
    await shot(page, "pengganti", width, name, true);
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

test("cover one group for today and refuse a second room booking", async ({ browser }) => {
  test.setTimeout(300_000);
  const unit = school().units[0];
  const office = await asRole(browser, "operator", { width: 360 });
  await prepare(office, unit);
  const query = `unit=${unit}&rombel=${school().classes["4B"]}`;
  await office.goto(`/curriculum/groups?${query}`);
  await button(office, "Bagi rombel").click();
  const form = dialog(office);
  await form.getByRole("textbox", { name: "Nama pembagian" }).fill("Pengayaan");
  for (const [i, name] of ["Merah", "Biru"].entries()) {
    await form.getByRole("textbox", { name: "Nama kelompok" }).nth(i).fill(name);
    await choose(office, "Mata pelajaran", "Matematika", i);
    await choose(office, "Guru", i ? "Yuni Wali Kelas" : "Tari Guru Mapel", i);
  }
  const [student, child] = [school().students["4B"]![1]!, school().students["4B"]![2]!] as const;
  await choose(office, `Kelompok ${student.name}`, "Merah");
  await choose(office, `Kelompok ${child.name}`, "Merah");
  await form.getByRole("button", { name: "Simpan pembagian" }).click();
  await expect(form).toHaveCount(0);
  await office.goto(`/curriculum/schedule?${query}`);
  await button(office, "Ubah jadwal").click();
  const today = new Intl.DateTimeFormat("id-ID", {
    weekday: "long",
    timeZone: "Asia/Jakarta",
  }).format(new Date());
  for (const group of ["Merah", "Biru"]) {
    await main(office)
      .getByRole("radio", { name: new RegExp(`Matematika · ${group}`) })
      .press("Space");
    for (const hour of group === "Merah" ? [3, 4, 6] : [3, 4, 8])
      await main(office)
        .getByRole("button", { name: new RegExp(`^${today} jam ke-${hour},`) })
        .click();
  }
  const room = (group: string, hour: number) =>
    main(office).getByRole("textbox", {
      name: new RegExp(`Jam ke-${hour} · Matematika · ${group}`),
    });
  await room("Merah", 3).fill("Lab");
  await room("Merah", 4).fill("Lab");
  await room("Biru", 4).fill("Lab");
  await button(office, "Simpan jadwal").click();
  await expect(
    main(office).getByRole("radiogroup").locator("xpath=ancestor::section[1]"),
  ).toHaveJSProperty("scrollLeft", 0);
  await pictures(office, "ruang-ditolak", "Ruangan sudah dipakai pada jam tersebut");
  await room("Biru", 4).fill("Aula");
  await button(office, "Simpan jadwal").click();
  await expect(office.getByText("Jadwal 4B disimpan")).toBeVisible();
  const board = office.waitForResponse(
    (r) => r.request().method() === "GET" && r.url().includes("/cover/"),
  );
  await main(office).getByRole("tab", { name: "Guru pengganti" }).click();
  await expect(office).toHaveURL(/tab=pengganti/);
  await expect(office).toHaveURL(/tanggal=\d{4}-\d{2}-\d{2}/);
  await office.reload();
  await expect(main(office).getByRole("tab", { name: "Guru pengganti" })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  const path = new URL((await board).url()).pathname;
  const edit = main(office)
    .getByRole("listitem")
    .filter({ hasText: "4B · Matematika · Merah" })
    .filter({ hasText: "Jam ke-3 sampai 4 · Tari Guru Mapel" })
    .getByRole("button", { name: "Atur pengajar" });
  await edit.click();
  await form.getByRole("textbox", { name: "Tugas untuk kelas" }).fill("Kerjakan latihan pecahan");
  await form.getByRole("button", { name: "Simpan perubahan" }).click();
  await expect(form).toHaveCount(0);
  await pictures(office, "kosong", "Belum ada pengajar");
  await edit.click();
  await choose(office, "Perubahan", "Guru pengganti");
  await choose(office, "Guru pengganti", "Wati Wali Kelas");
  await pictures(office, "pilih", "Tulis tugas saja. Jangan tulis alasan guru absen.");
  await form.getByRole("button", { name: "Simpan perubahan" }).click();
  await expect(form).toHaveCount(0);
  await pictures(office, "terisi", "Guru pengganti: Wati Wali Kelas");
  const swap = main(office)
    .getByRole("listitem")
    .filter({ hasText: "4B · Matematika · Biru" })
    .filter({ hasText: "Jam ke-8 · Yuni Wali Kelas" });
  await swap.getByRole("button", { name: "Atur pengajar" }).click();
  await choose(office, "Perubahan", "Tukar jam mengajar");
  await form.getByRole("button", { name: "Simpan perubahan" }).click();
  await expect(form.getByRole("alert")).toHaveText("Pilih pelajaran kedua");
  await pictures(office, "tukar-ditolak", "Perubahan");
  await choose(office, "Pelajaran kedua", "Jam ke-6 · 4B · Matematika · Merah · Tari Guru Mapel");
  await form.getByRole("button", { name: "Simpan perubahan" }).click();
  await expect(form).toHaveCount(0);
  await pictures(office, "tukar", "Tukar jam: Tari Guru Mapel");
  await expect(main(office).getByText("Tukar jam: Yuni Wali Kelas")).toBeVisible();
  await swap.getByRole("button", { name: "Batalkan pertukaran" }).click();
  await pictures(office, "batal", "Kembalikan kedua pelajaran ke guru semula?");
  await form.getByRole("button", { name: "Batalkan pertukaran" }).click();
  await expect(form).toHaveCount(0);
  await expect(main(office).getByText(/^Tukar jam:/)).toHaveCount(0);
  await pictures(office, "dipulihkan", "Jam ke-6 · Tari Guru Mapel");
  await swap.getByRole("button", { name: "Atur pengajar" }).click();
  await choose(office, "Perubahan", "Tukar jam mengajar");
  await choose(office, "Pelajaran kedua", "Jam ke-6 · 4B · Matematika · Merah · Tari Guru Mapel");
  await form.getByRole("button", { name: "Simpan perubahan" }).click();
  await expect(form).toHaveCount(0);
  await expect(main(office).getByText("Tukar jam: Yuni Wali Kelas")).toBeVisible();
  const teacher = await asRole(browser, "teacher", { width: 360 });
  const refused = await teacher.request.get(path, { headers: { "X-Unit-ID": unit } });
  expect(refused.status()).toBe(403);
  const journal = teacher.waitForResponse((r) => r.url().includes("/academic/journal?"));
  await teacher.goto(`/curriculum/journal?unit=${unit}`);
  await expect(
    main(teacher)
      .getByRole("heading", { name: /Jurnal/ })
      .first(),
  ).toBeVisible();
  expect((await journal).status()).toBe(200);
  await expect(
    main(teacher).getByRole("button", { name: /Isi jurnal 4B, Matematika · Biru/ }),
  ).toBeVisible();
  await expect(
    main(teacher).getByRole("button", { name: /Isi jurnal 4B, Matematika · Merah/ }),
  ).toHaveCount(0);
  await expect(main(teacher).getByText("Kerjakan latihan pecahan")).toHaveCount(0);
  const substitute = await asRole(browser, "homeroom_teacher", { width: 360 });
  await substitute.goto(`/curriculum/journal?unit=${unit}`);
  await pictures(substitute, "tugas", "Tugas: Kerjakan latihan pecahan");
  await main(substitute)
    .getByRole("button", { name: /Isi jurnal 4B, Matematika · Merah/ })
    .click();
  await expect(dialog(substitute).getByText("Tugas: Kerjakan latihan pecahan")).toBeVisible();
  await pictures(substitute, "lembar", "Materi");
  await dialog(substitute).getByRole("textbox", { name: "Materi" }).fill("Pecahan campuran");
  await dialog(substitute).getByRole("button", { name: "Simpan jurnal" }).click();
  await pictures(substitute, "jurnal", "Pecahan campuran");
  for (const page of [teacher, substitute]) await page.context().close();
  const pupil = await letStudentIn(browser, "second_student", student.name, 360);
  await pictures(pupil, "siswa", "Matematika · Merah · Lab · Guru pengganti");
  await expect(pupil.getByText("Matematika · Merah · Guru ditukar")).toBeVisible();
  await expect(pupil.getByText(/Matematika · Biru|Kerjakan latihan pecahan/)).toHaveCount(0);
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
  const email = "second_guardian@example.test";
  await form.getByLabel("Email wali").fill(email);
  await form.getByRole("button", { name: "Kirim undangan" }).click();
  await expect(card).toContainText("Menunggu");
  await office.context().close();
  const { page, link } = await openMail(browser, "second_guardian", email, 360);
  await page.goto(link);
  await page.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
  await page.getByRole("button", { name: "Buka data anak" }).click();
  await pictures(page, "wali", "Matematika · Merah · Lab · Guru pengganti");
  await expect(page.getByText("Matematika · Merah · Guru ditukar")).toBeVisible();
  await expect(page.getByText(/Matematika · Biru|Kerjakan latihan pecahan/)).toHaveCount(0);
  await page.context().close();
});
