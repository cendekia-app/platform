import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-010 of spec 0063: from a bed to a leave with a named person, the return, a trip to a clinic and the health post.
const journeys = [
  { width: 360, group: "Wustha 1", dormitory: "Asrama Khadijah", guardian: "psn_guardian" },
  { width: 1280, group: "Wustha 2", dormitory: "Asrama Aisyah", guardian: "psn_second_guardian" },
] as const;
const allergy = "Alergi amoksisilin";
const companion = "Bagus Santoso";

const main = (page: Page) => page.getByRole("main");
const dialog = (page: Page) => page.getByRole("dialog");
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();

/** Picks from a list that can be searched. */
async function find(page: Page, field: string, name: string) {
  await dialog(page).getByRole("button", { name: field }).click();
  await page.getByPlaceholder("Cari").last().fill(name);
  await page.getByRole("option", { name: new RegExp(name) }).click();
}

/** Picks from a short list. */
async function choose(page: Page, field: string, name: string) {
  await dialog(page).getByRole("combobox", { name: field }).press("Enter");
  await page.getByRole("option", { name, exact: true }).press("Enter");
}

for (const { width, group, dormitory, guardian: role } of journeys) {
  test(`pupils of ${group} live in ${dormitory} at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const { pesantren: unit, students, guardianPin } = school();
    const child = students[group]![0]!.name;
    const friend = students[group]![1]!.name;
    const shot = (page: Page, name: string, fullPage = false) =>
      shoot(page, "boarding", width, name, fullPage);
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };
    const health = (page: Page) =>
      page.request.get("/api/v1/boarding/health/visits", { headers: { "X-Unit-ID": unit } });

    // The office builds the dormitory and gives two pupils the beds of the first room.
    const office = await as("psn_operator");
    await office.goto(`/boarding/dormitories?unit=${unit}`);
    await button(office, "Tambah asrama").click();
    await dialog(office).getByLabel("Nama asrama").fill(dormitory);
    await dialog(office).getByRole("radio", { name: "Putri" }).click();
    await find(office, "Pengasuh", "Halimah");
    await dialog(office).getByRole("button", { name: "Lanjut" }).click();
    await dialog(office).getByLabel("Nama kamar 1").fill("Kamar Mawar");
    await dialog(office).getByRole("textbox", { name: "Tempat tidur di kamar 1" }).fill("2");
    await dialog(office).getByRole("button", { name: "Tambah kamar" }).click();
    await dialog(office).getByLabel("Nama kamar 2").fill("Kamar Melati");
    await shot(office, "01-tambah-asrama");
    await gallery(office, width, "tambah-asrama");
    await dialog(office).getByRole("button", { name: "Lanjut" }).click();
    await send(office, "Tambah asrama");
    const home = main(office).getByRole("region", { name: dormitory });
    const room = home.getByRole("region", { name: "Kamar Mawar" });
    for (const name of [child, friend]) {
      await room.getByRole("button", { name: /Tambah penghuni/ }).click();
      await choose(office, "Kelas", group);
      await find(office, "Murid", name);
      if (name === friend) await shot(office, "02-tambah-penghuni");
      await send(office, "Tambah penghuni");
      await expect(room.getByRole("button", { name })).toBeVisible();
    }
    await expect(room).toContainText("2 dari 2 terisi");
    await expect(room.getByRole("button", { name: /Tambah penghuni/ })).toHaveCount(0);
    await shot(office, "03-kamar", true);
    await gallery(office, width, "kamar", true);
    expect((await health(office)).status()).toBe(403);
    await office.context().close();

    // The principal names who keeps the health post and opens no record.
    const principal = await as("psn_principal");
    await principal.goto(`/boarding/health-keepers?unit=${unit}`);
    await button(principal, "Tambah petugas").click();
    await find(principal, "Pegawai", "Asma");
    await send(principal, "Tambah petugas");
    await expect(main(principal).getByText("Asma Petugas Kesehatan")).toBeVisible();
    await shot(principal, "04-petugas");
    expect((await health(principal)).status()).toBe(403);

    // The guardian asks for the child to go home with somebody else.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const stay = guardian.getByRole("region", { name: "Asrama", exact: true });
    await expect(stay).toContainText(`${dormitory}, Kamar Mawar`);
    await expect(guardian.getByRole("region", { name: "Pos kesehatan" })).toHaveCount(0);
    await stay.getByRole("button", { name: "Ajukan izin" }).click();
    await choose(guardian, "Keperluan", "Pulang ke rumah");
    await dialog(guardian).getByRole("radio", { name: "Orang lain" }).click();
    await dialog(guardian).getByLabel("Nama penjemput").fill(companion);
    await choose(guardian, "Hubungan dengan anak", "Kerabat");
    await dialog(guardian).getByRole("button", { name: "Tanggal kembali" }).click();
    await guardian.getByRole("button", { name: "Bulan berikutnya" }).click();
    await guardian.locator("[data-date]:enabled").last().click();
    await dialog(guardian).getByLabel("Alasan").fill("Acara keluarga di rumah");
    await shot(guardian, "05-ajukan-izin", true);
    await gallery(guardian, width, "ajukan-izin");
    await send(guardian, "Ajukan izin");
    await expect(stay).toContainText("Menunggu");

    // The caretaker approves, compares the identity card, and records that the child goes and comes back.
    const caretaker = await as("psn_caretaker");
    await caretaker.goto(`/boarding/leave?unit=${unit}`);
    await main(caretaker)
      .getByRole("region", { name: "Menunggu keputusan" })
      .getByRole("button", { name: new RegExp(child) })
      .click();
    await expect(dialog(caretaker)).toContainText(`Pergi bersama ${companion} (Kerabat)`);
    await shot(caretaker, "06-putuskan");
    await send(caretaker, "Setujui");
    await main(caretaker)
      .getByRole("region", { name: "Boleh pergi" })
      .getByRole("button", { name: new RegExp(child) })
      .click();
    const go = dialog(caretaker).getByRole("button", { name: "Catat pergi" });
    await expect(go).toBeDisabled();
    await dialog(caretaker).getByLabel(`Kartu identitas ${companion} sudah dicocokkan`).click();
    await shot(caretaker, "07-catat-pergi");
    await gallery(caretaker, width, "catat-pergi");
    await go.click();
    const outside = main(caretaker).getByRole("region", { name: "Sedang di luar" });
    await expect(outside).toContainText(child);

    // The friend must see a doctor now: staff take them at once.
    await button(caretaker, "Buat izin").click();
    await find(caretaker, "Murid", friend);
    await choose(caretaker, "Keperluan", "Berobat");
    await dialog(caretaker).getByRole("radio", { name: "Diantar pegawai" }).click();
    await dialog(caretaker).getByLabel("Jam kembali").fill("23:59");
    await dialog(caretaker).getByLabel("Alasan").fill("Diperiksa di Puskesmas");
    await shot(caretaker, "08-berobat", true);
    await gallery(caretaker, width, "berobat");
    await send(caretaker, "Catat pergi");
    await expect(outside).toContainText(friend);
    await shot(caretaker, "09-izin", true);
    await gallery(caretaker, width, "izin", true);
    await caretaker.goto(`/boarding/dormitories?unit=${unit}`);
    await expect(button(caretaker, new RegExp(child))).toContainText("Di luar");
    await expect(button(caretaker, "Tambah asrama")).toHaveCount(0);
    await shot(caretaker, "10-penghuni-di-luar", true);
    await caretaker.goto(`/boarding/leave?unit=${unit}`);
    for (const name of [child, friend]) {
      await outside.getByRole("button", { name: new RegExp(name) }).click();
      await send(caretaker, "Catat kembali");
      await expect(dialog(caretaker)).toHaveCount(0);
    }
    await expect(main(caretaker).getByRole("region", { name: /Selesai/ })).toContainText(child);
    expect((await health(caretaker)).status()).toBe(403);
    await caretaker.goto(`/boarding/health?unit=${unit}`);
    await expect(main(caretaker)).toContainText("Kepala sekolah yang memilih petugas");
    await shot(caretaker, "11-bukan-petugas");
    await caretaker.context().close();

    // The keeper notes an allergy, reads it before the next visit, and takes back a mistake.
    const keeper = await as("psn_keeper");
    await keeper.goto(`/boarding/health?unit=${unit}`);
    const visit = async (complaint: string, care: string) => {
      await dialog(keeper).getByLabel("Keluhan").fill(complaint);
      await dialog(keeper).getByLabel("Penanganan").fill(care);
    };
    await button(keeper, "Catat kunjungan").click();
    await find(keeper, "Murid", child);
    await visit("Salah catat", "Tidak ada");
    await send(keeper, "Catat kunjungan");
    await button(keeper, new RegExp(child)).click();
    await send(keeper, "Ubah catatan");
    await dialog(keeper).getByLabel("Alergi dan penyakit").fill(allergy);
    await send(keeper, "Ubah catatan");
    await expect(dialog(keeper).getByText(allergy)).toBeVisible();
    await dialog(keeper)
      .getByRole("button", { name: /Batalkan catatan/ })
      .click();
    await dialog(keeper).getByLabel("Alasan").fill("Salah murid");
    await send(keeper, "Batalkan catatan");
    await expect(dialog(keeper)).toContainText("Dibatalkan: Salah murid");
    await send(keeper, "Catat kunjungan");
    await expect(dialog(keeper).getByText(allergy)).toBeVisible();
    await visit("Demam sejak pagi", "Diukur suhunya, diminta beristirahat");
    await dialog(keeper).getByLabel("Obat").fill("Parasetamol 1 tablet");
    await dialog(keeper).getByRole("radio", { name: "Istirahat" }).click();
    await shot(keeper, "12-kunjungan", true);
    await gallery(keeper, width, "kunjungan");
    // Another dormitory's pupil may rest today too: this visit adds exactly one.
    const behind = await keeper.locator("main").innerText();
    const resting = /Istirahat hari ini: (\d+)/.exec(behind)?.[1] ?? 0;
    await send(keeper, "Catat kunjungan");
    await expect(main(keeper)).toContainText(
      new RegExp(`Istirahat hari ini: ${Number(resting) + 1}(?!\\d)`),
    );
    await shot(keeper, "13-pos-kesehatan");
    await gallery(keeper, width, "pos-kesehatan");
    await button(keeper, new RegExp(child)).first().click();
    await expect(dialog(keeper)).toContainText("Parasetamol 1 tablet");
    await shot(keeper, "14-kesehatan-murid");
    await gallery(keeper, width, "kesehatan-murid");

    // The guardian reads the return and the visit, neither the note nor the mistake.
    await guardian.reload();
    await expect(stay).toContainText("Sudah kembali");
    const post = guardian.getByRole("region", { name: "Pos kesehatan" });
    await expect(post).toContainText("Demam sejak pagi");
    await expect(post).not.toContainText("Salah catat");
    await expect(main(guardian)).not.toContainText(allergy);
    await nobodyElse(guardian, child);
    await stay.scrollIntoViewIfNeeded();
    await shot(guardian, "15-portal", true);
    await gallery(guardian, width, "portal-asrama", true);
    await stay.getByRole("button", { name: /Pulang ke rumah/ }).click();
    await expect(dialog(guardian)).toContainText(`Pergi bersama ${companion}`);
    await shot(guardian, "16-izin-anak");
    await guardian.context().close();

    // The principal ends the task, and the records close at once.
    await button(principal, /Hentikan tugas/).click();
    await shot(principal, "17-hentikan-tugas");
    await principal
      .getByRole("alertdialog")
      .getByRole("button", { name: "Hentikan tugas" })
      .click();
    await expect(main(principal)).toContainText("Belum ada petugas");
    expect((await health(keeper)).status()).toBe(403);
    await keeper.context().close();
    await principal.context().close();
  });
}
