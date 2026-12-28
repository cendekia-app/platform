import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-009 of spec 0064: a plan goes back to be talked over, is agreed to, reaches the class teacher and gets a successor.
const journeys = [
  { width: 360, group: "3 Anggrek", guardian: "ink_guardian" },
  { width: 1280, group: "3 Dahlia", guardian: "ink_second_guardian" },
] as const;
const strength = "Lancar berhitung sampai 1.000";
const aim = "Membaca satu paragraf tanpa bantuan";
const extraTime = "Tambah 15 menit saat ulangan";
const bigPrint = "Cetak soal dengan huruf besar";

const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();
const confirm = (page: Page, name: string) =>
  page.getByRole("alertdialog").getByRole("button", { name, exact: true }).click();

async function find(page: Page, field: string, name: string) {
  await dialog(page).getByRole("button", { name: field }).click();
  await page.getByPlaceholder("Cari").last().fill(name);
  await page.getByRole("option", { name: new RegExp(name) }).click();
}

async function choose(page: Page, within: string, name: string) {
  const row = dialog(page).getByRole("group", { name: within, exact: true });
  await row.getByRole("combobox", { name: "Yang disesuaikan" }).press("Enter");
  await page.getByRole("option", { name, exact: true }).press("Enter");
}

async function assessedToday(page: Page) {
  await dialog(page).getByRole("button", { name: "Tanggal penilaian" }).click();
  await page.locator("[data-date]:enabled").last().click();
}

for (const { width, group, guardian: role } of journeys) {
  test(`a pupil of ${group} gets a learning plan at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { inclusive: unit, students, guardianPin } = school();
    const child = students[group]![0]!.name;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "inclusive", width, name, fullPage);
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };
    const plans = async (page: Page) =>
      (
        await page.request.get("/api/v1/inclusive/pupils", { headers: { "X-Unit-ID": unit } })
      ).status();

    // The principal names the support teacher and opens no plan.
    const principal = await as("ink_principal");
    await principal.goto(`/inclusive/support-teachers?unit=${unit}`);
    await expect(main(principal)).toContainText("Belum ada guru pembimbing");
    await shot(principal, "01-belum-ada");
    await button(principal, "Tambah guru pembimbing").click();
    await find(principal, "Pegawai", "Mira");
    await send(principal, "Tambah guru pembimbing");
    await expect(main(principal).getByText("Mira Guru Pembimbing")).toBeVisible();
    await shot(principal, "02-guru-pembimbing");
    expect(await plans(principal)).toBe(403);

    // The support teacher writes a plan and shows it to the guardian.
    const support = await as("ink_support");
    await support.goto(`/inclusive/plans?unit=${unit}`);
    await button(support, "Buat rencana").click();
    await find(support, "Murid", child);
    await assessedToday(support);
    await dialog(support).getByLabel("Yang sudah bisa").fill(strength);
    await dialog(support).getByLabel("Yang menghambat").fill("Huruf kecil sulit terbaca");
    await dialog(support).getByLabel("Yang dibutuhkan").fill("Teks besar dan waktu lebih lama");
    await shot(support, "03-buat-rencana");
    await gallery(support, width, "buat-rencana");
    await send(support, "Lanjut");
    await dialog(support).getByLabel("Yang bisa dilakukan murid nanti").fill(aim);
    await dialog(support).getByLabel("Langkah").fill("Mulai dari satu kalimat");
    await dialog(support).getByLabel("Dinilai dari").fill("Berhasil tiga dari empat kali");
    await send(support, "Lanjut");
    await choose(support, "Cara membantu di kelas 1", "Waktu");
    await dialog(support).getByLabel("Yang dilakukan guru").fill(extraTime);
    await dialog(support).getByLabel("Yang dilakukan guru").scrollIntoViewIfNeeded();
    await shot(support, "04-buat-rencana-bantuan");
    await send(support, "Lanjut");
    await expect(dialog(support)).toContainText(extraTime);
    await shot(support, "04-buat-rencana-periksa");
    await gallery(support, width, "periksa-rencana");
    await send(support, "Simpan draf");
    await expect(dialog(support).getByRole("region", { name: "Rencana baru" })).toContainText(aim);
    await shot(support, "05-draf");
    await send(support, "Kirim ke wali");
    await shot(support, "06-kirim-ke-wali");
    await confirm(support, "Kirim ke wali");
    await expect(dialog(support)).toContainText("Menunggu persetujuan wali");
    await dialog(support).press("Escape");
    await expect(button(support, new RegExp(child))).toContainText("Menunggu wali");

    // Until the guardian agrees, the class teacher learns nothing.
    const teacher = await as("ink_teacher");
    await teacher.goto(`/inclusive/accommodations?unit=${unit}`);
    await expect(main(teacher).getByRole("heading", { name: child })).toHaveCount(0);
    await expect(main(teacher)).toContainText("Cara Membantu");

    // The guardian wants to talk first.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "Rencana belajar" });
    await expect(card).toContainText("Menunggu Anda");
    await card.getByRole("button", { name: new RegExp(aim) }).click();
    await expect(dialog(guardian)).toContainText(strength);
    await shot(guardian, "07-baca-rencana");
    await gallery(guardian, width, "baca-rencana");
    await send(guardian, "Bicarakan dulu");
    await guardian
      .getByRole("textbox", { name: "Yang ingin dibicarakan" })
      .fill("Boleh soalnya dicetak lebih besar?");
    await shot(guardian, "08-bicarakan-dulu");
    await guardian.getByRole("button", { name: "Kirim", exact: true }).click();
    await expect(card).toHaveCount(0);

    // The support teacher reads why, adds a way to help and sends it again.
    await support.reload();
    await expect(button(support, new RegExp(child))).toContainText("Wali ingin bicara");
    await button(support, new RegExp(child)).click();
    await expect(dialog(support)).toContainText("Boleh soalnya dicetak lebih besar?");
    await shot(support, "09-wali-ingin-bicara");
    await gallery(support, width, "wali-ingin-bicara");
    await send(support, "Ubah rencana");
    await send(support, "Lanjut");
    await send(support, "Lanjut");
    await dialog(support).getByRole("button", { name: "Tambah cara" }).click();
    await choose(support, "Cara membantu di kelas 2", "Soal dan tugas");
    await dialog(support).getByLabel("Yang dilakukan guru").last().fill(bigPrint);
    await send(support, "Lanjut");
    await send(support, "Simpan draf");
    await expect(dialog(support)).toContainText(bigPrint);
    await send(support, "Kirim ke wali");
    await confirm(support, "Kirim ke wali");
    await expect(dialog(support)).toContainText("Menunggu persetujuan wali");

    await guardian.reload();
    await card.getByRole("button", { name: new RegExp(aim) }).click();
    await send(guardian, "Setuju");
    await shot(guardian, "10-setuju");
    await confirm(guardian, "Setuju");
    await expect(dialog(guardian).getByRole("button", { name: "Setuju" })).toHaveCount(0);
    await dialog(guardian).press("Escape");
    await expect(card).toContainText("Dipakai");

    // The class teacher learns what to do and nothing of why. A plan stays closed.
    await teacher.reload();
    await expect(main(teacher).getByRole("heading", { name: child })).toBeVisible();
    await expect(main(teacher)).toContainText(extraTime);
    await expect(main(teacher)).toContainText(bigPrint);
    await expect(main(teacher)).not.toContainText(strength);
    await expect(main(teacher)).not.toContainText(aim);
    await shot(teacher, "11-cara-membantu", true);
    await gallery(teacher, width, "cara-membantu", true);
    expect(await plans(teacher)).toBe(403);
    await teacher.goto(`/inclusive/plans?unit=${unit}`);
    await expect(main(teacher)).toContainText("Kepala sekolah yang memilih guru pembimbing");
    await shot(teacher, "12-bukan-guru-pembimbing");
    await teacher.context().close();
    await principal.goto(`/inclusive/accommodations?unit=${unit}`);
    await expect(main(principal).getByRole("heading", { name: child })).toBeVisible();

    // Progress reaches the guardian, a mistake does not.
    await support.reload();
    await button(support, new RegExp(child)).click();
    const note = async (level: string, text: string) => {
      await dialog(support)
        .getByRole("button", { name: `Catat kemajuan: ${aim}` })
        .click();
      await dialog(support).getByRole("radio", { name: level, exact: true }).click();
      await dialog(support).getByLabel("Catatan").fill(text);
      if (level === "Tercapai sebagian") await shot(support, "13-catat-kemajuan");
      await send(support, "Catat kemajuan");
      await expect(dialog(support)).toContainText(text);
    };
    await note("Tercapai", "Salah murid ini");
    await dialog(support)
      .getByRole("button", { name: /Batalkan catatan/ })
      .click();
    await dialog(support).getByLabel("Alasan").fill("Salah murid");
    await send(support, "Batalkan catatan");
    await expect(dialog(support)).toContainText("Dibatalkan: Salah murid");
    await note("Tercapai sebagian", "Sudah membaca dua kalimat");
    await shot(support, "14-rencana-dipakai");
    await gallery(support, width, "rencana-dipakai");
    await guardian.reload();
    await card.getByRole("button", { name: new RegExp(aim) }).click();
    await expect(dialog(guardian)).toContainText("Sudah membaca dua kalimat");
    await expect(dialog(guardian)).not.toContainText("Salah murid");
    await shot(guardian, "15-kemajuan");
    await dialog(guardian).press("Escape");
    await nobodyElse(guardian, child);
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, "16-portal", true);
    await gallery(guardian, width, "portal-rencana", true);
    await guardian.context().close();

    // A new plan starts as a copy; the guardian agrees in a talk and the old plan ends.
    await send(support, "Buat rencana baru");
    await expect(dialog(support).getByLabel("Yang sudah bisa")).toHaveValue(strength);
    await assessedToday(support);
    await send(support, "Lanjut");
    await send(support, "Lanjut");
    await send(support, "Lanjut");
    await send(support, "Simpan draf");
    await send(support, "Kirim ke wali");
    await confirm(support, "Kirim ke wali");
    await send(support, "Catat jawaban wali");
    await expect(dialog(support)).toContainText("belum diverifikasi sekolah");
    await shot(support, "17-catat-jawaban");
    await gallery(support, width, "catat-jawaban");
    await send(support, "Simpan jawaban");
    await expect(dialog(support)).toContainText("Rencana sebelumnya");
    await expect(dialog(support)).toContainText("Diganti rencana baru");
    await shot(support, "18-rencana-sebelumnya");
    await dialog(support).press("Escape");
    await expect(button(support, new RegExp(child))).toContainText("Dipakai");
    await shot(support, "19-daftar");
    await gallery(support, width, "daftar-rencana");

    // The principal ends the task, and the plans close at once.
    await principal.goto(`/inclusive/support-teachers?unit=${unit}`);
    await button(principal, /Hentikan tugas/).click();
    await confirm(principal, "Hentikan tugas");
    await expect(main(principal)).toContainText("Belum ada guru pembimbing");
    expect(await plans(support)).toBe(403);
    await support.context().close();
    await principal.context().close();
  });
}
