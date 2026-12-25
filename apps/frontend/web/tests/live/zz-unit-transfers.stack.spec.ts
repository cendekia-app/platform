import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const path = "/accounting/transfers";

async function as(browser: Browser, role: Role, unit: string, width: number) {
  const page: Page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  const main = page.getByRole("main");
  const dialog = page.getByRole("dialog").last();
  return {
    page,
    main,
    dialog,
    open: (to = path) => page.goto(`${to}?unit=${unit}`),
    /** The list of what waits for this unit. */
    waits: (text: string) =>
      main
        .getByRole("listitem")
        .filter({ hasText: text })
        .filter({ has: page.getByRole("button") }),
    pickAccount: async (label: string, account: string) => {
      await dialog.getByRole("button", { name: label, exact: true }).click();
      await page.getByPlaceholder("Cari").last().fill(account);
      await page.getByRole("option", { name: account }).first().click();
    },
    send: async (name: string) => {
      await dialog.getByRole("button", { name, exact: true }).click();
      await expect(page.getByRole("dialog")).toHaveCount(0);
    },
    shot: async (name: string) => {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(400);
      await page.screenshot({
        path: `${dir}/transfer-${name}-${width}.png`,
        fullPage: true,
        animations: "disabled",
      });
    },
  };
}

// A school pays the office what it asks, and both books agree (spec 0054, AC-009).
for (const width of [360, 1280]) {
  test(`a school sends the monthly contribution to its foundation at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(180_000);
    const { office: officeUnit, paying } = school();
    const office = await as(browser, "office_treasurer", officeUnit, width);
    const desk = await as(browser, "csr_treasurer", paying, width);
    const due = `Iuran ${width}`;

    await office.open();
    await expect(office.main.getByRole("heading", { level: 1 })).toBeVisible();
    if (width === 360) await office.shot("01-kantor-kosong");
    await office.main.getByRole("button", { name: "Tambah iuran" }).first().click();
    await office.pickAccount("Sekolah", "SD Contoh Sejahtera");
    await office.dialog.getByLabel("Nama iuran").fill(due);
    await office.dialog.getByRole("textbox", { name: "Nominal" }).fill("500000");
    await office.shot("02-tambah-iuran");
    await office.send("Tambah iuran");
    const asked = office.main.getByRole("button", { name: new RegExp(due) }).first();
    await expect(asked).toContainText("Belum dikirim");

    // The school finds the month ready, with only the account left to choose.
    await desk.open();
    await desk.main.getByRole("button", { name: new RegExp(`^Kirim ${due}`) }).click();
    await expect(desk.dialog.getByRole("textbox", { name: "Nominal" })).toHaveValue(/500\.000/);
    await desk.pickAccount("Diambil dari", "Kas kecil");
    await desk.shot("03-sekolah-kirim");
    await desk.send("Kirim uang");
    await expect(
      desk.main.getByRole("button", { name: new RegExp(`${due}.*Menunggu diterima`) }),
    ).toBeVisible();

    // The office does not see the money yet and says why.
    await office.open("/tasks");
    await expect(office.main.getByText("1 transfer perlu diperiksa")).toBeVisible();
    await office.open();
    const came = office.waits(due).filter({ hasText: "Dari SD Contoh Sejahtera" }).first();
    await came.getByRole("button", { name: "Belum masuk" }).click();
    await office.dialog.getByLabel("Alasan").fill("Belum ada di mutasi rekening");
    await office.send("Belum masuk");
    await desk.open();
    const back = desk.waits("Belum ada di mutasi rekening").first();
    await expect(back).toBeVisible();
    await desk.shot("04-sekolah-ditolak");
    await back.getByRole("button", { name: "Batalkan transfer" }).click();
    await desk.dialog.getByLabel("Alasan").fill("Salah rekening tujuan");
    await desk.send("Batalkan transfer");
    await desk.main.getByRole("button", { name: new RegExp(`^Kirim ${due}`) }).click();
    await desk.pickAccount("Diambil dari", "Kas kecil");
    await desk.send("Kirim uang");

    await office.open();
    await came.getByRole("button", { name: "Uang sudah masuk" }).click();
    await office.pickAccount("Masuk ke", "Kas kecil");
    await office.shot("05-kantor-terima");
    await office.send("Uang sudah masuk");
    await expect(asked).toContainText("Lunas");
    await office.shot("06-kantor-lunas");
    await asked.click();
    await office.shot("07-rincian-iuran");
    await office.dialog.getByRole("button", { name: "Hentikan iuran" }).click();
    await office.dialog.getByRole("combobox", { name: "Bulan terakhir" }).press("Enter");
    await office.page.getByRole("option").last().press("Enter");
    await office.send("Hentikan iuran");

    await desk.open();
    await expect(desk.main.getByText("Semua iuran sudah dikirim")).toBeVisible();
    await desk.shot("08-sekolah-lunas");
    // The entry is in the journal, where it cannot be undone apart from its transfer.
    await desk.open("/accounting/journal");
    await expect(desk.main.getByRole("button", { name: new RegExp(due) }).first()).toBeVisible();
    await Promise.all([office, desk].map(({ page }) => page.context().close()));
  });
}
