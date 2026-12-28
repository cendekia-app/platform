import { expect, type Page, test } from "@playwright/test";

import { gallery, nobodyElse, openMail, shot as shoot } from "./family";
import { asRole, type Role, school } from "./stack";

// AC-012 of spec 0070: a guardian's transfer, purchases with and without a connection, a return, the guardian's limit, a
// correction and the payment to the stall.
const journeys = [
  { width: 360, group: "VII Khadijah", stall: "Kantin Bu Sari", guardian: "ktn_guardian" },
  { width: 1280, group: "VIII Aisyah", stall: "Koperasi Siswa", guardian: "ktn_second_guardian" },
] as const;

const main = (page: Page) => page.getByRole("main");
/** The form on top, or the question it asks. */
const dialog = (page: Page) => page.locator("[role=dialog],[role=alertdialog]").last();
const button = (page: Page, name: string | RegExp) => main(page).getByRole("button", { name });
const send = (page: Page, name: string) =>
  dialog(page).getByRole("button", { name, exact: true }).click();
const fill = (page: Page, field: string, value: string) =>
  dialog(page).getByLabel(field, { exact: true }).fill(value);

/** Adds somebody to a list of staff, unless they are on it. */
async function addStaff(page: Page, field: string, who: string) {
  if (
    await dialog(page)
      .getByRole("button", { name: `Hapus ${who}` })
      .isVisible()
  )
    return;
  await dialog(page).getByRole("button", { name: field }).click();
  await page.getByPlaceholder("Cari").last().fill(who);
  await page.getByRole("option", { name: who }).click();
}

/** A real canteen sells more than fits on a phone, so the rest of the menu comes through the API. */
async function longMenu(page: Page, unit: string, stall: string) {
  const answer = await page.request.get("/api/v1/canteen/stalls", {
    headers: { "X-Unit-ID": unit },
  });
  const { items } = (await answer.json()) as {
    items: { id: string; name: string; version: number; menu: object[] }[];
  };
  const { id, version, menu } = items.find(({ name: called }) => called === stall)!;
  const food = [
    ["Nasi goreng telur", 12_000],
    ["Mi goreng", 10_000],
    ["Bakso kuah", 12_000],
    ["Soto ayam", 13_000],
    ["Gorengan", 1500],
    ["Pisang cokelat keju", 4000],
    ["Susu kotak", 6000],
    ["Air mineral", 3000],
    ["Wedang jahe", 7000],
    ["Kerupuk", 2000],
  ].map(([called, price]) => ({ name: called, price, learning: false }));
  const tools = [
    ["Pulpen hitam", 4000],
    ["Penggaris 30 cm", 5000],
  ].map(([called, price]) => ({ name: called, price, learning: true }));
  const saved = await page.request.put(`/api/v1/canteen/stalls/${id}/menu`, {
    headers: { "X-Unit-ID": unit, "If-Match": `"${version}"` },
    data: { items: [...menu, ...food, ...tools] },
  });
  expect(saved.status(), await saved.text()).toBe(204);
}

for (const { width, group, stall, guardian: role } of journeys) {
  test(`pupils of ${group} use their pocket money at ${stall} at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(300_000);
    const { canteen: unit, students, guardianPin } = school();
    const [child, friend] = students[group]!.map((one) => one.name) as [string, string];
    const shot = (page: Page, title: string, fullPage = false) =>
      shoot(page, "canteen", width, title, fullPage);
    const as = async (person: Role) => {
      const page = await asRole(browser, person, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };
    const status = async (page: Page, path: string) =>
      (
        await page.request.get(`/api/v1/canteen${path}`, { headers: { "X-Unit-ID": unit } })
      ).status();

    // The treasurer sets the rules, opens a stall and records what a guardian sent to the bank account of the school.
    const treasurer = await as("ktn_treasurer");
    await treasurer.goto(`/canteen/pocket-money?unit=${unit}`);
    await button(treasurer, "Aturan").click();
    await dialog(treasurer).getByRole("radio", { name: "Batasi per hari" }).click();
    await fill(treasurer, "Paling banyak per hari", "20000");
    await addStaff(treasurer, "Petugas uang saku", "Nurul Petugas Uang Saku");
    await shot(treasurer, "01-aturan");
    await gallery(treasurer, width, "aturan");
    await send(treasurer, "Simpan aturan");
    await expect(treasurer.getByText("Aturan tersimpan")).toBeVisible();

    await treasurer.goto(`/canteen/stalls?unit=${unit}`);
    await button(treasurer, "Tambah stan").click();
    await fill(treasurer, "Nama stan", stall);
    await addStaff(treasurer, "Kasir", "Sari Penjaga Kantin");
    await shot(treasurer, "02-tambah-stan");
    await send(treasurer, "Simpan stan");
    await expect(button(treasurer, new RegExp(stall))).toBeVisible();

    await treasurer.goto(`/canteen/pocket-money?unit=${unit}`);
    await button(treasurer, new RegExp(child)).click();
    await send(treasurer, "Uang masuk");
    await dialog(treasurer).getByRole("radio", { name: "Rekening sekolah" }).click();
    await fill(treasurer, "Nominal", "100000");
    await dialog(treasurer).getByLabel("Catatan").fill("Transfer dari wali");
    await shot(treasurer, "03-transfer-wali");
    await send(treasurer, "Simpan Rp 100.000");
    await expect(dialog(treasurer)).toContainText("Transfer dari wali");
    await shot(treasurer, "04-uang-saku-murid");
    await treasurer.context().close();

    // The keeper writes down the cash of two pupils at once, and one record too many.
    const keeper = await as("ktn_keeper");
    await keeper.goto(`/canteen/pocket-money?unit=${unit}`);
    for (const pupil of [child, friend])
      await main(keeper)
        .getByRole("listitem")
        .filter({ hasText: pupil })
        .getByRole("checkbox")
        .click();
    await shot(keeper, "05-pilih-murid");
    await gallery(keeper, width, "pilih-murid");
    await keeper
      .getByRole("toolbar", { name: "Aksi untuk baris terpilih" })
      .getByRole("button", { name: "Uang masuk" })
      .click();
    await fill(keeper, "Nominal untuk setiap murid", "50000");
    await shot(keeper, "06-uang-masuk-bersama");
    await gallery(keeper, width, "uang-masuk-bersama");
    await send(keeper, "Simpan Rp 100.000");
    await expect(keeper.getByText("Rp 100.000 tersimpan untuk 2 murid")).toBeVisible();
    await button(keeper, new RegExp(friend)).click();
    await send(keeper, "Uang masuk");
    await fill(keeper, "Nominal", "10000");
    await send(keeper, "Simpan Rp 10.000");
    await expect(dialog(keeper).getByRole("listitem").first()).toContainText("+Rp 10.000");
    await dialog(keeper).getByRole("button", { name: "Minta koreksi" }).first().click();
    await fill(keeper, "Apa yang salah", "Uangnya milik murid lain");
    await shot(keeper, "07-minta-koreksi");
    await send(keeper, "Kirim permintaan");
    await expect(dialog(keeper)).toContainText("Menunggu koreksi");
    expect(await status(keeper, "/months/2026-12")).toBe(403);

    // The cashier fills the menu and sells. What is for learning does not count for the limit of the day.
    const cashier = await as("ktn_cashier");
    await cashier.goto(`/canteen/till?unit=${unit}`);
    const counter = main(cashier).getByRole("combobox", { name: "Stan" });
    /** The till opens at the first stall of the cashier. */
    const stand = async () => {
      await expect(button(cashier, "Ubah menu").first()).toBeVisible();
      if (!(await counter.isVisible())) return;
      await counter.press("Enter");
      await cashier.getByRole("option", { name: stall }).press("Enter");
    };
    await stand();
    await expect(main(cashier).getByText("Menu masih kosong")).toBeVisible();
    await button(cashier, "Ubah menu").first().click();
    const menu = [
      { item: "Roti isi", price: "5000" },
      { item: "Es teh", price: "3000" },
      { item: "Buku tulis", price: "8000", learning: true },
    ];
    for (const [i, { item, price, learning }] of menu.entries()) {
      const rows = dialog(cashier).getByRole("listitem");
      if ((await rows.count()) <= i) await send(cashier, "Tambah barang");
      const row = rows.nth(i);
      await row.getByLabel("Nama barang").fill(item);
      await row.getByLabel(`Harga ${item}`).fill(price);
      if (learning) await row.getByRole("checkbox").click();
    }
    await shot(cashier, "08-menu");
    await gallery(cashier, width, "menu");
    await send(cashier, "Simpan menu");
    await expect(button(cashier, "Tambah Roti isi, Rp 5.000")).toBeVisible();
    await longMenu(cashier, unit, stall);
    await cashier.reload();
    await stand();
    const pick = (item: string) => button(cashier, new RegExp(`^Tambah ${item}`)).click();
    // The order stands beside the menu, or opens from the bar under it on a phone.
    const order =
      width === 360 ? dialog(cashier) : main(cashier).getByRole("region", { name: "Pesanan" });
    const serve = async (pupil: string) => {
      if (width === 360) await button(cashier, /^Pesanan/).click();
      await order.getByRole("searchbox").fill(pupil.slice(0, 5));
      await order.getByRole("button", { name: new RegExp(pupil) }).click();
    };
    const sell = (amount: string) =>
      order.getByRole("button", { name: `Jual Rp ${amount}`, exact: true }).click();
    const receipt = main(cashier).getByRole("status");
    await pick("Roti isi");
    await pick("Roti isi");
    await pick("Buku tulis");
    await shot(cashier, "09-menu-kasir");
    await serve(child);
    await shot(cashier, "09-pesanan");
    await gallery(cashier, width, "kasir");
    await sell("18.000");
    await expect(receipt).toContainText("Masih bisa jajan Rp 10.000 hari ini");
    await expect(receipt).toBeInViewport();
    await shot(cashier, "10-terjual");

    // Too much for today is refused, and the cart stays. A purchase of today is taken back.
    for (let i = 0; i < 3; i++) await pick("Roti isi");
    await serve(child);
    await sell("15.000");
    await expect(order.getByRole("alert")).toContainText("Batas jajan");
    await shot(cashier, "11-ditolak", true);
    await cashier.reload();
    await stand();
    await pick("Es teh");
    await serve(child);
    await sell("3.000");
    await expect(receipt).toContainText("Rp 3.000");
    await main(cashier).getByRole("tab", { name: "Penjualan" }).click();
    await main(cashier).getByRole("button", { name: "Kembalikan uang" }).first().click();
    await shot(cashier, "12-kembalikan");
    await send(cashier, "Kembalikan uang");
    await expect(main(cashier).getByText("Belanja dikembalikan").first()).toBeVisible();
    await main(cashier).getByRole("tab", { name: "Jual", exact: true }).click();

    // Without a connection the pupil still eats: the purchase waits on the device and is recorded afterwards.
    await cashier.context().setOffline(true);
    await expect(main(cashier).getByText("Tidak ada internet.")).toBeVisible();
    for (let i = 0; i < 3; i++) await pick("Roti isi");
    await serve(child);
    await shot(cashier, "13-tanpa-internet", true);
    await gallery(cashier, width, "tanpa-internet");
    await sell("15.000");
    await expect(receipt).toContainText("Tersimpan di perangkat ini");
    await expect(main(cashier).getByText("1 pembelian belum terkirim.")).toBeVisible();
    await shot(cashier, "14-belum-terkirim");
    await cashier.context().setOffline(false);
    await expect(main(cashier).getByText("1 pembelian belum terkirim.")).toHaveCount(0, {
      timeout: 40_000,
    });

    // The Wi-Fi stays while the internet behind it is gone: the till outlives the refresh of the menu bar.
    if (width === 360) {
      await cashier.route("**/api/**", (route) => route.abort());
      await pick("Es teh");
      await serve(friend);
      await sell("3.000");
      await expect(receipt).toContainText("Tersimpan di perangkat ini");
      await cashier.waitForTimeout(50_000);
      await expect(main(cashier).getByText("1 pembelian belum terkirim.")).toBeVisible();
      await cashier.unroute("**/api/**");
      await expect(main(cashier).getByText("1 pembelian belum terkirim.")).toHaveCount(0, {
        timeout: 40_000,
      });
    }
    await main(cashier).getByRole("tab", { name: "Penjualan" }).click();
    await expect(main(cashier).getByText("Terkirim belakangan").first()).toBeVisible();
    await shot(cashier, "15-penjualan", true);
    await gallery(cashier, width, "penjualan");
    expect(await status(cashier, "/pupils")).toBe(403);
    await cashier.context().close();

    // The guardian reads what the child has and bought, and sets a lower limit.
    const { page: guardian, link } = await openMail(browser, role, `${role}@example.test`, width);
    await guardian.goto(link);
    await guardian.getByLabel("PIN 6 angka dari loket sekolah").fill(guardianPin);
    await guardian.getByRole("button", { name: "Buka data anak" }).click();
    const card = guardian.getByRole("region", { name: "Uang saku" });
    await expect(card).toContainText("Rp 117.000");
    await expect(card).toContainText("Terkirim belakangan");
    await card.getByRole("button", { name: "Atur batas jajan" }).click();
    await dialog(guardian).getByRole("radio", { name: "Batasi per hari" }).click();
    await fill(guardian, "Paling banyak per hari", "10000");
    await shot(guardian, "16-batas-wali");
    await gallery(guardian, width, "batas-wali");
    await send(guardian, "Simpan batas");
    await expect(card).toContainText("Rp 10.000");
    await nobodyElse(guardian, child);
    await card.scrollIntoViewIfNeeded();
    await shot(guardian, "17-portal", true);
    await gallery(guardian, width, "portal-uang-saku", true);
    expect([403, 404]).toContain(await status(guardian, "/pupils"));
    await guardian.context().close();

    // The principal decides about the record that was wrong, and reads the month.
    const principal = await as("ktn_principal");
    await principal.goto(`/canteen/pocket-money?unit=${unit}`);
    await main(principal)
      .getByRole("tab", { name: /Koreksi/ })
      .click();
    await expect(main(principal)).toContainText("Uangnya milik murid lain");
    await shot(principal, "18-koreksi");
    await gallery(principal, width, "koreksi");
    await button(principal, "Setujui").first().click();
    await send(principal, "Setujui");
    await expect(principal.getByText("Catatan dibatalkan")).toBeVisible();

    await keeper.reload();
    await button(keeper, new RegExp(friend)).click();
    await expect(dialog(keeper)).toContainText("Sudah dibatalkan");
    await expect(dialog(keeper).getByRole("region", { name: "Saldo" })).toContainText(
      width === 360 ? "Rp 47.000" : "Rp 50.000",
    );
    await shot(keeper, "19-sudah-dibatalkan");
    await keeper.context().close();

    // The treasurer pays the stall what it sold.
    const payer = await as("ktn_treasurer");
    await payer.goto(`/canteen/stalls?unit=${unit}`);
    await button(payer, new RegExp(stall)).click();
    await expect(dialog(payer)).toContainText(width === 360 ? "Rp 36.000" : "Rp 33.000");
    await shot(payer, "20-stan");
    await gallery(payer, width, "stan");
    await send(payer, "Bayar stan");
    await dialog(payer).getByRole("radio", { name: "Rekening sekolah" }).click();
    await shot(payer, "21-bayar-stan");
    await send(payer, "Simpan pembayaran");
    await expect(dialog(payer).getByRole("button", { name: "Bayar stan" })).toHaveCount(0);
    await payer.goto(`/canteen/pocket-money?unit=${unit}`);
    await shot(payer, "22-uang-saku", true);
    await gallery(payer, width, "uang-saku", true);
    await main(payer).getByRole("tab", { name: "Uang petugas" }).click();
    await shot(payer, "23-uang-petugas", true);
    await payer.context().close();

    await principal.goto(`/canteen/report?unit=${unit}`);
    await expect(main(principal).getByText(stall)).toBeVisible();
    await expect(main(principal)).toContainText("terkirim setelah internet kembali");
    await nobodyElse(principal, "");
    await shot(principal, "24-laporan", true);
    await gallery(principal, width, "laporan-uang-saku", true);
    await principal.context().close();

    // The office opens stalls, and reads nobody's money.
    const office = await as("ktn_operator");
    expect(await status(office, "/pupils")).toBe(403);
    expect(await status(office, "/corrections")).toBe(403);
    await office.context().close();
  });
}
