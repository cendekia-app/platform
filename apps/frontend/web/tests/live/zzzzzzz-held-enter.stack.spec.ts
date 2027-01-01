import { type Browser, expect, type Page, type Route, test } from "@playwright/test";

import { bill, headers } from "./fee-fixture";
import { asRole, school } from "./stack";

const payments = "/finance/fee-payments";

/** Presses Enter once and keeps it down, as a leaning hand does: the browser repeats it every 33 ms. */
async function hold(page: Page, during?: () => Promise<unknown>) {
  await page.keyboard.down("Enter");
  await repeat(page, 45);
  await during?.();
  await repeat(page, 10);
  await page.keyboard.up("Enter");
}
async function repeat(page: Page, times: number): Promise<void> {
  if (!times) return;
  await page.waitForTimeout(33);
  await page.keyboard.down("Enter");
  await repeat(page, times - 1);
}

/** The key of every request that the page sends to record money. */
function keysOf(page: Page, path: string) {
  const keys: string[] = [];
  page.on("request", (request) => {
    if (request.method() === "POST" && new URL(request.url()).pathname.endsWith(path))
      keys.push(request.headers()["idempotency-key"] ?? "");
  });
  return keys;
}

async function count(page: Page, path: string) {
  const answer = await page.request.get(`/api/v1/finance/${path}`, {
    headers: headers(school().units[0]),
  });
  expect(answer.status()).toBe(200);
  return ((await answer.json()) as { items: unknown[] }).items.length;
}

/** Ways to lose an answer. The last one records the money first. */
const losses: Record<string, (route: Route) => Promise<void>> = {
  "a busy server": (route) =>
    route.fulfill({
      status: 503,
      contentType: "application/problem+json",
      body: JSON.stringify({ type: "about:blank", title: "Layanan sibuk", status: 503 }),
    }),
  "a dropped connection": (route) => route.abort("connectionreset"),
  "an answer lost after recording": async (route) => {
    expect((await route.fetch()).status()).toBe(201);
    await route.abort("connectionreset");
  },
};

for (const [index, [name, lose]] of Object.entries(losses).entries()) {
  test(`a held Enter sends a class deposit once through ${name}`, async ({ browser }) => {
    test.setTimeout(120_000);
    const teacher = await asRole(browser, "homeroom_teacher", { width: 1280 });
    const treasurer = await asRole(browser, "treasurer", { width: 1280 });
    const path = "/savings/deposits/collective";
    const keys = keysOf(teacher, path);
    const deposits = () => count(treasurer, "savings/deposits?limit=200");
    const before = await deposits();
    await teacher.goto("/finance/savings?unit=" + school().units[0]);
    const amount = teacher.getByRole("textbox", { name: school().students["4A"]![0]!.name });
    const confirm = teacher.getByRole("button", { name: "Konfirmasi setoran" });
    const resend = teacher.getByRole("button", { name: "Kirim ulang" });
    await amount.fill(String(1000 + index));
    await teacher.route("**" + path, lose);

    // The press that opens the check never answers it too, from the field or from the button.
    await amount.focus();
    await hold(teacher);
    await expect(confirm).toBeVisible();
    expect(keys).toHaveLength(0);
    await teacher.getByRole("button", { name: "Ubah" }).click();
    await teacher.getByRole("button", { name: "Simpan setoran" }).focus();
    await hold(teacher);
    await expect(confirm).toBeVisible();
    expect(keys).toHaveLength(0);

    // A new press confirms and sends once, however long it lasts.
    await amount.focus();
    await hold(teacher, () => expect(resend).toBeVisible());
    expect(keys).toHaveLength(1);
    expect(keys[0]).toBeTruthy();

    // Sending again takes a press of its own and keeps the key.
    await resend.focus();
    await hold(teacher, () => expect(resend).toBeEnabled());
    expect(keys).toHaveLength(2);
    await teacher.unroute("**" + path);
    await resend.focus();
    await hold(teacher, () =>
      expect(teacher.getByRole("region", { name: "Struk setoran terakhir" })).toBeVisible(),
    );
    expect(keys).toEqual([keys[0], keys[0], keys[0]]);
    expect(await deposits()).toBe(before + 1);
    await Promise.all([teacher.context().close(), treasurer.context().close()]);
  });
}

test("a held Enter never confirms a class deposit that the server would record", async ({
  browser,
}) => {
  test.setTimeout(120_000);
  const teacher = await asRole(browser, "homeroom_teacher", { width: 1280 });
  const treasurer = await asRole(browser, "treasurer", { width: 1280 });
  const keys = keysOf(teacher, "/savings/deposits/collective");
  const deposits = () => count(treasurer, "savings/deposits?limit=200");
  const before = await deposits();
  await teacher.goto("/finance/savings?unit=" + school().units[0]);
  const amount = teacher.getByRole("textbox", { name: school().students["4A"]![1]!.name });
  const receipt = teacher.getByRole("region", { name: "Struk setoran terakhir" });
  await amount.fill("2000");
  await hold(teacher);
  await expect(teacher.getByRole("button", { name: "Konfirmasi setoran" })).toBeVisible();
  expect(keys).toHaveLength(0);
  expect(await deposits()).toBe(before);
  await hold(teacher, () => expect(receipt).toBeVisible());
  await expect(receipt).toBeVisible();
  expect(keys).toHaveLength(1);
  expect(await deposits()).toBe(before + 1);
  await Promise.all([teacher.context().close(), treasurer.context().close()]);
});

/** A bill of its own for the first pupil of 4A, open at the teller's desk with one rupiah typed. */
async function openDesk(browser: Browser, purpose: string) {
  const unit = school().units[0];
  const child = school().students["4A"]![0]!;
  const treasurer = await asRole(browser, "treasurer", { width: 1280 });
  const principal = await asRole(browser, "principal", { width: 1280 });
  await bill(treasurer, principal, 1280, unit, child.studentId, 100_000, purpose);
  const teller = await asRole(browser, "teller", { width: 1280 });
  const desk = teller.getByRole("main");
  await teller.goto(`/billing/payments?unit=${unit}`);
  await desk.getByRole("searchbox", { name: "Murid" }).fill(child.name);
  await desk.getByRole("button", { name: new RegExp(child.name) }).click();
  const amount = desk.getByRole("textbox", { name: /^Dibayar untuk/ }).first();
  await amount.fill("1");
  return {
    teller,
    amount,
    save: desk.getByRole("button", { name: "Simpan pembayaran" }),
    saved: desk.getByRole("heading", { name: "Pembayaran tersimpan" }),
    failure: desk.getByRole("alert"),
    keys: keysOf(teller, payments),
    // The teller reads the receipts: nobody else sees cash that is not counted yet.
    receipts: () => count(teller, "fee-receipts?limit=200"),
    close: () => Promise.all([treasurer, principal, teller].map((page) => page.context().close())),
  };
}

for (const [index, [name, lose]] of Object.entries(losses).entries()) {
  test(`a held Enter sends a fee payment once through ${name}`, async ({ browser }) => {
    test.setTimeout(120_000);
    const desk = await openDesk(browser, `held_${index}`);
    const { teller, amount, save, saved, failure, keys } = desk;
    const before = await desk.receipts();
    await teller.route("**" + payments, lose);
    await save.focus();
    await hold(teller, () => expect(failure).toBeVisible());
    expect(keys).toHaveLength(1);
    expect(keys[0]).toBeTruthy();
    // Sending again takes a press of its own, from the field or the button, and keeps the key.
    await amount.focus();
    await hold(teller, () => expect(save).toBeEnabled());
    expect(keys).toHaveLength(2);
    await teller.unroute("**" + payments);
    await save.focus();
    await hold(teller, () => expect(saved).toBeVisible());
    expect(keys).toEqual([keys[0], keys[0], keys[0]]);
    expect(await desk.receipts()).toBe(before + 1);
    await desk.close();
  });
}

test("a held Enter records no fee payment after the first answer was lost", async ({ browser }) => {
  test.setTimeout(120_000);
  const desk = await openDesk(browser, "held_back");
  const { teller, amount, save, saved, failure, keys } = desk;
  const before = await desk.receipts();
  // The server is back for the second request, so a repeat would record the money.
  await teller.route("**" + payments, losses["a busy server"]!, { times: 1 });
  await save.focus();
  await hold(teller, () => expect(failure.or(saved)).toBeVisible());
  expect(keys).toHaveLength(1);
  expect(await desk.receipts()).toBe(before);
  await amount.focus();
  await hold(teller, () => expect(saved).toBeVisible());
  await expect(saved).toBeVisible();
  expect(keys).toEqual([keys[0], keys[0]]);
  expect(await desk.receipts()).toBe(before + 1);
  await desk.close();
});

test("a held Enter saves one payment and cannot repeatedly confirm a vault handover", async ({
  browser,
}) => {
  const desk = await openDesk(browser, "held_vault");
  const { teller, save, saved, keys } = desk;
  const before = await desk.receipts();
  await save.focus();
  await hold(teller, () => expect(saved).toBeVisible());
  expect(keys).toHaveLength(1);
  expect(await desk.receipts()).toBe(before + 1);
  const path = "/finance/fee-handovers";
  const offers = keysOf(teller, path);
  await teller.route("**" + path, (route) =>
    route.request().method() === "POST" ? losses["a busy server"]!(route) : route.fallback(),
  );
  await teller.goto("/billing/cash?unit=" + school().units[0]);
  const action = { name: "Setor ke brankas" };
  await teller.getByRole("main").getByRole("button", action).click();
  const dialog = teller.getByRole("alertdialog");
  const confirm = dialog.getByRole("button", action);
  await confirm.focus();
  await hold(teller, () => expect(dialog.getByRole("alert")).toBeVisible());
  expect(offers).toHaveLength(1);
  await confirm.press("Enter");
  await expect.poll(() => offers.length).toBe(2);
  expect(offers[1]).toBe(offers[0]);
  await desk.close();
});

test("a held Enter sends a refused cash transfer once", async ({ browser }) => {
  const treasurer = await asRole(browser, "treasurer", { width: 1280 });
  const path = "/finance/savings/cash-transfers";
  const keys = keysOf(treasurer, path);
  // The seeded safe is empty, so both the accounts and the refusal are made up and no money moves.
  const account = { balance: 500_000, status: "active" };
  const safe = { ...account, id: crypto.randomUUID(), label: "Brankas uji", kind: "safe" };
  const bank = { ...account, id: crypto.randomUUID(), label: "Bank uji", kind: "bank" };
  await treasurer.route("**/savings/custody-accounts*", (route) =>
    route.fulfill({ json: { items: [safe, bank] } }),
  );
  await treasurer.route("**" + path + "*", (route) =>
    route.request().method() === "POST"
      ? route.fulfill({
          status: 422,
          contentType: "application/problem+json",
          json: { type: "about:blank", title: "Uang di kas tidak cukup", status: 422 },
        })
      : route.fallback(),
  );
  await treasurer.goto("/savings/custody?unit=" + school().units[0]);
  await treasurer.getByRole("button", { name: "Catat pemindahan kas" }).click();
  const sheet = treasurer.getByRole("dialog");
  await sheet.getByRole("combobox").first().click();
  await treasurer.getByRole("option", { name: /Brankas uji/ }).click();
  await sheet.getByRole("textbox").first().fill("7000");
  await sheet.getByRole("textbox").last().fill("SLIP-1");
  const save = sheet.getByRole("button", { name: "Catat pemindahan kas" });
  await save.focus();
  await hold(treasurer, () => expect(sheet.getByRole("alert")).toBeVisible());
  expect(keys).toHaveLength(1);
  // A refusal records nothing, so the next press is another request with its own key.
  await save.press("Enter");
  await expect.poll(() => new Set(keys).size).toBe(2);
  await treasurer.context().close();
});
