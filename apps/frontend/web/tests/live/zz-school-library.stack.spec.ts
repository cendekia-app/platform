import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const unit = () => school().units[0];

const at = (page: Page, width: number) => {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog").last();
  return {
    page,
    main,
    sheet,
    ask: page.getByRole("alertdialog"),
    open: (path: string) => page.goto(`${path}?unit=${unit()}`),
    button: (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true }).first(),
    tab: (name: string | RegExp) => main.getByRole("tab", { name }).click(),
    field: (name: string) => sheet.getByRole("textbox", { name, exact: true }),
    choose: async (scope: "main" | "sheet", label: string, option: string | RegExp) => {
      await (scope === "main" ? main : sheet).getByRole("combobox", { name: label }).press("Enter");
      await page.getByRole("option", { name: option }).first().press("Enter");
    },
    send: async (name: string) => {
      await sheet.getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    /** Types a code and presses Enter, as a card or barcode reader does. The cursor has to be there already. */
    scan: async (field: string, code: string) => {
      await expect(main.getByRole("textbox", { name: field })).toBeFocused();
      await page.keyboard.type(code);
      await page.keyboard.press("Enter");
    },
    shot: async (name: string) => {
      if (process.env.CDK_LIVE_SHOTS) {
        await page.waitForTimeout(350);
        await page.screenshot({
          path: `${process.env.CDK_LIVE_SHOTS}/${width}-${name}.png`,
          animations: "disabled",
        });
      }
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    },
  };
};
const as = async (browser: Browser, role: Role, width: number) =>
  at(await asRole(browser, role, { width }), width);

/** The code on a pupil's card, as the office prints it. */
async function cardOf(browser: Browser, studentId: string) {
  const { page } = await as(browser, "operator", 1280);
  const issued = await page.request.post("/api/v1/people/cards", {
    headers: { "X-Unit-ID": unit() },
    data: { holderKind: "student", holderIds: [studentId] },
  });
  expect(issued.status(), await issued.text()).toBe(200);
  const { items } = (await issued.json()) as { items: { code: string }[] };
  await page.context().close();
  return items[0]?.code ?? "";
}

const card = "Pindai kartu murid";
const book = "Pindai kode buku";

for (const { width, group } of [
  { width: 360, group: "4A" },
  { width: 1280, group: "4B" },
] as const) {
  test(`the library fills its catalogue and lends at ${width} px`, async ({ browser }) => {
    test.setTimeout(150_000);
    const pupils = school().students[group] ?? [];
    const [first, , , late] = pupils;
    if (!first || !late) throw new Error("The class has too few pupils");
    const cardCode = await cardOf(browser, first.studentId);
    const desk = await as(browser, "librarian", width);

    // The old catalogue comes from a SLiMS file. A second time brings nothing new.
    const slims = [
      "title,gmd_name,edition,isbn_issn,publisher_name,publish_year,collation,series_title,call_number,language_name,place_name,classification,notes,image,sor,authors,topics,item_code",
      `"Bumi, Laut, dan ${group}",Text,,978-000-0000-00-1,Penerbit Contoh,2019,,,813 PEN b,Indonesia,,813,,,,<Penulis Contoh>,<Novel>,<${group}-01><${group}-02>`,
      `Atlas Nusantara ${group},Text,,,Penerbit Contoh,2021,,,912 TIM a,Indonesia,,912,,,,<Tim Contoh>,<Geografi>,<${group}-03>`,
    ].join("\n");
    await desk.open("/library/catalog");
    await expect(desk.main.getByText(`Hujan di Halaman ${group}`)).toBeVisible();
    await desk.button("Impor").click();
    await desk.sheet.getByRole("textbox").fill(slims);
    await expect(desk.sheet.getByText("2 judul dan 3 eksemplar terbaca")).toBeVisible();
    await desk.shot("01-impor");
    await desk.sheet.getByRole("button", { name: "Impor", exact: true }).click();
    await expect(desk.sheet.getByText("Eksemplar baru")).toBeVisible();
    await desk.send("Selesai");
    await desk.button("Impor").click();
    await desk.sheet.getByRole("textbox").fill(slims);
    await desk.sheet.getByRole("button", { name: "Impor", exact: true }).click();
    await expect(desk.sheet.getByText("Kode sudah dipakai").first()).toBeVisible();
    await desk.shot("02-impor-lagi");
    await desk.send("Selesai");
    await desk.shot("03-katalog");

    // A new title gets codes of its own, and labels to stick on.
    await desk.button("Tambah buku").click();
    await desk.sheet.getByRole("button", { name: "Simpan", exact: true }).click();
    await expect(desk.sheet.getByText("Wajib diisi").first()).toBeVisible();
    await desk.field("Judul").fill(`Kamus Bergambar ${group}`);
    await desk.field("Pengarang").fill("Tim Contoh");
    await desk.field("Nomor panggil").fill("R 413 TIM k");
    await desk.sheet.getByRole("spinbutton", { name: "Jumlah eksemplar" }).fill("3");
    await desk.shot("04-tambah-buku");
    await desk.send("Simpan");
    await expect(
      desk.main.getByRole("heading", { name: `Kamus Bergambar ${group}` }),
    ).toBeVisible();
    await desk.button(/B\d{6}/).click();
    await desk.sheet.getByRole("radio", { name: "Rusak" }).click();
    await desk.shot("05-kondisi");
    await desk.send("Simpan");
    await expect(desk.main.getByText("Rusak")).toBeVisible();
    await desk.shot("06-buku");
    const code = /B\d{6}/.exec((await desk.main.textContent()) ?? "")?.[0] ?? "";
    await desk.page.evaluate(() => {
      window.print = () => undefined;
    });
    await desk.button("Cetak 2 label").click();
    await expect(desk.page.locator(".doc-print .doc-label")).toHaveCount(2);
    if (process.env.CDK_LIVE_SHOTS)
      await desk.page.pdf({
        path: `${process.env.CDK_LIVE_SHOTS}/${width}-label.pdf`,
        preferCSSPageSize: true,
      });
    else await desk.page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
    await expect(desk.page.locator(".doc-print")).toHaveCount(0);
    await desk.button("Ubah").click();
    await desk.sheet.getByRole("checkbox", { name: "Boleh dibawa pulang" }).uncheck();
    await desk.send("Simpan");
    await expect(desk.main.getByText("Baca di tempat")).toBeVisible();

    // One field takes the card, then the books.
    await desk.open("/library/circulation");
    await desk.shot("10-meja-kosong");
    await desk.scan(card, `${group}-01`);
    await expect(desk.main.getByRole("alert")).toContainText("Pindai kartu murid dulu");
    await desk.scan(card, `CDK1:${cardCode}`);
    await expect(desk.main.getByText(first.name)).toBeVisible();
    await desk.scan(book, `${group}-01`.toLowerCase());
    await expect(desk.main.getByRole("status")).toContainText("dipinjam sampai");
    await desk.scan(book, code);
    await expect(desk.main.getByRole("alert")).toBeVisible();
    await desk.shot("11-tidak-dipinjamkan");
    await desk.scan(book, `${group}-02`);
    await expect(desk.main.getByText("Sudah penuh")).toBeVisible();
    await desk.scan(book, `${group}-03`);
    await expect(desk.ask.getByText("Tetap pinjamkan?")).toBeVisible();
    await desk.shot("12-melebihi-aturan");
    await desk.ask.getByRole("button", { name: "Tetap pinjamkan" }).click();
    await expect(desk.ask).toHaveCount(0);
    await expect(desk.main.getByText(`Atlas Nusantara ${group}`).last()).toBeVisible();
    // Extending on the day of the loan gains nothing, so nothing offers it.
    await expect(desk.main.getByRole("button", { name: /^Perpanjang/ })).toHaveCount(0);
    await desk.shot("13-meja");

    // The late book of another pupil: found in the list, opened, and it blocks the next loan.
    await desk.tab("Sedang dipinjam");
    await desk.shot("14-dipinjam");
    await desk.tab(/Terlambat/);
    await desk.choose("main", "Peminjam", group);
    await expect(desk.main.getByText("Telat 3 hari")).toHaveCount(1);
    await desk.shot("15-terlambat");
    await desk.button(new RegExp(late.name)).click();
    await expect(desk.main.getByText("Telat 3 hari")).toBeVisible();
    // Too late to extend it; the older loan beside it still has days left.
    await expect(desk.main.getByRole("button", { name: /^Perpanjang/ })).toHaveCount(1);
    await desk.shot("16-peminjam-terlambat");

    await desk.button(`Perpanjang Atlas Lama ${group}`).click();
    await expect(desk.main.getByRole("status")).toContainText("diperpanjang sampai");
    await desk.shot("16b-diperpanjang");
    await desk.button(`Kembalikan Atlas Lama ${group}`).click();
    await expect(desk.main.getByRole("status")).toContainText("sudah kembali");

    // Bringing books back needs no card.
    await desk.tab("Kembalikan");
    await desk.scan(book, cardCode);
    await expect(desk.main.getByRole("alert")).toContainText("Ini kartu murid");
    await desk.scan(book, `LAMA-${group}`);
    await expect(desk.main.getByText("Telat 3 hari")).toBeVisible();
    await desk.scan(book, `${group}-02`);
    await expect(desk.main.getByText("Tepat waktu")).toBeVisible();
    await desk.shot("17-kembalikan");
    await desk.scan(book, `${group}-02`);
    await expect(desk.main.getByRole("alert")).toBeVisible();

    // Without a card: by class and name, or a colleague.
    await desk.tab(/^Pinjam$/);
    await desk.button("Cari nama").click();
    await desk.choose("sheet", "Rombel", group);
    await desk.sheet.getByRole("button", { name: /Nama/ }).click();
    await desk.page.getByRole("option", { name: new RegExp(late.name) }).click();
    await desk.shot("18-cari-nama");
    await desk.send("Pilih");
    await expect(desk.main.getByText("Tidak ada buku yang dipinjam")).toBeVisible();
    await desk.button("Aturan peminjaman").click();
    await expect(desk.sheet.getByRole("spinbutton")).toHaveCount(6);
    await desk.shot("19-aturan");
    await desk.send("Simpan");

    // Another teacher looks up a book, and no more.
    const teacher = await as(browser, "teacher", width);
    await teacher.open("/library/catalog");
    await teacher.main.getByRole("textbox").fill(`${group}-01`);
    await teacher.button(new RegExp(`dan ${group}`)).click();
    await expect(teacher.main.getByText("Dipinjam", { exact: true })).toBeVisible();
    await expect(teacher.main.getByRole("button", { name: "Ubah" })).toHaveCount(0);
    await teacher.shot("20-guru");
    await teacher.open("/library/circulation");
    await teacher.tab("Sedang dipinjam");
    await expect(teacher.main.getByText(/pustakawan/i)).toBeVisible();
    await expect(teacher.main.getByText(first.name)).toHaveCount(0);
    await teacher.shot("21-guru-ditolak");
    await Promise.all([desk, teacher].map(({ page }) => page.context().close()));
  });
}
