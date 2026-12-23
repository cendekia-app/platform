import { expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

// Runs after the journeys that move money, so the reports have something to say.
for (const width of [360, 1280]) {
  test(`the treasurer and the principal read the savings reports at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const { units } = school();
    const unit = units[0];
    let step = 0;
    const shot = async (page: Page, label: string) => {
      step += 1;
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      await page.screenshot({
        path: `${dir}/${width}-laporan-${String(step).padStart(2, "0")}-${label}.png`,
        animations: "disabled",
      });
    };
    const settled = async (page: Page) => {
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await expect(page.getByRole("status", { name: "Memuat" })).toHaveCount(0);
      await expect(page.getByText(/tidak bisa dimuat|gagal dimuat/i)).toHaveCount(0);
    };

    const treasurer = await asRole(browser, "treasurer", { width });
    treasurer.setDefaultTimeout(15_000);
    await treasurer.goto(`/bookkeeping/reports?unit=${unit}`);
    await expect(treasurer.getByRole("button", { name: /^4A/ })).toBeVisible();
    await shot(treasurer, "unit");

    // From the unit to a class, to one student's lines, and back up the same way.
    await treasurer.getByRole("button", { name: /^4A/ }).click();
    await expect(treasurer.getByRole("heading", { level: 1, name: "4A" })).toBeVisible();
    await expect(treasurer.getByText("Saldo akhir").first()).toBeVisible();
    await shot(treasurer, "kelas");
    const student = treasurer.getByRole("main").getByRole("button", { name: /Rp/ }).first();
    await student.click();
    await expect(treasurer.getByRole("heading", { level: 1, name: "4A" })).toHaveCount(0);
    await settled(treasurer);
    await shot(treasurer, "rekening");
    await treasurer.getByRole("button", { name: "Kembali", exact: true }).click();
    await expect(treasurer.getByRole("heading", { level: 1, name: "4A" })).toBeVisible();
    await treasurer.getByRole("button", { name: "Kembali", exact: true }).click();

    await treasurer.getByRole("combobox", { name: "Periode" }).click();
    await treasurer.getByRole("option", { name: "Pilih tanggal" }).click();
    await settled(treasurer);
    await shot(treasurer, "pilih-tanggal");
    await treasurer.getByRole("tab", { name: "Rekening tidak aktif" }).click();
    await settled(treasurer);
    await shot(treasurer, "tidak-aktif");

    await treasurer.goto(`/bookkeeping/reconciliation?unit=${unit}`);
    await settled(treasurer);
    await shot(treasurer, "rekonsiliasi");
    await treasurer.context().close();

    const principal = await asRole(browser, "principal", { width });
    principal.setDefaultTimeout(15_000);
    await principal.goto(`/?unit=${unit}`);
    await settled(principal);
    await shot(principal, "beranda-kepala");
    await principal.goto(`/bookkeeping/weekly?unit=${unit}`);
    await expect(principal.getByRole("heading", { level: 1, name: /mingguan/i })).toBeVisible();
    await settled(principal);
    await shot(principal, "mingguan");
    await principal.context().close();

    const board = await asRole(browser, "foundation_board", { width });
    board.setDefaultTimeout(15_000);
    await board.goto("/");
    await settled(board);
    await shot(board, "yayasan");
    await board.context().close();
  });
}
