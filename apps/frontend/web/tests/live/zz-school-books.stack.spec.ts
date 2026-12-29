import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const unit = () => school().units[0];
const today = () => new Date().toLocaleDateString("sv-SE", { timeZone: "Asia/Jakarta" });
/** The name of the month so many months from now, as the app writes it. */
const monthName = (away: number) => {
  const [year = 0, month = 0] = today().split("-").map(Number);
  return new Intl.DateTimeFormat("id-ID", {
    month: "long",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(Date.UTC(year, month - 1 + away, 1)));
};

/** The same month as the address of a page writes it. */
const monthIso = (away: number) => {
  const [year = 0, month = 0] = today().split("-").map(Number);
  return new Date(Date.UTC(year, month - 1 + away, 1)).toISOString().slice(0, 7);
};

const at = (page: Page, width: number) => {
  const main = page.getByRole("main");
  const sheet = page.getByRole("dialog").last();
  return {
    page,
    main,
    sheet,
    open: (path: string) => page.goto(`${path}${path.includes("?") ? "&" : "?"}unit=${unit()}`),
    button: (name: string | RegExp) =>
      main.getByRole("button", { name }).filter({ visible: true }).first(),
    fill: (name: string, value: string) =>
      sheet.getByRole("textbox", { name, exact: true }).last().fill(value),
    /** Chooses from a list that is searched by typing. */
    find: async (label: string, option: string, nth = 0) => {
      await sheet.getByRole("button", { name: label, exact: true }).nth(nth).click();
      await page.getByPlaceholder("Cari").last().fill(option);
      await page.getByRole("option", { name: option }).first().click();
    },
    send: async (name: string) => {
      await sheet.getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    agree: async (name: string) => {
      const ask = page.getByRole("alertdialog");
      await ask.getByRole("button", { name, exact: true }).click();
      await expect(ask).toHaveCount(0);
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
type Desk = ReturnType<typeof at>;
const as = async (browser: Browser, role: Role, width: number) =>
  at(await asRole(browser, role, { width }), width);

/** Opens the books three months back. Both widths share one school, so the second finds them open. */
async function start(desk: Desk) {
  await desk.open("/accounting/journal");
  const begin = desk.button("Mulai pembukuan");
  await expect(begin.or(desk.button("Catat transaksi"))).toBeVisible();
  if (!(await begin.isVisible())) return;
  await desk.shot("buku-01-belum-dimulai");
  await begin.click();
  await desk.sheet.getByRole("combobox", { name: "Bulan pertama" }).press("Enter");
  await desk.page.getByRole("option", { name: monthName(-3) }).press("Enter");
  await desk.shot("buku-02-mulai");
  await desk.send("Mulai pembukuan");

  // What the school had goes in the first month. The difference becomes net assets by itself.
  for (let back = 0; back < 3; back++) await desk.button("Bulan sebelumnya").click();
  await expect(desk.main.getByText(monthName(-3), { exact: true })).toBeVisible();
  await desk.button("Isi saldo awal").click();
  await desk.find("Akun", "Kas kecil");
  await desk.fill("Nominal", "5000000");
  await desk.sheet.getByRole("button", { name: "Tambah baris" }).click();
  await desk.find("Akun", "Utang usaha", 1);
  await desk.fill("Nominal", "1500000");
  await desk.shot("buku-03-saldo-awal");
  await desk.send("Simpan");
  await expect(desk.button(/^Saldo awal/)).toBeVisible();
  await desk.button("Bulan berikutnya").click();
  await desk.button("Bulan berikutnya").click();
  await desk.button("Bulan berikutnya").click();
}

for (const { width, closes } of [
  { width: 360, closes: -3 },
  { width: 1280, closes: -2 },
] as const) {
  test(`a treasurer keeps the books and the principal approves at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(240_000);
    const memo = `Kertas dan tinta printer ${width}`;
    const treasurer = await as(browser, "treasurer", width);
    const principal = await as(browser, "principal", width);
    await start(treasurer);

    // An expense in the words of a treasurer.
    await treasurer.button("Catat transaksi").click();
    await treasurer.sheet.getByRole("button", { name: "Simpan", exact: true }).click();
    await expect(treasurer.sheet.getByText("Wajib diisi").first()).toBeVisible();
    await treasurer.find("Untuk apa", "Alat tulis dan perlengkapan");
    await treasurer.find("Dibayar dari", "Kas kecil");
    await treasurer.fill("Nominal", "385000");
    await treasurer.fill("Keterangan", memo);
    await expect(treasurer.sheet.getByText(/debit|kredit/i)).toHaveCount(0);
    await treasurer.shot("buku-04-pengeluaran");
    await treasurer.send("Simpan");
    await expect(treasurer.button(new RegExp(memo))).toBeVisible();

    // The grant arrives in its own fund.
    await treasurer.button("Catat transaksi").click();
    await treasurer.sheet.getByRole("tab", { name: "Penerimaan" }).click();
    await treasurer.find("Dari apa", "Dana BOS");
    await treasurer.find("Masuk ke", "Bank BOS");
    await treasurer.fill("Nominal", "12000000");
    await treasurer.sheet.getByRole("combobox", { name: "Dana" }).press("Enter");
    await treasurer.page.getByRole("option", { name: "BOS (terbatas)" }).press("Enter");
    await treasurer.fill("Keterangan", `BOS tahap ${width}`);
    await treasurer.send("Simpan");

    // Spending from it releases the restriction, which the statements show below.
    await treasurer.button("Catat transaksi").click();
    await treasurer.find("Untuk apa", "Pemeliharaan");
    await treasurer.find("Dibayar dari", "Bank BOS");
    await treasurer.fill("Nominal", "2000000");
    await treasurer.sheet.getByRole("combobox", { name: "Dana" }).press("Enter");
    await treasurer.page.getByRole("option", { name: "BOS (terbatas)" }).press("Enter");
    await treasurer.fill("Keterangan", `Perbaikan atap ${width}`);
    await treasurer.send("Simpan");

    // An entry with free lines says how far it is from balancing.
    await treasurer.button("Catat transaksi").click();
    await treasurer.sheet.getByRole("button", { name: "Pakai jurnal umum" }).click();
    const wear = `Penyusutan komputer ${width}`;
    await treasurer.fill("Keterangan", wear);
    await treasurer.find("Akun", "Penyusutan", 0);
    await treasurer.sheet.getByRole("textbox", { name: "Nominal" }).first().fill("90000");
    await expect(treasurer.sheet.getByText("Selisih Rp 90.000")).toBeVisible();
    await treasurer.find("Akun", "Akumulasi penyusutan", 1);
    await treasurer.fill("Nominal", "90000");
    await expect(treasurer.sheet.getByText("Seimbang")).toBeVisible();
    await treasurer.shot("buku-05-jurnal-umum");
    await treasurer.send("Simpan");

    // A mistake is cancelled, never erased.
    await treasurer.button(new RegExp(wear)).click();
    await treasurer.shot("buku-06-rincian");
    await treasurer.sheet.getByRole("button", { name: "Batalkan catatan" }).click();
    await treasurer.fill("Alasan", "Sudah dicatat bulan lalu");
    await treasurer.send("Batalkan catatan");
    await expect(
      treasurer.main
        .getByRole("button", { name: new RegExp(wear) })
        .filter({ hasText: "Dibatalkan" }),
    ).toBeVisible();
    await treasurer.shot("buku-07-catatan");

    // What finance did is there without typing.
    await treasurer.main.getByRole("tab", { name: "Dari Keuangan" }).click();
    await treasurer.shot("buku-08-dari-keuangan");
    await treasurer.main.getByRole("tab", { name: "Akun", exact: true }).click();
    await treasurer.shot("buku-09-akun");
    await treasurer.button(/^Kas kecil/).click();
    await expect(treasurer.main.getByText(memo)).toBeVisible();
    await treasurer.shot("buku-10-buku-besar");
    await treasurer.button("Kembali ke daftar akun").click();

    // A month closes in order and only the principal opens it again.
    const closed = monthName(closes);
    await treasurer.button(`Tutup ${closed}`).click();
    await treasurer.shot("buku-11-tutup");
    await treasurer.agree(`Tutup ${closed}`);
    await expect(treasurer.button(`Tutup ${monthName(closes + 1)}`)).toBeVisible();
    await principal.open(`/accounting/journal?bulan=${monthIso(closes)}`);
    await expect(principal.main.getByText("Sudah ditutup")).toBeVisible();
    await expect(principal.main.getByRole("button", { name: "Catat transaksi" })).toHaveCount(0);
    await principal.button("Buka lagi").click();
    await principal.sheet.getByRole("textbox", { name: "Alasan" }).fill("Nota listrik tertinggal");
    await principal.send("Buka lagi");
    await expect(principal.main.getByText(/Nota listrik tertinggal/)).toBeVisible();
    await principal.shot("buku-12-dibuka-lagi");
    await treasurer.page.reload();
    await treasurer.button(`Tutup ${closed}`).click();
    await treasurer.agree(`Tutup ${closed}`);

    // The budget: planned by the treasurer, approved by the principal.
    await treasurer.open("/accounting/budget");
    if (width === 360) {
      await treasurer.button("Isi anggaran").click();
      await treasurer.main
        .getByRole("textbox", { name: "Anggaran Uang sekolah" })
        .fill("500000000");
      await treasurer.main
        .getByRole("textbox", { name: "Anggaran Alat tulis dan perlengkapan" })
        .fill("300000");
      await treasurer.shot("buku-13-isi-anggaran");
      await treasurer.button("Simpan anggaran").click();
    }
    await expect(treasurer.main.getByText(/% terpakai, melebihi anggaran/).first()).toBeVisible();
    await principal.open("/accounting/budget");
    if (width === 360) {
      await principal.button("Setujui anggaran").click();
      await principal.agree("Setujui anggaran");
    }
    await expect(principal.main.getByText("Disetujui")).toBeVisible();
    await principal.shot("buku-14-anggaran");
    await treasurer.page.reload();
    await expect(treasurer.main.getByText("Disetujui")).toBeVisible();
    await expect(treasurer.main.getByRole("button", { name: "Ubah anggaran" })).toHaveCount(0);

    // The four statements, on screen and on paper.
    await principal.open("/accounting/statements");
    await expect(principal.main.getByText("Total liabilitas dan aset neto")).toBeVisible();
    await principal.shot("buku-15-posisi");
    for (const [name, shot] of [
      ["Penghasilan", "16-penghasilan"],
      ["Aset neto", "17-aset-neto"],
      ["Arus kas", "18-arus-kas"],
    ] as const) {
      await principal.main.getByRole("tab", { name }).click();
      await principal.shot(`buku-${shot}`);
    }
    await principal.page.evaluate(() => {
      window.print = () => undefined;
    });
    await principal.button("Cetak semua").click();
    const sheets = principal.page.locator(".doc-print");
    await expect(sheets.locator(".doc-sheet")).toHaveCount(4);
    await expect(sheets).toContainText("Aset neto yang dibebaskan dari pembatasan");
    if (process.env.CDK_LIVE_SHOTS)
      await principal.page.pdf({
        path: `${process.env.CDK_LIVE_SHOTS}/${width}-buku-laporan.pdf`,
        preferCSSPageSize: true,
      });
    else await principal.page.evaluate(() => window.dispatchEvent(new Event("afterprint")));

    // A teacher has no way in.
    const teacher = await as(browser, "homeroom_teacher", width);
    await teacher.open("/accounting/journal");
    await expect(teacher.main.getByRole("heading", { name: "Jurnal" })).toHaveCount(0);
    const refused = await teacher.page.request.get("/api/v1/accounting/books", {
      headers: { "X-Unit-ID": unit() ?? "" },
    });
    expect(refused.status()).toBe(403);
    await Promise.all([treasurer, principal, teacher].map(({ page }) => page.context().close()));
  });
}
