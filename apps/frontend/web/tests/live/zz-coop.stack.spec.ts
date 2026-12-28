import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-012 of spec 0071: from the first saving and goods coming in to an order, a sale, an exchange, a correction and the
// division of last year's profit.
const journeys = [
  { width: 360, group: "VII Ibnu Sina", batik: "Batik kelas VII", guardian: "kop_guardian" },
  {
    width: 1280,
    group: "VIII Al Farabi",
    batik: "Batik kelas VIII",
    guardian: "kop_second_guardian",
  },
] as const;

const lastYear = new Date().getFullYear() - 1;
const main = (page: Page) => page.getByRole("main");
/** The form on top, or the question it asks. */
const dialog = (page: Page) => page.locator("[role=dialog],[role=alertdialog]").last();
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const tab = (page: Page, name: string | RegExp) =>
  main(page)
    .getByRole("tab", { name, exact: typeof name === "string" })
    .click();
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();
const fill = (page: Page, field: string, value: string) =>
  dialog(page).getByLabel(field, { exact: true }).fill(value);

/** Picks from a list that can be searched. */
async function find(page: Page, field: string, wanted: string) {
  await dialog(page).getByRole("button", { name: field }).click();
  await page.getByPlaceholder("Cari").last().fill(wanted);
  await page.getByRole("option", { name: wanted }).first().click();
}

/** Picks from a short list. */
async function choose(page: Page, field: string, wanted: string | RegExp) {
  await dialog(page).getByRole("combobox", { name: field }).press("Enter");
  await page.getByRole("option", { name: wanted }).press("Enter");
}

for (const { width, group, batik, guardian: role } of journeys) {
  test(`the cooperative sells ${batik} at ${width} px`, async ({ browser }) => {
    test.setTimeout(300_000);
    const { coop: unit, students, guardianPin } = school();
    const [child, friend] = students[group]!.map((one) => one.name) as [string, string];
    const shot = (page: Page, title: string, fullPage = false) =>
      shoot(page, "coop", width, title, fullPage);
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      await page.goto(`/coop/cooperative?unit=${unit}`);
      return page;
    };
    const status = async (page: Page, path: string) =>
      (await page.request.get(`/api/v1/coop${path}`, { headers: { "X-Unit-ID": unit } })).status();

    // The principal sets the usual savings and sees who runs the cooperative.
    const principal = await as("kop_principal");
    await button(principal, "Aturan").click();
    await expect(dialog(principal)).toContainText("Bambang Pengurus Koperasi");
    await fill(principal, "Simpanan wajib", "25000");
    await shot(principal, "01-aturan");
    await gallery(principal, width, "aturan-koperasi");
    await send(principal, "Simpan aturan");
    await expect(principal.getByText("Aturan tersimpan")).toBeVisible();

    // A pupil joins with the guardian's agreement, and two members pay for the month at once.
    const officer = await as("kop_officer");
    await tab(officer, "Anggota");
    await button(officer, "Tambah anggota").click();
    await find(officer, "Siapa yang mendaftar", child);
    await dialog(officer).getByRole("button", { name: "Tanggal wali menyetujui" }).click();
    await officer.locator("[data-date]:enabled").first().click();
    await shot(officer, "02-tambah-anggota");
    await send(officer, "Jadikan anggota");
    await expect(officer.getByText(new RegExp(`${child} menjadi anggota no\\.`))).toBeVisible();
    for (const member of [child, "Yuni Guru IPA"])
      await main(officer)
        .getByRole("listitem")
        .filter({ hasText: member })
        .getByRole("checkbox")
        .click();
    await officer
      .getByRole("toolbar", { name: "Aksi untuk baris terpilih" })
      .getByRole("button", { name: "Simpanan masuk" })
      .click();
    await expect(dialog(officer).getByLabel("Nominal untuk setiap orang")).toHaveValue("25.000");
    await shot(officer, "03-simpanan-masuk");
    await gallery(officer, width, "simpanan-masuk");
    await send(officer, "Simpan Rp 50.000");
    await expect(officer.getByText("Rp 50.000 tersimpan untuk 2 anggota")).toBeVisible();
    await shot(officer, "04-anggota", true);
    await gallery(officer, width, "anggota", true);

    // A uniform in two sizes comes in; the guardian orders one of each, and one is missing.
    await tab(officer, "Barang");
    await button(officer, "Tambah barang").click();
    await fill(officer, "Nama barang", batik);
    await dialog(officer).getByRole("radio", { name: "Seragam" }).click();
    await fill(officer, "Nama ukuran 1", "S");
    await dialog(officer).getByLabel("Harga S").fill("80000");
    await send(officer, "Tambah ukuran");
    await fill(officer, "Nama ukuran 2", "M");
    await dialog(officer).getByLabel("Harga M").fill("85000");
    await dialog(officer).getByLabel("Keterangan").fill("S untuk tinggi 150 cm, M untuk 160 cm");
    await shot(officer, "05-tambah-barang");
    await gallery(officer, width, "tambah-barang");
    await send(officer, "Simpan barang");
    await expect(button(officer, new RegExp(batik))).toBeVisible();
    const receive = async (size: string, pieces: string, cost: string) => {
      await button(officer, "Barang masuk").click();
      await find(officer, "Barang", `${batik} ${size}`);
      await dialog(officer).getByLabel(`Jumlah ${batik} ${size}`).fill(pieces);
      await dialog(officer).getByLabel(`Harga beli ${batik} ${size}`).fill(cost);
      await dialog(officer).getByLabel("Dibeli dari").fill("Konveksi Sejahtera");
    };
    await receive("S", "2", "100000");
    await shot(officer, "06-barang-masuk");
    await gallery(officer, width, "barang-masuk");
    await send(officer, "Simpan Rp 100.000");
    await expect(officer.getByText("Barang masuk tersimpan")).toBeVisible();

    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "Koperasi" });
    await expect(card).toContainText("Rp 25.000");
    await card.getByRole("button", { name: "Pesan barang" }).click();
    await expect(dialog(guardian)).toContainText("boleh dibeli di mana saja");
    for (const size of ["S", "M"])
      await dialog(guardian)
        .getByRole("group", { name: `${batik} ${size}`, exact: true })
        .getByRole("button", { name: "Tambah" })
        .click();
    await shot(guardian, "07-pesan-barang");
    await gallery(guardian, width, "pesan-barang");
    await send(guardian, "Pesan Rp 165.000");
    await expect(card.getByRole("button", { name: new RegExp(batik) }).first()).toContainText(
      "Dipesan",
    );

    await tab(officer, "Toko");
    await tab(officer, /Pesanan/);
    const wish = main(officer).getByRole("listitem").filter({ hasText: child });
    await expect(main(officer).getByText("Yang dipesan wali dan belum ada di rak")).toBeVisible();
    await shot(officer, "08-pesanan", true);
    await gallery(officer, width, "pesanan", true);
    await tab(officer, "Barang");
    await receive("M", "2", "110000");
    await send(officer, "Simpan Rp 110.000");
    await tab(officer, "Toko");
    await tab(officer, /Pesanan/);
    await wish.getByRole("button", { name: "Siap diambil" }).click();
    await expect(wish).toContainText("Siap diambil");
    await guardian.reload();
    await expect(card.getByRole("button", { name: new RegExp(batik) }).first()).toContainText(
      "Siap diambil",
    );

    // The order is handed over at the till. Then one size is exchanged for the other.
    await wish.getByRole("button", { name: "Serahkan" }).click();
    const order =
      width === 360
        ? dialog(officer)
        : main(officer).getByRole("region", { name: "Pesanan wali", exact: true });
    await expect(order).toContainText(child);
    await shot(officer, "09-serahkan");
    await gallery(officer, width, "toko");
    await order.getByRole("button", { name: "Jual Rp 165.000", exact: true }).click();
    await expect(officer.getByText("Penjualan tersimpan")).toBeVisible();
    await tab(officer, "Penjualan");
    await main(officer).getByRole("button", { name: "Kembalikan atau tukar" }).first().click();
    await choose(officer, "Barang yang dikembalikan", `${batik} M`);
    await dialog(officer).getByRole("radio", { name: "Tukar dengan ukuran lain" }).click();
    await choose(officer, "Ukuran pengganti", /^S/);
    await expect(dialog(officer)).toContainText("Pembeli menerima Rp 5.000.");
    await shot(officer, "10-tukar");
    await gallery(officer, width, "tukar");
    await send(officer, "Tukar");
    await expect(officer.getByText("Barang ditukar")).toBeVisible();
    await shot(officer, "11-penjualan", true);

    // Something is sold over the counter to a friend, who is no member.
    await tab(officer, "Jual");
    await button(officer, /^Tambah Buku tulis/).click();
    if (width === 360) await button(officer, /^Pesanan/).click();
    const cart =
      width === 360
        ? dialog(officer)
        : main(officer).getByRole("region", { name: "Pesanan", exact: true });
    await cart.getByRole("searchbox").fill(friend.slice(0, 5));
    await cart.getByRole("button", { name: new RegExp(friend) }).click();
    await shot(officer, "12-toko");
    await cart.getByRole("button", { name: "Jual Rp 6.000", exact: true }).click();
    await expect(cart.getByText(friend)).toHaveCount(0);

    // A wrong expense is reversed by the supervisor, and not by who wrote it.
    await tab(officer, "Kas");
    await button(officer, "Catat uang").click();
    await fill(officer, "Nominal", "15000");
    await fill(officer, "Untuk apa", "Listrik bulan ini");
    await shot(officer, "13-catat-uang");
    await gallery(officer, width, "catat-uang");
    await send(officer, "Simpan Rp 15.000");
    await main(officer)
      .getByRole("listitem")
      .filter({ hasText: "Listrik bulan ini" })
      .first()
      .getByRole("button", { name: "Minta koreksi" })
      .click();
    await fill(officer, "Apa yang salah", "Listrik dibayar sekolah");
    await send(officer, "Kirim permintaan");
    await expect(main(officer).getByText("Menunggu koreksi").first()).toBeVisible();
    await shot(officer, "14-kas", true);
    await gallery(officer, width, "kas", true);
    const supervisor = await as("kop_supervisor");
    await expect(main(supervisor).getByRole("tab", { name: "Toko" })).toHaveCount(0);
    await tab(supervisor, "Kas");
    await tab(supervisor, /Koreksi/);
    await button(supervisor, "Setujui").first().click();
    await send(supervisor, "Setujui");
    await expect(supervisor.getByText("Catatan dibatalkan")).toBeVisible();
    await shot(supervisor, "15-koreksi", true);

    // The profit of last year is prepared by the officer and given out by the supervisor, once.
    const openYear = async (page: Page) => {
      await tab(page, "Hasil usaha");
      await main(page).getByRole("combobox", { name: "Tahun" }).press("Enter");
      await page.getByRole("option", { name: String(lastYear) }).press("Enter");
      await expect(main(page).getByText(`Hasil usaha ${lastYear}`, { exact: true })).toBeVisible();
    };
    await openYear(officer);
    if (width === 360) {
      await button(officer, "Siapkan pembagian").click();
      for (const [part, percent] of [
        ["Dana cadangan", "25"],
        ["Jasa simpanan", "30"],
        ["Jasa belanja", "32,5"],
        ["Dana pengurus", "7,5"],
        ["Dana sosial", "5"],
      ] as const)
        await fill(officer, `Persen ${part}`, percent);
      await expect(dialog(officer)).toContainText("100%");
      await shot(officer, "16-siapkan-pembagian");
      await send(officer, "Hitung pembagian");
      await expect(main(officer)).toContainText("Menunggu persetujuan pengawas");
      await expect(button(officer, "Setujui")).toHaveCount(0);
      await openYear(supervisor);
      await shot(supervisor, "17-periksa-pembagian", true);
      await button(supervisor, "Setujui").click();
      await expect(dialog(supervisor)).toContainText("tidak bisa dibatalkan");
      await dialog(supervisor).getByRole("button", { name: "Tanggal rapat anggota" }).click();
      await supervisor.locator("[data-date]:enabled").first().click();
      await shot(supervisor, "18-setujui");
      await send(supervisor, "Setujui");
      await expect(main(supervisor)).toContainText("Sudah dibagikan");
    } else {
      await expect(main(officer)).toContainText("Sudah dibagikan");
      await expect(button(officer, "Ubah pembagian")).toHaveCount(0);
      await gallery(officer, width, "hasil-usaha", true);
      await button(officer, "Cetak").click();
      await expect(dialog(officer)).toContainText("Tanda tangan");
      await shot(officer, "19-cetak");
      await gallery(officer, width, "cetak-pembagian");
      await officer.keyboard.press("Escape");
    }
    await supervisor.context().close();

    // A member without a task finds their own savings and share, and nobody else's.
    const member = await as("kop_member");
    await expect(main(member)).toContainText("Bagian hasil usaha");
    // Last year's profit is 720,000 of sales, less 480,000 for the books and 15,000 for bags: 225,000. Of it 30% goes by
    // savings, half of them this member's, and 32.5% by purchases, all of them this member's: 33,750 and 73,125.
    await expect(main(member)).toContainText("Rp 106.875");
    await expect(main(member)).toContainText("Rp 506.875");
    await nobodyElse(member, "");
    await shot(member, "20-simpanan-saya", true);
    await gallery(member, width, "simpanan-saya", true);
    expect(await status(member, "/members")).toBe(403);
    await member.context().close();
    const office = await as("kop_operator");
    await expect(main(office)).toContainText("Anda belum menjadi anggota koperasi");
    expect(await status(office, "/cash")).toBe(403);
    await office.context().close();

    await guardian.reload();
    await expect(card).toContainText("Sudah diambil");
    await expect(card).toContainText("Barang dikembalikan");
    await nobodyElse(guardian, child);
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, "21-portal", true);
    await gallery(guardian, width, "portal-koperasi", true);
    expect([403, 404]).toContain(await status(guardian, "/members"));
    await guardian.context().close();
    await officer.context().close();
    await principal.context().close();
  });
}
