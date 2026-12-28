import { expect, type Page, test } from "@playwright/test";

import { gallery, shot } from "./family";
import { asRole, type Role, school } from "./stack";

const main = (p: Page) => p.getByRole("main");
const dialog = (p: Page) => p.locator("[role=dialog]:visible,[role=alertdialog]:visible").last();
const submit = (p: Page, name: string) =>
  dialog(p).getByRole("button", { name, exact: true }).click();
const click = (p: Page, name: string) => main(p).getByRole("button", { name, exact: true }).click();
const fill = (p: Page, name: string, value: string) =>
  dialog(p)
    .locator('input[name="' + name + '"]')
    .fill(value);
async function pick(page: Page, name: string, item?: string) {
  await dialog(page).getByRole("button", { name }).click();
  const list = page.getByRole("option");
  await (item ? list.filter({ hasText: item }) : list.first()).click();
}

async function pictures(p: Page, name: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  const viewport = p.viewportSize();
  if (!dir || !viewport) return;
  await gallery(p, 1280, name, true);
  const width = 360;
  async function phone(dark: boolean) {
    await p.evaluate((on) => document.documentElement.classList.toggle("dark", on), dark);
    await p.setViewportSize({ width, height: 800 });
    await p.evaluate(() => document.fonts.ready.then(() => true));
    await p.waitForTimeout(200);
    await p.screenshot({
      path: dir + "/" + name + "-" + width + "-" + (dark ? "dark" : "light") + ".png",
      animations: "disabled",
      fullPage: true,
    });
    expect(
      await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
  }
  await phone(false);
  await phone(true);
  await p.evaluate(() => document.documentElement.classList.remove("dark"));
  await p.setViewportSize(viewport);
}

async function failure(page: Page, unit: string, path: string) {
  const route = "**/api/v1/procurement/" + path + "*";
  await page.route(route, (request) => request.abort("failed"));
  await page.goto("/procurement/" + path + "?unit=" + unit);
  const retry = main(page).getByRole("button", { name: "Muat ulang", exact: true });
  await expect(retry).toBeVisible({ timeout: 30000 });
  await pictures(page, path + "-error");
  await page.unroute(route);
  await retry.click();
}

// Specs 0080 and 0081. One unit, a separate item and document trail at each width.
for (const width of [360, 1280]) {
  test("the school buys, labels and lends a projector at " + width + " px", async ({ browser }) => {
    test.setTimeout(420000);
    const unit = school().canteen;
    const requests = "/procurement/requests?unit=" + unit;
    const goods = "/procurement/goods?unit=" + unit;
    const item = "Proyektor ruang " + width;
    const code = "PR-" + width;
    const open = async (role: Role) => {
      const p = await asRole(browser, role, { width });
      p.setDefaultTimeout(15000);
      if (width === 360) await p.emulateMedia({ reducedMotion: "reduce" });
      return p;
    };
    const snap = (p: Page, name: string) => shot(p, "procurement", width, name);
    const choose = async (p: Page, action: string) => {
      await main(p).getByText(item, { exact: true }).click();
      await submit(p, action);
    };
    const state = async (p: Page, status: string) => {
      await expect(dialog(p)).toHaveCount(0);
      await expect(
        main(p)
          .getByRole("listitem")
          .filter({ hasText: item })
          .getByText(status, { exact: true })
          .filter({ visible: true }),
      ).toBeVisible();
    };
    const principal = await open("ktn_principal");
    const access = await principal.request.get("/api/v1/procurement/requests", {
      headers: { "X-Unit-ID": unit },
    });
    expect(access.status()).toBe(200);
    if (width === 360) {
      await failure(principal, unit, "requests");
      await expect(main(principal).getByText("Aturan pembelian belum dicatat")).toBeVisible();
      await pictures(principal, "requests-empty");
    } else await principal.goto(requests);
    const rulesButton = main(principal).getByRole("button", {
      name: /Catat aturan|Aturan pembelian/,
    });
    const oversee = principal.getByRole("button", { name: /Pantau/ });
    await expect(oversee).toBeVisible();
    await expect(
      main(principal).getByRole("heading", { name: "Pengadaan", exact: true }),
    ).toBeVisible();
    await expect(rulesButton).toHaveCount(0);
    await oversee.click();
    await principal.getByRole("menuitemradio", { name: "Kelola" }).click();
    await expect(rulesButton).toBeVisible();
    await rulesButton.click();
    await expect(dialog(principal)).toBeVisible();
    await principal.keyboard.press("Escape");
    await expect(rulesButton).toBeFocused();
    await rulesButton.press("Enter");
    await fill(principal, "reference", "SK-" + width);
    const leaveUnused = async (name: string) => {
      await dialog(principal).getByRole("combobox", { name }).press("Enter");
      await principal.getByRole("option", { name: "Tanpa batas ini" }).press("Enter");
    };
    await leaveUnused("Persetujuan yayasan di atas");
    await leaveUnused("Bandingkan penawaran di atas");
    await snap(principal, "aturan");
    await submit(principal, "Simpan aturan");
    await expect(principal.getByText(/Aturan tersimpan/)).toBeVisible();

    const teacher = await open("ktn_keeper");
    await teacher.goto(requests);
    await click(teacher, "Ajukan pembelian");
    if (width === 1280) await pictures(teacher, "draft-empty");
    await click(teacher, "Ajukan pembelian");
    await expect(main(teacher).locator("input[name=budget]")).toBeFocused();
    if (width === 1280) await pictures(teacher, "draft-errors");
    await main(teacher).locator("input[name=budget]").fill("Media kelas");
    await main(teacher).locator("input[name=reason]").fill("Menampilkan hasil praktikum");
    await main(teacher).locator("input[name=item1]").fill(item);
    await main(teacher).locator("input[name=price1]").fill("1250000");
    await expect(main(teacher).getByText(/1\.250\.000/)).toBeVisible();
    await snap(teacher, "ajukan");
    if (width === 1280) await pictures(teacher, "draft");
    await click(teacher, "Ajukan pembelian");
    await expect(main(teacher).getByText(item)).toBeVisible();
    await expect(
      main(teacher).getByText("Menunggu kepala sekolah").filter({ visible: true }).first(),
    ).toBeVisible();
    await teacher.goto(goods);
    await expect(main(teacher).getByText("Tidak ditemukan").first()).toBeVisible();
    await teacher.context().close();

    await principal.reload();
    await choose(principal, "Periksa pengajuan");
    await dialog(principal).getByRole("combobox", { name: "Keputusan" }).press("Enter");
    await principal.getByRole("option", { name: "Setujui" }).press("Enter");
    await snap(principal, "setujui");
    await submit(principal, "Periksa pengajuan");
    await state(principal, "Disetujui");
    await principal.context().close();

    const officer = await open("ktn_operator");
    await officer.goto(requests);
    await choose(officer, "Catat pesanan");
    await dialog(officer).locator("input[name^=supplier]").fill("Toko Peraga");
    await dialog(officer).locator("input[name^=amount]").fill("1200000");
    await submit(officer, "Lanjut");
    await fill(officer, "reason", "Tersedia dengan garansi resmi");
    await fill(officer, "reference", "PO-" + width);
    await submit(officer, "Lanjut");
    await snap(officer, "pesan");
    await submit(officer, "Catat pesanan");
    await state(officer, "Dipesan");
    await choose(officer, "Terima barang");
    await fill(officer, "reference", "BA-" + width);
    await snap(officer, "terima");
    await submit(officer, "Terima barang");
    await state(officer, "Barang lengkap");
    await choose(officer, "Catat tagihan");
    await fill(officer, "reference", "INV-" + width);
    await submit(officer, "Catat tagihan");
    await state(officer, "Ada tagihan");

    const treasurer = await open("ktn_treasurer");
    await treasurer.goto(requests);
    await choose(treasurer, "Catat pembayaran");
    await fill(treasurer, "reference", "KAS-" + width);
    await submit(treasurer, "Catat pembayaran");
    await snap(treasurer, "bukti");
    await submit(treasurer, "Konfirmasi");
    await state(treasurer, "Sudah dibayar");
    if (width === 1280) await pictures(treasurer, "requests-full");
    await treasurer.context().close();

    if (width === 360) {
      await failure(officer, unit, "goods");
      await expect(main(officer).getByText("Belum ada barang")).toBeVisible();
      await pictures(officer, "goods-empty");
    } else await officer.goto(goods);
    await click(officer, "Daftarkan barang");
    await pick(officer, "Asal barang", item);
    await fill(officer, "code", code);
    await fill(officer, "source", "Dana sekolah");
    await submit(officer, "Lanjut");
    await fill(officer, "room", "Laboratorium");
    await pick(officer, "Penanggung jawab");
    await submit(officer, "Lanjut");
    await snap(officer, "daftar");
    await submit(officer, "Daftarkan barang");
    await expect(main(officer).getByText(item)).toBeVisible();
    await main(officer).getByText(item, { exact: true }).click();
    await expect(dialog(officer).getByRole("img", { name: "Label barang" })).toBeVisible();
    await snap(officer, "label");
    if (width === 1280) await pictures(officer, "equipment");
    await submit(officer, "Pinjamkan barang");
    await pick(officer, "Peminjam");
    await submit(officer, "Pinjamkan barang");
    await state(officer, "Dipinjam");
    await choose(officer, "Terima pengembalian");
    await submit(officer, "Terima pengembalian");
    await state(officer, "Baik");
    await choose(officer, "Catat hasil hitung");
    await snap(officer, "hitung");
    await submit(officer, "Catat hasil hitung");
    await expect(officer.getByText(/Hasil hitung tersimpan/)).toBeVisible();
    await expect(main(officer).getByText(code, { exact: false }).first()).toBeVisible();
    const supply = "Spidol kelas " + width;
    await click(officer, "Impor");
    await fill(officer, "room", "Ruang guru");
    await pick(officer, "Penanggung jawab");
    await submit(officer, "Lanjut");
    await dialog(officer)
      .locator("textarea[name=table]")
      .fill("S-" + width + "\t" + supply + "\tHibah\t2025\t2\t2");
    await submit(officer, "Lanjut");
    await expect(officer.getByText(/Hasil hitung tersimpan/)).toHaveCount(0);
    await snap(officer, "impor");
    await submit(officer, "Daftarkan barang");
    await expect(
      main(officer)
        .getByRole("listitem")
        .filter({ hasText: supply })
        .getByText("Perlu diisi", { exact: true })
        .filter({ visible: true }),
    ).toBeVisible();
    if (width === 1280) await pictures(officer, "goods-full");
    await officer.context().close();
  });
}
