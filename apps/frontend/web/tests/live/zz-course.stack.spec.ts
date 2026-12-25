import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-009 of spec 0065: a course ends with a certificate, and Paket B with credits and the equivalency test. One tutor
// teaches both widths, so their sessions of today begin at different times just after midnight.
const journeys = [
  { width: 360, group: "Kelas 7", guardian: "lkp_guardian", student: "lkp_student", minute: 0 },
  {
    width: 1280,
    group: "Kelas 8",
    guardian: "lkp_second_guardian",
    student: "lkp_second_student",
    minute: 20,
  },
] as const;

const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();
const confirm = (page: Page, name: string) =>
  page.getByRole("alertdialog").getByRole("button", { name, exact: true }).click();
const region = (page: Page, name: string) => main(page).getByRole("region", { name });

async function find(page: Page, field: string, name: string) {
  await dialog(page).getByRole("button", { name: field, exact: true }).click();
  await page.getByPlaceholder("Cari").last().fill(name);
  await page.getByRole("option", { name: new RegExp(name) }).click();
}

async function pickToday(page: Page, field: string) {
  await dialog(page).getByRole("button", { name: field, exact: true }).click();
  const today = new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());
  await page.locator(`[data-date="${today}"]`).click();
}

/** The office makes a programme of two materials and opens a group for it that begins today. */
async function openGroup(
  office: Page,
  unit: string,
  of: {
    programme: string;
    kind: string;
    load?: string;
    materials: [string, string];
    group: string;
  },
  look: (page: Page, name: string) => Promise<void>,
) {
  await office.goto(`/course/programmes?unit=${unit}`);
  await button(office, "Buat program").first().click();
  await dialog(office).getByLabel("Nama program").fill(of.programme);
  await dialog(office).getByRole("combobox", { name: "Jenis" }).press("Enter");
  await office.getByRole("option", { name: of.kind }).press("Enter");
  if (of.load) await dialog(office).getByLabel("Beban belajar (SKK)").fill(of.load);
  await dialog(office).getByRole("textbox", { name: "Materi 1" }).fill(of.materials[0]);
  await dialog(office).getByRole("button", { name: "Tambah materi" }).click();
  await dialog(office).getByRole("textbox", { name: "Materi 2" }).fill(of.materials[1]);
  await look(office, "buat-program");
  await send(office, "Simpan program");
  await expect(button(office, new RegExp(of.programme))).toBeVisible();
  await look(office, "program");

  await office.goto(`/course/cohorts?unit=${unit}`);
  await button(office, "Buka kelompok").first().click();
  await find(office, "Program", of.programme);
  await dialog(office).getByLabel("Nama kelompok").fill(of.group);
  await pickToday(office, "Hari pertama");
  await look(office, "buka-kelompok");
  await send(office, "Buka kelompok");
  await expect(main(office).getByRole("heading", { name: of.group })).toBeVisible();
}

async function addLearner(office: Page, name: string) {
  await button(office, "Tambah peserta").first().click();
  await dialog(office).getByRole("searchbox", { name: "Peserta" }).fill(name);
  await dialog(office)
    .getByRole("button", { name: new RegExp(name) })
    .click();
  await send(office, "Tambah peserta");
  await expect(region(office, "Peserta").or(main(office))).toContainText(name);
  await expect(dialog(office)).toHaveCount(0);
}

async function plan(office: Page, minute: number, weeks: number, topic: string) {
  await button(office, "Jadwalkan sesi").click();
  await find(office, "Tutor", "Hendra");
  await pickToday(office, "Tanggal sesi pertama");
  await dialog(office)
    .getByLabel("Mulai pukul")
    .fill(
      [Math.floor(minute / 60), minute % 60].map((part) => String(part).padStart(2, "0")).join(":"),
    );
  await dialog(office).getByLabel("Lama (menit)").fill("10");
  await dialog(office).getByLabel("Berapa minggu").fill(String(weeks));
  await dialog(office).getByLabel("Topik").fill(topic);
  await dialog(office).getByLabel("Tempat").fill("Ruang praktik");
}

async function score(page: Page, name: string, scores: Record<string, string>) {
  await button(page, new RegExp(name)).click();
  await send(page, "Isi nilai");
  for (const [material, mark] of Object.entries(scores))
    await dialog(page).getByLabel(material).fill(mark);
}

for (const { width, group, guardian: guardianRole, student: studentRole, minute } of journeys) {
  test(`a learner of ${group} finishes a course and follows Paket B at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(300_000);
    const { course: unit, students, guardianPin } = school();
    const [child, friend] = [students[group]![0]!, students[group]![1]!];
    const course = `Menjahit Dasar ${width}`;
    const cohort = `Menjahit pagi ${width}`;
    const materials: [string, string] = ["Membuat pola", "Menjahit rok"];
    let step = 0;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "course", width, `${String(++step).padStart(2, "0")}-${name}`, fullPage);
    const look = async (page: Page, name: string, fullPage = false) => {
      await shot(page, name, fullPage);
      await gallery(page, width, name, fullPage);
    };
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };

    // The principal keeps the accreditation, and changes nothing else.
    const principal = await as("lkp_principal");
    await principal.goto(`/course/programmes?unit=${unit}`);
    if (width === 360) await expect(main(principal)).toContainText("Akreditasi belum dicatat");
    await shot(principal, "akreditasi");
    await expect(button(principal, "Buat program")).toHaveCount(0);
    await button(principal, "Catat akreditasi").click();
    await dialog(principal).getByLabel("Nomor akreditasi").fill(`BAN-PNF/${width}/2026`);
    await dialog(principal).getByRole("button", { name: "Berlaku sampai" }).click();
    await principal.locator("[data-date]:enabled").last().click();
    await send(principal, "Catat akreditasi");
    await expect(main(principal)).toContainText(`BAN-PNF/${width}/2026`);

    // The office opens a group; learners join, and a weekly session gets its tutor.
    const office = await as("lkp_operator");
    await office.goto(`/course/cohorts?unit=${unit}`);
    if (width === 360) await look(office, "belum-ada-kelompok");
    await openGroup(
      office,
      unit,
      { programme: course, kind: "Keterampilan", materials, group: cohort },
      look,
    );
    await look(office, "kelompok-kosong");
    await addLearner(office, child.name);
    await addLearner(office, friend.name);
    await plan(office, minute, 2, "Membuat pola rok");
    await look(office, "jadwalkan-sesi");
    await send(office, "Jadwalkan sesi");
    await expect(main(office)).toContainText("Perlu presensi");
    await look(office, "kelompok", true);

    // The same tutor cannot stand in two places.
    await plan(office, minute + 5, 1, "Bentrok");
    await send(office, "Jadwalkan sesi");
    await expect(dialog(office).getByRole("alert")).toContainText("Tutor sudah punya sesi lain");
    await shot(office, "tutor-bentrok");
    await send(office, "Batal");

    // The tutor marks everybody present and corrects one, then writes the scores.
    const tutor = await as("lkp_tutor");
    await tutor.goto(`/course/sessions?unit=${unit}`);
    const due = region(tutor, "Perlu presensi");
    await expect(due).toContainText(cohort);
    await look(tutor, "sesi", true);
    await due.getByRole("button", { name: new RegExp(cohort) }).click();
    await expect(dialog(tutor).getByRole("button", { name: "Simpan presensi" })).toBeDisabled();
    await send(tutor, "Semua hadir");
    await dialog(tutor)
      .getByRole("group", { name: friend.name })
      .getByRole("button", { name: "Tidak hadir" })
      .click();
    await look(tutor, "presensi");
    await send(tutor, "Simpan presensi");
    await expect(dialog(tutor)).toHaveCount(0);
    await expect(due.getByRole("button", { name: new RegExp(cohort) })).toHaveCount(0);
    await tutor.goto(`/course/cohorts?unit=${unit}`);
    await button(tutor, new RegExp(cohort)).click();
    await expect(button(tutor, "Tambah peserta")).toHaveCount(0);
    await score(tutor, child.name, { "Membuat pola": "88", "Menjahit rok": "69" });
    await look(tutor, "isi-nilai");
    await send(tutor, "Simpan nilai");
    await expect(dialog(tutor)).toContainText("69, belum lulus");
    await send(tutor, "Isi nilai");
    await dialog(tutor).getByLabel("Menjahit rok").fill("90");
    await send(tutor, "Simpan nilai");
    await expect(dialog(tutor)).toContainText("Siap sertifikat");
    await expect(dialog(tutor).getByRole("button", { name: "Terbitkan sertifikat" })).toHaveCount(
      0,
    );
    await tutor.goto(`/course/programmes?unit=${unit}`);
    await expect(main(tutor)).not.toContainText(course);

    // The office gives the certificate to the one who finished, not to the one who stayed away.
    await office.reload();
    await button(office, new RegExp(friend.name)).click();
    await expect(dialog(office)).toContainText("0 dari 1 sesi");
    await expect(dialog(office).getByRole("button", { name: "Terbitkan sertifikat" })).toHaveCount(
      0,
    );
    await dialog(office).press("Escape");
    await button(office, new RegExp(child.name)).click();
    await send(office, "Terbitkan sertifikat");
    await shot(office, "terbitkan");
    await confirm(office, "Terbitkan sertifikat");
    await expect(dialog(office)).toContainText("Sertifikat kompetensi kursus");
    await look(office, "peserta-bersertifikat");
    await send(office, "Lihat dan cetak");
    const paper = dialog(office).getByRole("article");
    await expect(paper).toContainText(child.name);
    await expect(paper).toContainText("Membuat pola");
    await expect(paper).toContainText(`BAN-PNF/${width}/2026`);
    await look(office, "sertifikat");
    if (width === 1280) {
      // One landscape page, as it leaves the printer.
      await office.evaluate(() => {
        window.print = () => undefined;
      });
      await send(office, "Cetak");
      const pdf = await office.pdf({ preferCSSPageSize: true });
      expect(pdf.toString("latin1").match(/\/Type\s*\/Page\b/g)).toHaveLength(1);
      await office.evaluate(() => window.dispatchEvent(new Event("afterprint")));
    }

    // The guardian and the learner read their own course.
    const { page: guardian, link } = await openMail(
      browser,
      guardianRole,
      `${guardianRole}@example.test`,
      width,
    );
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "Kursus dan kesetaraan" });
    await expect(card).toContainText("Bersertifikat", { timeout: 20_000 });
    await card.getByRole("button", { name: new RegExp(course) }).click();
    await expect(dialog(guardian)).toContainText("1 dari 1 sesi");
    await expect(dialog(guardian)).toContainText("Sertifikat kompetensi kursus");
    await look(guardian, "portal-kursus");
    await nobodyElse(guardian, child.name);

    // The principal takes back a certificate; the office gives another number.
    await principal.goto(`/course/cohorts?unit=${unit}`);
    await button(principal, new RegExp(cohort)).click();
    await button(principal, new RegExp(child.name)).click();
    await expect(dialog(principal).getByRole("button", { name: "Isi nilai" })).toHaveCount(0);
    await send(principal, "Batalkan sertifikat");
    await dialog(principal).getByLabel("Alasan").fill("Nama ibu kota salah tulis");
    await shot(principal, "batalkan-sertifikat");
    await send(principal, "Batalkan sertifikat");
    await expect(dialog(principal)).toContainText("Dibatalkan: Nama ibu kota salah tulis");
    await principal.context().close();
    await office.goto(`/course/cohorts?unit=${unit}`);
    await button(office, new RegExp(cohort)).click();
    await button(office, new RegExp(child.name)).click();
    await send(office, "Terbitkan sertifikat");
    await confirm(office, "Terbitkan sertifikat");
    await expect(dialog(office).getByRole("article")).toHaveCount(2);
    await dialog(office).press("Escape");

    // Paket B: the same learner, credits in place of a certificate.
    const paket = `Paket B ${width}`;
    await openGroup(
      office,
      unit,
      {
        programme: paket,
        kind: "Paket B, setara SMP",
        load: "115",
        materials: ["Matematika", "Bahasa Indonesia"],
        group: `Paket B malam ${width}`,
      },
      shot,
    );
    await expect(main(office)).toContainText("Hasil akhirnya dari uji kesetaraan");
    await addLearner(office, child.name);
    await plan(office, minute + 40, 1, "Bilangan bulat");
    await dialog(office).getByLabel("Lama (menit)").fill("15");
    await send(office, "Jadwalkan sesi");
    await expect(dialog(office)).toHaveCount(0);
    await tutor.goto(`/course/sessions?unit=${unit}`);
    await due.getByRole("button", { name: new RegExp(`Paket B malam ${width}`) }).click();
    await send(tutor, "Semua hadir");
    await send(tutor, "Simpan presensi");
    await expect(dialog(tutor)).toHaveCount(0);
    await tutor.goto(`/course/cohorts?unit=${unit}`);
    await button(tutor, new RegExp(`Paket B malam ${width}`)).click();
    await score(tutor, child.name, { Matematika: "80", "Bahasa Indonesia": "85" });
    await send(tutor, "Simpan nilai");
    await expect(dialog(tutor)).toContainText("Tuntas");
    await expect(dialog(tutor)).toContainText("0 dari 115 SKK (0,3 jam pelajaran)");
    await dialog(tutor).press("Escape");
    await look(tutor, "paket-b", true);
    await tutor.context().close();
    await office.reload();
    await button(office, new RegExp(child.name)).click();
    await expect(dialog(office)).toContainText("Tuntas");
    await expect(dialog(office).getByRole("button", { name: "Terbitkan sertifikat" })).toHaveCount(
      0,
    );

    // The learner's own account shows the same two programmes and nothing of the guardian's side.
    const invited = await office.request.post("/api/v1/auth/student-invitations", {
      headers: { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() },
      data: { studentId: child.studentId, email: `${studentRole}@example.test` },
    });
    expect(invited.status(), await invited.text()).toBe(201);
    await office.context().close();
    const own = await openMail(browser, studentRole, `${studentRole}@example.test`, width);
    await own.page.goto(own.link);
    await own.page.getByLabel("Tanggal lahir").pressSequentially("03022010");
    await own.page.getByRole("button", { name: "Buka data saya" }).click();
    const mine = own.page.getByRole("region", { name: "Kursus dan kesetaraan" });
    await expect(mine.getByRole("listitem")).toHaveCount(2, { timeout: 20_000 });
    await mine.getByRole("button", { name: new RegExp(paket) }).click();
    await expect(dialog(own.page)).toContainText(
      "Pendaftaran uji kesetaraan dilakukan di sekolah.",
    );
    await look(own.page, "siswa-paket-b");
    await dialog(own.page).press("Escape");
    await mine.scrollIntoViewIfNeeded();
    await look(own.page, "siswa", true);
    await nobodyElse(own.page, child.name);
    await own.page.context().close();
    await guardian.context().close();
  });
}
