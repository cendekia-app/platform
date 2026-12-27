import { expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

const today = () => new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Jakarta" });

// The seed holds an agreement for September to 14 December 2026; each width bills a month of its own.
for (const [width, month, name] of [
  [360, "2026-09-01", "September 2026"],
  [1280, "2026-10-01", "Oktober 2026"],
] as const) {
  test(`Cendekia bills ${name} and the school follows its payment at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(150_000);
    const unit = school().units[0];
    let step = 0;
    const shot = async (page: Page, label: string) => {
      step += 1;
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      const file = `${width}-tagihan-cendekia-${String(step).padStart(2, "0")}-${label}.png`;
      await page.screenshot({ path: `${dir}/${file}`, animations: "disabled" });
    };

    // The console works out the month, sees the amount and issues exactly that.
    const console = await asRole(browser, "console", { width });
    await console.goto("/");
    const api = "/api/v1/billing/console";
    const agreements = (await (
      await console.request.get("/api/v1/entitlement/console/agreements?limit=200")
    ).json()) as { items: { id: string; reference: string }[] };
    const agreement = agreements.items.find(({ reference }) => reference === "PKS/CDK/2026/000");
    if (!agreement) throw new Error("the seeded agreement is missing");
    const months = `fromMonth=${month}&toMonth=${month}`;
    const preview = (await (
      await console.request.get(`${api}/agreements/${agreement.id}/invoice-preview?${months}`)
    ).json()) as { total: number; lines: { kind: string }[] };
    expect(preview.lines.map(({ kind }) => kind)).toContain("floor");
    const post = (path: string, data: object) =>
      console.request.post(api + path, {
        headers: { "Idempotency-Key": crypto.randomUUID() },
        data,
      });
    const issued = await post("/invoices", {
      agreementId: agreement.id,
      fromMonth: month,
      toMonth: month,
      dueOn: today(),
      total: preview.total,
    });
    expect(issued.status()).toBe(201);
    const invoice = (await issued.json()) as { id: string; number: string };
    const pay = async (amount: number) => {
      const bankReference = `TRF-${crypto.randomUUID().slice(0, 8)}`;
      const paid = await post(`/invoices/${invoice.id}/payments`, {
        amount,
        receivedOn: today(),
        bankReference,
      });
      expect(paid.status()).toBe(200);
      return bankReference;
    };
    const first = await pay(100_000);

    // The principal sees what is left first, and how it came about.
    const principal = await asRole(browser, "principal", { width });
    principal.setDefaultTimeout(15_000);
    await principal.goto(`/subscription/invoices?unit=${unit}`);
    const row = principal.getByRole("button", { name: new RegExp(invoice.number) });
    await expect(row).toContainText(name);
    await expect(row).toContainText((preview.total - 100_000).toLocaleString("id-ID"));
    await shot(principal, "daftar");
    await row.click();
    await expect(principal.getByText(/Rata-rata 10 murid/)).toBeVisible();
    await expect(principal.getByText(first)).toBeVisible();
    await shot(principal, "rincian");
    const spill = await principal.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    );
    expect(spill).toBeLessThanOrEqual(0);

    // Once the rest arrives nothing is due for this invoice any more.
    await pay(preview.total - 100_000);
    await principal.getByRole("button", { name: "Kembali ke daftar tagihan" }).click();
    await expect(row).toBeVisible();
    // The address follows the click a moment later, and a reload reads the address.
    await expect(principal).not.toHaveURL(/[?&]invoice=/);
    await principal.reload();
    await expect(row).toContainText("Lunas");
    await shot(principal, "lunas");

    // The board reads it too; the operator does not deal with Cendekia's invoices.
    const board = await asRole(browser, "foundation_board", { width });
    await board.goto(`/subscription/invoices?unit=${unit}`);
    await expect(board.getByRole("button", { name: new RegExp(invoice.number) })).toBeVisible();
    const operator = await asRole(browser, "operator", { width });
    await operator.goto(`/?unit=${unit}`);
    const refused = await operator.request.get(`/api/v1/billing/invoices/${invoice.id}`, {
      headers: { "X-Unit-ID": unit },
    });
    expect(refused.status()).toBe(403);
    await Promise.all([console, principal, board, operator].map((page) => page.context().close()));
  });
}
