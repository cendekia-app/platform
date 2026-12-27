import { randomUUID } from "node:crypto";
import { readFileSync } from "node:fs";

import { expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const messages = JSON.parse(
  readFileSync(
    new URL("../../../../../packages/i18n/src/locales/id/finance.json", import.meta.url),
    "utf8",
  ),
) as Record<string, string>;

function msg(key: string, values: Record<string, string> = {}): string {
  const text = messages[key];
  if (!text) throw new Error(`Missing finance message key: ${key}`);
  return text.replaceAll(/\{(\w+)\}/g, (_, name: string) => values[name] ?? "");
}

const press = (page: Page, key: string) =>
  page
    .getByRole("button", { name: msg(key), exact: true })
    .filter({ visible: true })
    .first()
    .click();

for (const [width, amount] of [
  [360, 200_000],
  [1280, 350_000],
] as const) {
  test(`a foundation reads its subscription and tops up its credit at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const rupiah = new RegExp(`Rp\\s?${amount.toLocaleString("id-ID").replaceAll(".", "\\.")}`);
    const shotsDir = process.env.CDK_LIVE_SHOTS;
    let step = 0;
    const shot = async (page: Page, name: string) => {
      step += 1;
      if (!shotsDir) return;
      const file = `${width}-langganan-${String(step).padStart(2, "0")}-${name}.png`;
      await page.screenshot({ path: `${shotsDir}/${file}`, animations: "disabled" });
    };
    const as = async (role: Role, path: string) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15_000);
      await page.goto(`${path}?unit=${unit}`);
      return page;
    };

    // Before the console describes the plan, the period, quota and modules still show.
    const principal = await as("principal", "/configuration/subscription");
    await expect(principal.getByText(msg("prepaid_ends")).first()).toBeVisible();
    await expect(principal.getByText("Keuangan", { exact: false }).first()).toBeVisible();
    await shot(principal, "langganan");
    const console = await asRole(browser, "console", { width });
    await console.goto("/");
    const plan = await console.request.post("/api/v1/billing/console/plans", {
      headers: { "Idempotency-Key": randomUUID() },
      data: {
        code: "core_finance",
        name: "Sekolah Mandiri",
        term: "one_year",
        ratePerStudentMonth: 2500,
        termMultiplierBp: 10_000,
        unitFloorMonth: 0,
        onboardingFee: 0,
      },
    });
    // The second width finds the plan the first one made.
    expect([201, 409]).toContain(plan.status());
    await principal.reload();
    await expect(principal.getByText("Sekolah Mandiri")).toBeVisible();
    await shot(principal, "langganan-paket");

    // The operator asks for credit and gets a reference to quote.
    const operator = await as("operator", "/configuration/credits");
    await expect(operator.getByText(msg("prepaid_threshold")).first()).toBeVisible();
    await shot(operator, "kredit");
    await press(operator, "prepaid_request");
    await operator
      .getByRole("textbox", { name: msg("prepaid_request_amount") })
      .fill(String(amount));
    await shot(operator, "ajukan");
    await press(operator, "prepaid_request_submit");
    await expect(operator.getByText(msg("prepaid_sent"))).toBeVisible();
    await shot(operator, "terkirim");
    await press(operator, "withdrawal_done_close");
    const waiting = operator.getByRole("button", { name: rupiah });
    await expect(waiting).toContainText(msg("prepaid_pending"));
    await waiting.click();
    await expect(operator.getByRole("dialog")).toContainText(/KRD-/);
    await shot(operator, "menunggu");

    // The board reads the same page and may not ask.
    const board = await as("foundation_board", "/configuration/credits");
    await expect(board.getByRole("button", { name: rupiah })).toBeVisible();
    await expect(board.getByRole("button", { name: msg("prepaid_request") })).toHaveCount(0);

    // Cendekia verifies the transfer; only then does the balance rise.
    const pending = await console.request.get("/api/v1/billing/console/top-up-requests");
    const { items } = (await pending.json()) as {
      items: { id: string; amount: number; status: string }[];
    };
    const mine = items.find((item) => item.amount === amount && item.status === "pending");
    if (!mine) throw new Error("the request never reached the console");
    const verified = await console.request.post(
      `/api/v1/billing/console/top-up-requests/${mine.id}/verify`,
      {
        headers: { "Idempotency-Key": randomUUID() },
        data: {
          receivedAmount: amount,
          bankReference: `BANK-${randomUUID().slice(0, 8)}`,
          receivedOn: new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Jakarta" }),
        },
      },
    );
    expect(verified.status()).toBe(200);
    await operator.reload();
    await expect(operator.getByText(msg("prepaid_requests_none"))).toBeVisible();
    await expect(operator.getByRole("listitem").filter({ hasText: rupiah })).toContainText(
      msg("prepaid_topup"),
    );
    await shot(operator, "saldo-bertambah");

    await Promise.all([principal, console, operator, board].map((page) => page.context().close()));
  });
}
