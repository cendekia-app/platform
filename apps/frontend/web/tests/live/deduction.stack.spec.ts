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
    .getByRole("button", { name: new RegExp(`^${msg(key, { count: "\\d+" })}$`) })
    .filter({ visible: true })
    .first()
    .click();

for (const width of [360, 1280]) {
  test(`a purpose from proposal to the paid supplier at ${width} px`, async ({ browser }) => {
    test.setTimeout(150_000);
    const { units, students, guardianPin } = school();
    const unit = units[0];
    const student = students["4B"]![0]!;
    const purpose = `Buku kegiatan ${width}`;
    const recipient = `Toko Buku ${width}`;

    const shotsDir = process.env.CDK_LIVE_SHOTS;
    let step = 0;
    const shot = async (page: Page, name: string) => {
      step += 1;
      if (!shotsDir) return;
      const file = `${width}-potongan-${String(step).padStart(2, "0")}-${name}.png`;
      await page.screenshot({ path: `${shotsDir}/${file}`, animations: "disabled" });
    };
    const as = async (role: Role, path: string) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15_000);
      await page.goto(`${path}?unit=${unit}`);
      return page;
    };

    // The operator proposes what the money is for.
    const operator = await as("operator", "/savings/purposes");
    await press(operator, "purpose_propose_action");
    await operator.getByLabel(msg("purpose_field_name")).fill(purpose);
    await operator.getByRole("textbox", { name: msg("purpose_field_limit") }).fill("5000");
    await shot(operator, "usul-keperluan");
    await press(operator, "purpose_dialog_submit");
    await expect(operator.getByRole("dialog")).toHaveCount(0);
    await expect(operator.getByText(purpose, { exact: true }).first()).toBeVisible();
    await shot(operator, "keperluan");

    // The principal reads who proposed it and approves.
    const principal = await as("principal", "/approvals");
    await principal.getByRole("button", { name: new RegExp(purpose) }).click();
    await shot(principal, "setujui-keperluan");
    await press(principal, "approvals_action_approve");
    await expect(
      principal.getByText(msg("approval_done_purpose_on", { name: purpose })),
    ).toBeVisible();
    await expect(principal.getByText(msg("approval_next_on"))).toBeVisible();

    // The treasurer asks for it from a whole class; the purpose's cap holds.
    const treasurer = await as("treasurer", "/savings/deductions");
    await press(treasurer, "deduction_request_action");
    await treasurer.getByRole("radio", { name: new RegExp(purpose) }).click();
    await treasurer.getByRole("combobox", { name: msg("deduction_form_class") }).click();
    await treasurer.getByRole("option", { name: /4B/ }).click();
    const amount = treasurer.getByRole("textbox", { name: msg("deduction_form_amount") });
    await amount.fill("6000");
    await expect(treasurer.getByText(/Rp\s?5\.000/).first()).toBeVisible();
    await amount.fill("2000");
    await expect(treasurer.getByRole("region", { name: msg("deduction_preview") })).toBeVisible();
    await shot(treasurer, "minta-potongan");
    await press(treasurer, "deduction_form_submit");
    await expect(treasurer.getByText(msg("deduction_created_next"))).toBeVisible();
    await shot(treasurer, "potongan-terkirim");
    await press(treasurer, "withdrawal_done_close");

    // The guardian enters the PIN at another staff member's desk.
    const teller = await as("teller", "/savings/deductions");
    await teller.getByRole("textbox", { name: msg("deduction_search_placeholder") }).fill(purpose);
    await shot(teller, "daftar-potongan");
    await teller.getByRole("button", { name: new RegExp(student.name) }).click();
    await expect(teller.getByRole("dialog").getByText(purpose).first()).toBeVisible();
    await shot(teller, "detail-potongan");
    await press(teller, "withdrawal_pin_action");
    await press(teller, "withdrawal_pin_hand_device");
    await Array.from(guardianPin).reduce(
      (chain, digit) =>
        chain.then(() => teller.getByRole("button", { name: digit, exact: true }).click()),
      Promise.resolve(),
    );
    await expect(teller.getByText(msg("deduction_done_approved"))).toBeVisible();
    await shot(teller, "potongan-disetujui");

    // The treasurer pays the supplier from what was collected.
    await treasurer.goto(`/savings/purpose-payments?unit=${unit}`);
    await press(treasurer, "purpose_payment_record");
    await treasurer.getByRole("combobox", { name: msg("purpose_payment_field_purpose") }).click();
    await treasurer.getByRole("option", { name: new RegExp(purpose) }).click();
    const paid = treasurer.getByRole("textbox", { name: msg("purpose_payment_field_amount") });
    await paid.fill("9000");
    await expect(treasurer.locator('[data-field="amount"] [aria-invalid="true"]')).toBeVisible();
    await paid.fill("2000");
    const source = treasurer.getByRole("combobox", { name: msg("purpose_payment_field_from") });
    await source.click();
    // Online money waits in a bank account of its own; this purpose was collected in cash.
    await treasurer.getByRole("option").filter({ hasNotText: "Pembayaran daring" }).first().click();
    await treasurer
      .getByRole("textbox", { name: msg("purpose_payment_field_recipient") })
      .fill(recipient);
    await treasurer
      .getByRole("textbox", { name: msg("purpose_payment_field_reference") })
      .fill(`NT-${width}`);
    await shot(treasurer, "catat-pembayaran");
    await press(treasurer, "purpose_payment_submit");
    await expect(treasurer.getByRole("dialog")).toHaveCount(0);
    await expect(treasurer.getByText(recipient).first()).toBeVisible();
    await shot(treasurer, "pembayaran");

    // The principal releases the money.
    await principal.goto(`/approvals?unit=${unit}`);
    await principal.getByRole("button", { name: new RegExp(recipient) }).click();
    await shot(principal, "setujui-pembayaran");
    await press(principal, "approvals_action_approve");
    await expect(principal.getByText(msg("approval_next_payment"))).toBeVisible();
    await shot(principal, "dibayar");

    await Promise.all(
      [operator, principal, treasurer, teller].map((page) => page.context().close()),
    );
  });
}
