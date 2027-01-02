import { readFileSync } from "node:fs";

import { expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

const financeMessages = JSON.parse(
  readFileSync(
    new URL("../../../../../packages/i18n/src/locales/id/finance.json", import.meta.url),
    "utf8",
  ),
) as Record<string, string>;

function msg(key: string): string {
  const value = financeMessages[key];
  if (!value) throw new Error(`Missing finance message key: ${key}`);
  return value;
}

for (const [index, width] of [360, 1280].entries()) {
  test(`withdrawal desk flow with PIN, maker-checker and idempotent retries at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const { units, students, guardianPin } = school();
    const unit = units[0];
    const student = students["4B"]?.[index + 1];
    if (!student) throw new Error("4B has no student at index " + String(index + 1));

    const shotsDir = process.env.CDK_LIVE_SHOTS;
    const shot = (page: Page, name: string) =>
      shotsDir
        ? page.screenshot({ path: `${shotsDir}/${width}-${name}.png`, animations: "disabled" })
        : Promise.resolve();

    const treasurer = await asRole(browser, "treasurer", { width });
    treasurer.setDefaultTimeout(15_000);
    await treasurer.goto("/savings/withdrawals?unit=" + unit);
    await expect(treasurer.getByRole("heading", { name: "Penarikan" }).first()).toBeVisible();
    await expect(
      treasurer.getByRole("tablist", { name: msg("withdrawal_filter_label") }),
    ).toBeVisible();
    await shot(treasurer, "01-list");

    // Record a withdrawal as treasurer.
    await treasurer
      .getByRole("button", { name: msg("withdrawal_record") })
      .filter({ visible: true })
      .click();
    await treasurer.getByLabel(msg("withdrawal_search_student")).fill(student.name);
    await treasurer.getByRole("button", { name: new RegExp(student.name) }).click();
    await treasurer.getByRole("button", { name: msg("withdrawal_form_submit") }).click();
    await expect(treasurer.getByText(msg("withdrawal_need_amount"))).toBeVisible();
    await treasurer.getByRole("textbox", { name: msg("withdrawal_form_amount") }).fill("10000");
    await shot(treasurer, "02-form");
    await treasurer.getByRole("button", { name: msg("withdrawal_form_submit") }).click();
    await expect(treasurer.getByText(msg("withdrawal_next_desk"))).toBeVisible();
    await shot(treasurer, "03-recorded");

    // Recorder opens their own request: maker-checker forbids running the PIN step.
    await treasurer.getByRole("button", { name: msg("withdrawal_open_request") }).click();
    await expect(treasurer.getByText(msg("withdrawal_same_requester_note"))).toBeVisible();
    await expect(treasurer.getByRole("button", { name: msg("withdrawal_pin_action") })).toHaveCount(
      0,
    );
    await shot(treasurer, "04-requester");

    // Another staff member (teller) runs the desk PIN step.
    const teller = await asRole(browser, "teller", { width });
    teller.setDefaultTimeout(15_000);
    await teller.goto("/savings/withdrawals?unit=" + unit);
    await teller.getByRole("button", { name: new RegExp(student.name) }).click();
    await expect(teller.getByRole("dialog").getByText("Budi Bendahara")).toBeVisible();
    await shot(teller, "05-detail");
    await teller.getByRole("button", { name: msg("withdrawal_pin_action") }).click();
    await expect(teller.getByText(msg("withdrawal_authority_unknown"))).toBeVisible();
    await shot(teller, "06-review");
    await teller.getByRole("button", { name: msg("withdrawal_pin_hand_device") }).click();
    const enterPin = (digits: string) =>
      Array.from(digits).reduce(
        (chain, digit) =>
          chain.then(() => teller.getByRole("button", { name: digit, exact: true }).click()),
        Promise.resolve(),
      );
    await enterPin("000000");
    await expect(teller.locator('[data-invalid="true"]')).toHaveCount(1, { timeout: 15_000 });
    await expect(teller.getByText(/Sisa percobaan:/)).toBeVisible({ timeout: 15_000 });
    await shot(teller, "07-wrong-pin");

    // Unknown outcome when the approval request never reaches the server: retry with same key succeeds.
    await teller.route("**/approve", (route) => route.abort(), { times: 1 });
    await enterPin(guardianPin);
    await expect(teller.getByText(msg("withdrawal_unknown_title"))).toBeVisible({
      timeout: 15_000,
    });
    await shot(teller, "08-unknown");
    await enterPin(guardianPin);
    await expect(teller.getByText(msg("withdrawal_done_paid"))).toBeVisible({ timeout: 15_000 });
    await shot(teller, "09-paid");

    const download = teller.waitForEvent("download");
    await teller.getByRole("button", { name: msg("withdrawal_print_receipt") }).click();
    expect((await download).suggestedFilename()).toMatch(/\.pdf$/);

    // Lost response after server committed the save: form stays open and retries with the same key.
    await treasurer.goto("/savings/withdrawals?unit=" + unit);
    await treasurer
      .getByRole("button", { name: msg("withdrawal_record") })
      .filter({ visible: true })
      .click();
    await treasurer.getByLabel(msg("withdrawal_search_student")).fill(student.name);
    await treasurer.getByRole("button", { name: new RegExp(student.name) }).click();
    await treasurer.getByRole("textbox", { name: msg("withdrawal_form_amount") }).fill("5000");
    await treasurer.route(
      "**/withdrawals",
      async (route) => {
        if (route.request().method() !== "POST") return route.fallback();
        await route.fetch();
        return route.abort();
      },
      { times: 1 },
    );
    const keys: string[] = [];
    treasurer.on("request", (req) => {
      if (req.method() === "POST" && req.url().endsWith("/withdrawals")) {
        const key = req.headers()["idempotency-key"];
        if (key) keys.push(key);
      }
    });
    await treasurer.getByRole("button", { name: msg("withdrawal_form_submit") }).click();
    const retry = treasurer.getByRole("button", { name: msg("cash_retry") });
    await expect(retry).toBeVisible();
    await treasurer.keyboard.press("Escape");
    await expect(
      treasurer.getByRole("button", { name: msg("withdrawal_form_cancel") }),
    ).toBeDisabled();
    await shot(treasurer, "10-unresolved-save");
    await retry.click();
    await expect(treasurer.getByText(msg("withdrawal_next_desk"))).toBeVisible();
    expect(keys).toHaveLength(2);
    expect(keys[1]).toBe(keys[0]);

    // Lost response after server paid the approval: screen discovers it went through.
    await teller.goto("/savings/withdrawals?unit=" + unit);
    await expect(teller.getByRole("button", { name: new RegExp(student.name) })).toHaveCount(1);
    await teller.getByRole("button", { name: new RegExp(student.name) }).click();
    await teller.getByRole("button", { name: msg("withdrawal_pin_action") }).click();
    await teller.getByRole("button", { name: msg("withdrawal_pin_hand_device") }).click();
    await teller.route(
      "**/approve",
      async (route) => {
        await route.fetch();
        await route.abort();
      },
      { times: 1 },
    );
    await enterPin(guardianPin);
    await expect(teller.getByText(msg("withdrawal_done_paid"))).toBeVisible({ timeout: 15_000 });

    if (shotsDir && width === 1280) {
      await captureGuideMatrix(treasurer, unit, shotsDir);
    }

    await Promise.all([treasurer.context().close(), teller.context().close()]);
  });
}

async function captureGuideMatrix(page: Page, unit: string, shotsDir: string) {
  await page.goto("/savings/withdrawals?unit=" + unit);
  await expect(page.getByRole("tablist", { name: msg("withdrawal_filter_label") })).toBeVisible();
  // Switch to Sah tab so the list shows real paid rows at every viewport.
  await page.getByRole("tab", { name: new RegExp(msg("withdrawal_filter_approved")) }).click();
  const widths = [1440, 1024, 768, 390, 320];
  const steps = (["light", "dark"] as const).flatMap((theme) =>
    widths.map((w) => async () => {
      await page.evaluate((mode) => {
        document.documentElement.classList.toggle("dark", mode === "dark");
      }, theme);
      await page.setViewportSize({ width: w, height: w < 640 ? 780 : 800 });
      await page.screenshot({
        path: `${shotsDir}/live-${w}-${theme}.png`,
        animations: "disabled",
      });
    }),
  );
  await steps.reduce((chain, step) => chain.then(step), Promise.resolve());
}
