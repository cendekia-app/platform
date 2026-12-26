import { expect, test, type Page } from "@playwright/test";

import { asRole, school } from "./stack";

async function capture(page: Page, width: number, state: string) {
  const dir = process.env.CDK_LIVE_SHOTS;
  const before = page.viewportSize();
  if (!dir || !before) return;
  const steps = [false, true].flatMap((dark) =>
    (width === 360 ? [360] : [1440, 1024, 768, 390, 320]).map((size) => ({ size, dark })),
  );
  await steps.reduce(async (prior, { size, dark }) => {
    await prior;
    await page.evaluate((on) => document.documentElement.classList.toggle("dark", on), dark);
    await page.setViewportSize({ width: size, height: 800 });
    await page.waitForTimeout(240);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
    ).toBeLessThanOrEqual(0);
    await page.screenshot({
      path: `${dir}/${state}-${size}-${dark ? "dark" : "light"}.png`,
      animations: "disabled",
    });
  }, Promise.resolve());
  await page.evaluate(() => document.documentElement.classList.remove("dark"));
  await page.setViewportSize(before);
}

const headers = (unit: string) => ({ "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() });
const day = () => new Intl.DateTimeFormat("sv-SE", { timeZone: "Asia/Jakarta" }).format(new Date());

async function bill(
  treasurer: Page,
  principal: Page,
  width: number,
  unit: string,
  student: string,
  amount: number,
) {
  const year = await treasurer.request.get("/api/v1/roster/school-years?limit=5", {
    headers: headers(unit),
  });
  expect(year.status()).toBe(200);
  const {
    items: [{ id, startsOn, endsOn }],
  } = await year.json();
  const plan = await treasurer.request.post("/api/v1/finance/fee-plans", {
    headers: headers(unit),
    data: {
      schoolYearId: id,
      feeCode: `activity_visit_${width}`,
      kind: "activity",
      title: width === 360 ? "Kunjungan museum" : "Kunjungan perpustakaan",
      amount,
      schedule: { opensOn: startsOn, closesOn: endsOn, eligibilityOn: day(), dueOn: day() },
    },
  });
  expect(plan.status()).toBe(201);
  const { id: feePlanId, version } = await plan.json();
  const approved = await principal.request.post(`/api/v1/finance/fee-plans/${feePlanId}/publish`, {
    headers: { ...headers(unit), "If-Match": `"${version}"` },
  });
  expect(approved.ok()).toBeTruthy();
  const preview = await treasurer.request.post("/api/v1/finance/fee-bill-runs/preview", {
    headers: headers(unit),
    data: { feePlanId, occurrence: "once", scopeMode: "students", studentIds: [student] },
  });
  expect(preview.ok()).toBeTruthy();
  const { previewId, previewDigest } = await preview.json();
  const run = await treasurer.request.post("/api/v1/finance/fee-bill-runs", {
    headers: headers(unit),
    data: { feePlanId, occurrence: "once", previewId, previewDigest },
  });
  expect(run.ok()).toBeTruthy();
  const { invoiceIds } = await run.json();
  expect(invoiceIds).toHaveLength(1);
  return invoiceIds[0] as string;
}

for (const width of [360, 1280]) {
  test(`bank statement review, receipt and oversight at ${width} px`, async ({ browser }) => {
    test.setTimeout(300_000);
    const unit = school().units[0];
    const child = school().students["4A"]![width === 360 ? 2 : 3]!;
    const treasurer = await asRole(browser, "treasurer", { width });
    const principal = await asRole(browser, "principal", { width });
    const teller = await asRole(browser, "teller", { width });
    const amount = 120000 + width;
    const last = width === 360 ? "7821" : "7932";
    const label = `Rekening kegiatan sekolah ${width}`;
    const reference = `BANK-${last}`;
    const bank = await principal.request.post("/api/v1/finance/savings/bank-accounts", {
      headers: headers(unit),
      data: { label, bankName: "Bank Contoh", accountNumberLast4: last },
    });
    expect(bank.status()).toBe(201);
    const { id: bankAccountId } = await bank.json();
    const invoiceId = await bill(treasurer, principal, width, unit, child.studentId, amount);
    const credit = { accountLast4: last, receivedOn: day(), reference, amount };
    const denied = await teller.request.post("/api/v1/finance/fee-statements", {
      headers: headers(unit),
      data: { bankAccountId, lines: [credit] },
    });
    expect(denied.status()).toBe(403);
    const path = `/billing/bank-statements?unit=${unit}`;
    await teller.goto(path);
    await expect(teller.getByText("Tidak ditemukan").first()).toBeVisible();
    await treasurer.emulateMedia({ reducedMotion: width === 360 ? "reduce" : "no-preference" });
    await treasurer.goto(path);
    const main = treasurer.getByRole("main");
    const dialog = treasurer.getByRole("dialog");
    const search = main.getByRole("searchbox", { name: "Akhir referensi" });
    await search.fill(last);
    await expect(main.getByText("Tidak ada mutasi yang cocok")).toBeVisible();
    await capture(treasurer, width, "empty");
    await main.getByRole("button", { name: "Impor mutasi" }).click();
    const account = dialog.getByRole("combobox", { name: "Rekening sekolah" });
    await expect(account).toBeVisible();
    if (!(await account.innerText()).includes(label)) {
      await account.click();
      await treasurer.getByRole("option", { name: new RegExp(label) }).click();
    }
    const file = dialog.locator('input[type="file"]');
    const upload = (line: string) =>
      file.setInputFiles({
        name: "mutasi.csv",
        mimeType: "text/csv",
        buffer: Buffer.from(
          `rekening,tanggal,referensi,jumlah\n${last},${day()},${reference},${line}\n`,
        ),
      });
    await upload("-100");
    await dialog.getByRole("button", { name: "Simpan mutasi" }).click();
    await expect(dialog.getByRole("alert")).toContainText("baris 2");
    await capture(treasurer, width, "invalid");
    await upload(`${amount}\n${last},${day()},NEXT-${width},100000000`);
    await capture(treasurer, width, "import");
    await dialog.getByRole("button", { name: "Simpan mutasi" }).click();
    await expect(dialog).toHaveCount(0);
    const row = main.getByRole("button").filter({ hasText: child.name });
    await expect(row).toContainText(child.name);
    await capture(treasurer, width, "review");
    const queue = await treasurer.request.get(
      `/api/v1/finance/fee-statement-lines?suffix=${last}`,
      { headers: headers(unit) },
    );
    const {
      items: [line],
    } = await queue.json();
    expect(line.suggested.id).toBe(invoiceId);
    const wrongRole = await teller.request.post(
      `/api/v1/finance/fee-statement-lines/${line.id}/confirm`,
      {
        headers: { ...headers(unit), "If-Match": `"${line.suggested.version}"` },
        data: { feeInvoiceId: invoiceId, reference, checked: true },
      },
    );
    expect(wrongRole.status()).toBe(403);
    await row.press("Enter");
    await dialog.getByRole("textbox", { name: "Nomor referensi mutasi" }).fill("NOT-THIS");
    await dialog.getByRole("checkbox").press("Space");
    await dialog.getByRole("button", { name: "Catat pembayaran" }).click();
    await expect(dialog.getByRole("alert")).toContainText("Referensi berbeda");
    await expect(dialog.getByRole("checkbox")).toBeChecked();
    await capture(treasurer, width, "refused");
    await dialog.getByRole("textbox", { name: "Nomor referensi mutasi" }).fill(reference);
    await capture(treasurer, width, "confirm");
    await dialog.getByRole("button", { name: "Catat pembayaran" }).click();
    await expect(main.getByRole("heading", { name: "Pembayaran tersimpan" })).toBeVisible();
    await expect(treasurer.getByText("Pastikan dana sudah masuk ke rekening sekolah")).toHaveCount(
      0,
    );
    await capture(treasurer, width, "receipt");
    const receipt = treasurer.waitForEvent("download");
    await main.getByRole("button", { name: "Unduh kuitansi" }).click();
    expect((await receipt).suggestedFilename()).toMatch(/\.pdf$/);
    await main.getByRole("button", { name: "Kembali ke mutasi" }).click();
    await search.fill(last);
    await expect(main.getByText("Tidak ada mutasi yang cocok")).toBeVisible();
    const unresolved = ("NEXT-" + width).slice(-4);
    await search.fill(unresolved);
    await main.getByRole("button").filter({ hasText: label }).click();
    await expect(dialog.getByRole("combobox", { name: "Kelas" })).toBeVisible();
    await expect(dialog.getByRole("searchbox", { name: "Murid" })).toBeVisible();
    await expect(dialog.getByRole("button", { name: "Catat pembayaran" })).toHaveCount(0);
    await capture(treasurer, width, "unresolved");
    await dialog.getByRole("button", { name: "Batal", exact: true }).click();
    await expect(main.getByRole("button").filter({ hasText: label })).toBeFocused();
    const invoice = await treasurer.request.get(`/api/v1/finance/fee-invoices/${invoiceId}`, {
      headers: headers(unit),
    });
    expect((await invoice.json()).balance).toBe(0);
    await principal.goto(path);
    const oversight = principal.getByRole("main");
    await expect(oversight.getByRole("heading", { name: "Mutasi bank" })).toBeVisible();
    await expect(oversight.getByRole("button", { name: "Impor mutasi" })).toHaveCount(0);
    await oversight.getByRole("searchbox", { name: "Akhir referensi" }).fill(last);
    await oversight.getByRole("tab", { name: "Tercatat" }).click();
    await expect(oversight.getByText(new RegExp(label)).first()).toBeVisible();
    await capture(principal, width, "oversight");
    await oversight.getByRole("button", { name: "Ekspor" }).click();
    const download = principal.waitForEvent("download");
    await principal.getByRole("menuitem", { name: "CSV, Tampilan ini" }).click();
    expect((await download).suggestedFilename()).toMatch(/\.csv$/);
    await Promise.all([treasurer, principal, teller].map((page) => page.context().close()));
  });
}
