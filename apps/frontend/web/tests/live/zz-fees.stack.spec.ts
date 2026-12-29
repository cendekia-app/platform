import { type Browser, expect, type Page, test } from "@playwright/test";

import { capture } from "./fee-fixture";
import { asRole, type Role, school } from "./stack";

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-iuran-${name}.png`,
    animations: "disabled",
  });
};

// One fee and one child per width, so each run bills from nothing.
const runs = [
  { width: 360, fee: "SPP bulanan", kind: undefined, pupil: 0 },
  { width: 1280, fee: "Kegiatan tengah tahun", kind: "Biaya kegiatan", pupil: 1 },
] as const;

for (const { width, fee, kind, pupil } of runs) {
  test(`school fees run from the plan to the bank at ${width} px`, async ({ browser }) => {
    test.setTimeout(240_000);
    const unit = school().units[0];
    const child = school().students["4A"]![pupil]!;
    const refused = school().students["4A"]!.at(-1)!;

    // The treasurer drafts a fee; only the principal puts it in force.
    const treasurer = await as(browser, "treasurer", width);
    const main = treasurer.getByRole("main");
    const sheet = treasurer.getByRole("dialog");
    await treasurer.goto(`/billing/fees?unit=${unit}`);
    await main.getByRole("button", { name: "Tambah biaya" }).click();
    if (kind) {
      await choose(treasurer, "Jenis biaya", kind);
      await sheet.getByRole("textbox", { name: "Nama biaya" }).fill(fee);
    }
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    if (kind) {
      await sheet.getByRole("button", { name: /^Jatuh tempo/ }).click();
      await treasurer.getByRole("button", { name: /^28 / }).first().click();
    }
    await sheet.getByRole("textbox", { name: /^Jumlah/ }).fill("350000");
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    await sheet.getByRole("button", { name: "Lanjut" }).click();
    await shot(treasurer, width, "1-biaya");
    await sheet.getByRole("button", { name: "Ajukan biaya" }).click();
    await expect(sheet).toHaveCount(0);
    await main.getByRole("button", { name: new RegExp(fee) }).click();
    await expect(sheet.getByText("Menunggu persetujuan")).toBeVisible();
    await expect(sheet.getByRole("button", { name: "Setujui" })).toHaveCount(0);
    await treasurer.keyboard.press("Escape");

    const principal = await as(browser, "principal", width);
    await principal.goto(`/billing/fees?unit=${unit}`);
    await principal
      .getByRole("main")
      .getByRole("button", { name: new RegExp(fee) })
      .click();
    await shot(principal, width, "2-setujui");
    await principal.getByRole("dialog").getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByRole("dialog")).toHaveCount(0);

    // One class is billed. The child whose guardian has not agreed is left out and counted.
    await treasurer.goto(`/billing/invoices?unit=${unit}`);
    await main.getByRole("button", { name: "Terbitkan tagihan" }).click();
    await choose(treasurer, "Jenis biaya", new RegExp(fee));
    await sheet.getByRole("tab", { name: "Kelas tertentu" }).click();
    await sheet.getByRole("checkbox", { name: "4A" }).click();
    await sheet.getByRole("button", { name: "Periksa tagihan" }).click();
    await expect(sheet.getByText("4 murid akan ditagih")).toBeVisible();
    await expect(sheet.getByText("Persetujuan wali belum tercatat")).toBeVisible();
    await expect(sheet.getByText("Rp 1.400.000")).toBeVisible();
    await shot(treasurer, width, "3-periksa");
    await sheet.getByRole("button", { name: "Terbitkan 4 tagihan" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByRole("button", { name: new RegExp(child.name) }).first()).toBeVisible();
    if (!kind) await expect(main.getByText(/^SPP [A-Z][a-z]+ \d{4}$/).first()).toBeVisible();
    await expect(main.getByText(refused.name)).toHaveCount(0);
    const childBills = main.getByRole("button", { name: new RegExp(child.name) });
    // Both children are billed for both fees, so the older bill may show before the new one arrives.
    await expect(
      childBills.filter({ hasText: kind ? fee : /SPP [A-Z][a-z]+ \d{4}/ }).first(),
    ).toBeVisible();
    const billCount = await childBills.count();
    await shot(treasurer, width, "4-tagihan");

    // The teller takes part of the money and gives a numbered receipt.
    // Each width pays its own amount, so money banked by the other run cannot pass for a leaked count.
    const [paid, shown] = width === 360 ? ["200000", "Rp 200.000"] : ["150000", "Rp 150.000"];
    const teller = await as(browser, "teller", width);
    const desk = teller.getByRole("main");
    await teller.goto(`/billing/payments?unit=${unit}`);
    await desk.getByRole("searchbox", { name: "Murid" }).fill(child.name);
    await desk.getByRole("button", { name: new RegExp(child.name) }).click();
    await desk.getByRole("textbox", { name: /^Dibayar untuk/ }).fill(paid);
    await expect(desk.getByRole("status").getByText(shown)).toBeVisible();
    await shot(teller, width, "5-loket");
    await desk.getByRole("button", { name: "Simpan pembayaran" }).click();
    await expect(desk.getByRole("heading", { name: "Pembayaran tersimpan" })).toBeVisible();
    const download = teller.waitForEvent("download");
    await desk.getByRole("button", { name: /Unduh kuitansi/ }).click();
    expect((await download).suggestedFilename()).toMatch(/\.pdf$/);
    await shot(teller, width, "6-tersimpan");

    // The teller hands the cash over; the treasurer counts it before seeing the recorded amount.
    await teller.goto(`/billing/cash?unit=${unit}`);
    await desk.getByRole("button", { name: "Setor ke brankas" }).click();
    await teller.getByRole("alertdialog").getByRole("button", { name: "Setor ke brankas" }).click();
    await expect(desk.getByText("Sedang dihitung")).toBeVisible();
    await shot(teller, width, "7-setor");

    await treasurer.goto(`/billing/invoices?unit=${unit}`);
    const pending = main.getByText(/Sebagian catatan disembunyikan/);
    const other = school().students["4A"]![2]!;
    await expect(pending).toBeVisible();
    await expect(main.getByRole("button", { name: new RegExp(other.name) }).first()).toBeVisible();
    await expect(childBills).toHaveCount(billCount - 1);
    await capture(treasurer, width, "menunggu");
    await treasurer.goto(`/billing/payments?unit=${unit}`);
    await main.getByRole("searchbox", { name: "Murid" }).fill(child.name);
    await main.getByRole("button", { name: new RegExp(child.name) }).click();
    await expect(pending).toBeVisible();
    await capture(treasurer, width, "loket");
    await treasurer.getByRole("tab", { name: "Kuitansi" }).click();
    await expect(
      pending.or(main.getByText("Tunggu sampai uang tunai selesai dihitung")),
    ).toBeVisible();
    await expect(main.getByText(shown)).toHaveCount(0);
    await capture(treasurer, width, "kuitansi");
    await treasurer.goto(`/billing/receivables?unit=${unit}`);
    await expect(main.getByText(/Sebagian catatan baru bisa dilihat/)).toBeVisible();
    await capture(treasurer, width, "piutang");

    await treasurer.goto(`/billing/cash?unit=${unit}`);
    await main.getByRole("button", { name: /Tono Teller/ }).click();
    await expect(sheet.getByRole("textbox", { name: "Uang yang dihitung" })).toBeVisible();
    await expect(treasurer.getByText(shown)).toHaveCount(0);
    await sheet.getByRole("textbox", { name: "Uang yang dihitung" }).fill("100000");
    await sheet.getByRole("button", { name: "Simpan hitungan" }).click();
    const recount = { name: "Hitung ulang" };
    await expect(sheet.getByRole("button", recount)).toBeVisible();
    await expect(sheet.getByText(shown)).toHaveCount(0);

    await principal.goto(`/billing/cash?unit=${unit}`);
    await principal.getByRole("tab", { name: "Ada selisih" }).click();
    await principal
      .getByRole("main")
      .getByRole("button", { name: /Tono Teller/ })
      .click();
    const decision = principal.getByRole("dialog");
    await expect(decision.getByText(shown)).toBeVisible();
    await expect(decision.getByText(/Minta petugas lain/)).toBeVisible();
    await expect(decision.getByRole("button", recount)).toHaveCount(0);
    await capture(principal, width, "selisih");
    await principal.keyboard.press("Escape");

    await sheet.getByRole("button", recount).click();
    await sheet.getByRole("textbox", { name: "Uang yang dihitung" }).fill(paid);
    await shot(treasurer, width, "8-hitung");
    await capture(treasurer, width, "hitung");
    await sheet.getByRole("button", { name: "Simpan hitungan" }).click();
    await expect(sheet.getByText("Masuk brankas")).toBeVisible();
    await treasurer.keyboard.press("Escape");

    await treasurer.goto(`/billing/invoices?unit=${unit}`);
    await expect(childBills).toHaveCount(billCount);
    await expect(pending).toHaveCount(0);
    await treasurer.goto(`/billing/cash?unit=${unit}`);
    await addBank(principal, unit, width);
    await treasurer.getByRole("tab", { name: "Setoran ke bank" }).click();
    await main.getByRole("button", { name: "Setor ke bank" }).click();
    await sheet.getByRole("textbox", { name: "Jumlah disetor" }).fill(paid);
    await choose(treasurer, "Rekening sekolah", "Rekening iuran " + width);
    await sheet.getByRole("textbox", { name: "Nomor slip setoran" }).fill("SLIP/" + width);
    await sheet.getByRole("button", { name: "Simpan setoran" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(main.getByText("SLIP-" + width)).toBeVisible();
    await shot(treasurer, width, "9-bank");

    // What is still owed agrees with the books.
    await principal.goto(`/billing/receivables?unit=${unit}`);
    const report = principal.getByRole("main");
    await expect(report.getByText("Total belum lunas")).toBeVisible();
    const owed = await unpaid(principal, unit);
    expect(owed).toBeGreaterThan(0);
    await expect(report).toContainText(`Total belum lunas${rupiah(owed)}`);
    await expect(report.getByText(/Belum cocok|Selisih/)).toHaveCount(0);
    await shot(principal, width, "10-piutang");
    await principal.getByRole("tab", { name: "Ringkasan bulanan" }).click();
    await expect(report.getByText("Perubahan piutang")).toBeVisible();
    await shot(principal, width, "11-ringkasan");
    await checkAndClose(width, treasurer, principal, teller);
  });
}

for (const width of [360, 1280]) {
  test(`debts from the old books are carried over at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const [, , first, second] = school().students["4A"]!;
    const treasurer = await as(browser, "treasurer", width);
    const main = treasurer.getByRole("main");
    const sheet = treasurer.getByRole("dialog");
    await treasurer.goto(`/billing/receivables?unit=${unit}`);
    await treasurer.getByRole("tab", { name: "Tunggakan awal" }).click();
    await shot(treasurer, width, "12-tunggakan-kosong");
    const label = `SPP lama ${width}`;
    const fill = async (name: string, amount: string) => {
      await sheet.getByRole("searchbox", { name: "Murid" }).fill(name);
      await sheet.getByRole("button", { name: new RegExp("^" + name) }).click();
      await sheet.getByRole("textbox", { name: "Nama tagihan" }).fill(label);
      await sheet.getByRole("textbox", { name: "Sisa yang belum dibayar" }).fill(amount);
      await sheet.getByRole("button", { name: "Tambahkan ke daftar" }).click();
    };
    await main.getByRole("button", { name: "Catat tunggakan" }).click();
    await sheet.getByRole("textbox", { name: /^Nomor berkas bukti/ }).fill(`BUKU/${width}`);
    await fill(first!.name, "300000");
    // The same debt twice is refused by name, and the rest stays.
    await fill(first!.name, "300000");
    // The rest comes from the school's spreadsheet. A file with one wrong row adds nothing.
    const found = await treasurer.request.get(
      `/api/v1/people/students?q=${encodeURIComponent(second!.name)}`,
      { headers: { "X-Unit-ID": unit } },
    );
    const nis: string = (await found.json()).items[0].nis;
    const upload = (rows: string[]) =>
      sheet.locator("input[type=file]").setInputFiles({
        name: "tunggakan.csv",
        mimeType: "text/csv",
        buffer: Buffer.from(
          ["NIS;Nama;Jenis biaya;Nama tagihan;Jatuh tempo;Sisa", ...rows].join("\r\n"),
        ),
      });
    const good = `${nis};${second!.name};SPP;${label};30/11/2026;150.000`;
    await upload([good, `999999;;SPP;${label};30/11/2026;150.000`]);
    await expect(sheet.getByText("Baris 3: tidak ada murid aktif dengan NIS 999999")).toBeVisible();
    await expect(sheet.getByRole("button", { name: `Hapus ${second!.name}` })).toHaveCount(0);
    await sheet.getByText("Baris 3:").scrollIntoViewIfNeeded();
    await shot(treasurer, width, "16-tunggakan-berkas-salah");
    await upload([good]);
    await expect(
      sheet.getByRole("button", { name: `Hapus ${second!.name}, ${label}` }),
    ).toBeVisible();
    await expect(sheet.getByText("Baris 3:")).toHaveCount(0);
    await shot(treasurer, width, "17-tunggakan-dari-berkas");
    await sheet.getByRole("button", { name: "Ajukan", exact: true }).click();
    await expect(sheet.getByText("Tunggakan ini sudah tercatat")).toBeVisible();
    await sheet.getByText("Tunggakan ini sudah tercatat").scrollIntoViewIfNeeded();
    await shot(treasurer, width, "13-tunggakan-ganda");
    await sheet
      .getByRole("button", { name: `Hapus ${first!.name}, ${label}` })
      .last()
      .click();
    await sheet.getByRole("button", { name: "Ajukan", exact: true }).click();
    await expect(sheet).toHaveCount(0);
    await main.getByRole("button", { name: new RegExp(`BUKU-${width}`) }).click();
    await expect(sheet.getByText(first!.name)).toBeVisible();
    await expect(sheet.getByRole("button", { name: "Setujui" })).toHaveCount(0);

    const principal = await as(browser, "principal", width);
    const report = principal.getByRole("main");
    await principal.goto(`/approvals?unit=${unit}`);
    const open = report.getByRole("link", { name: "Buka Tunggakan awal" });
    await expect(open).toBeVisible();
    await shot(principal, width, "15-persetujuan");
    await open.click();
    await report.getByRole("button", { name: new RegExp(`BUKU-${width}`) }).click();
    await expect(principal.getByRole("dialog").getByText(second!.name)).toBeVisible();
    await shot(principal, width, "14-tunggakan-putuskan");
    await principal.getByRole("dialog").getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByRole("dialog")).toHaveCount(0);
    await principal.goto(`/billing/invoices?unit=${unit}`);
    await expect(report.getByText(label).first()).toBeVisible();
    await checkAndClose(width, treasurer, principal);
  });
}

async function checkAndClose(width: number, ...pages: Page[]) {
  await Promise.all(
    pages.map(async (page) => {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      await page.context().close();
    }),
  );
}

async function as(browser: Browser, role: Role, width: number) {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  return page;
}
/** Every unpaid bill, whichever day the books carry it on: after a day is closed, that is the next school day. */
async function unpaid(page: Page, unit: string) {
  const answer = await page.request.get("/api/v1/finance/fee-invoices?owing=any&limit=200", {
    headers: { "X-Unit-ID": unit },
  });
  expect(answer.status()).toBe(200);
  const { items, nextCursor } = (await answer.json()) as {
    items: { balance: number }[];
    nextCursor?: string;
  };
  expect(nextCursor ?? "").toBe("");
  return items.reduce((all, { balance }) => all + balance, 0);
}
const rupiah = (amount: number) => `Rp ${new Intl.NumberFormat("id-ID").format(amount)}`;
async function choose(page: Page, label: string, option: string | RegExp) {
  await page.getByRole("combobox", { name: label, exact: true }).click();
  await page.getByRole("option", { name: option }).click();
}
/** The principal's own page adds the account in Kas Sekolah; here it is only the place the money goes. */
async function addBank(principal: Page, unit: string, width: number) {
  const added = await principal.request.post("/api/v1/finance/savings/bank-accounts", {
    headers: { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() },
    data: { label: "Rekening iuran " + width, bankName: "Bank Contoh", accountNumberLast4: "0412" },
  });
  expect(added.status()).toBe(201);
}
