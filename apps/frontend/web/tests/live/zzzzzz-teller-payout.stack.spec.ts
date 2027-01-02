import { type APIRequestContext, type Browser, expect, type Page, test } from "@playwright/test";

import { enrolForPosting } from "./posting-day";
import { asRole, type Role, school } from "./stack";

const savings = "/api/v1/finance/savings";

test.beforeAll(async ({ browser }) => enrolForPosting(browser, { "4A": [3, 4], "4B": [0, 3, 4] }));

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-pembagian-${name}.png`, animations: "disabled" });
};

for (const [index, width] of [360, 1280].entries()) {
  test(`savings go back to the guardians at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const { units, students, guardianPin } = school();
    const unit = units[0];
    // Other journeys leave requests waiting for a PIN on the first pupils and on the whole class. Those hold a payout
    // until the school cancels them.
    const pupil = students["4B"]![index + 3]!;
    const leaver = students["4A"]![index + 3]!;
    const url = `/savings/payouts?unit=${unit}`;
    const headers = { "X-Unit-ID": unit };

    // What is counted into the safe is part of the balance. The last deposit stays with the teller, who pays out from
    // that cash.
    const teller = await as(browser, "teller", width);
    const treasurer = await as(browser, "treasurer", width);
    await cancelDeductions(treasurer.request, unit, pupil.accountId);
    await deposit(teller.request, unit, pupil.accountId, 75_000);
    await deposit(teller.request, unit, leaver.accountId, 60_000);
    await count(teller.request, treasurer.request, unit);
    await deposit(teller.request, unit, leaver.accountId, 400_000);

    // The treasurer plans today for one class.
    const plan = treasurer.getByRole("dialog");
    await treasurer.goto(url);
    await button(treasurer, "Rencanakan pembagian").click();
    await plan.getByRole("button", { name: /^Hari pembagian/ }).click();
    await treasurer.locator('button[aria-current="date"]').click();
    await plan.getByRole("checkbox", { name: "4B" }).click();
    await shot(treasurer, width, "1-rencana");
    await plan.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await expect(plan).toHaveCount(0);
    await treasurer.getByRole("button", { name: /Menunggu/ }).click();
    await expect(plan.getByText("Budi Bendahara")).toBeVisible();
    await expect(plan.getByRole("button", { name: "Setujui" })).toHaveCount(0);

    // Nobody can be paid before the principal agrees.
    await teller.goto(url);
    await expect(teller.getByRole("button", { name: "Rencanakan pembagian" })).toHaveCount(0);
    await expect(line(teller, pupil.name)).toHaveCount(0);

    const principal = await as(browser, "principal", width);
    await principal.goto(`/approvals?unit=${unit}`);
    await expect(principal.getByText("1 menunggu keputusan").first()).toBeVisible();
    await shot(principal, width, "2-menunggu");
    await principal.getByRole("link", { name: "Buka Pembagian Tabungan" }).click();
    await principal.getByRole("button", { name: /Menunggu/ }).click();
    await shot(principal, width, "2-persetujuan");
    await principal.getByRole("dialog").getByRole("button", { name: "Setujui" }).click();
    await expect(principal.getByRole("dialog").getByText("Berjalan")).toBeVisible();

    // The teller hands the whole balance to the guardian, who types their own PIN. The answer to the payment is lost
    // once: the screen finds the payment instead of paying twice.
    const before = await balance(teller.request, unit, pupil.accountId);
    expect(before).toBeGreaterThanOrEqual(75_000);
    const desk = teller.getByRole("dialog");
    await teller.goto(url);
    await line(teller, pupil.name).click();
    await expect(desk.getByText("Seluruh saldo")).toBeVisible();
    await shot(teller, width, "3-bayar");
    await confirm(teller);
    await shot(teller, width, "4-wali");
    await desk.getByRole("button", { name: "Serahkan ke wali" }).click();
    await teller.keyboard.type("000000", { delay: 20 });
    await expect(desk.getByText(/Sisa percobaan/)).toBeVisible();
    await teller.route(
      `**${savings}/payouts`,
      async (route) => {
        await route.fetch();
        await route.abort();
      },
      { times: 1 },
    );
    await teller.keyboard.type(guardianPin, { delay: 20 });
    await expect(desk.getByText("Tabungan dibayarkan")).toBeVisible();
    await shot(teller, width, "5-dibayar");
    const download = teller.waitForEvent("download");
    await desk.getByRole("button", { name: "Cetak kuitansi" }).click();
    expect((await download).suggestedFilename()).toMatch(/\.pdf$/);
    await desk.getByRole("button", { name: "Kembali ke daftar" }).click();
    await expect(line(teller, pupil.name)).toHaveCount(0);
    expect(await balance(teller.request, unit, pupil.accountId)).toBe(0);

    // Ending the day leaves what nobody collected where it was.
    await treasurer.goto(url);
    await treasurer
      .getByRole("button", { name: /Berjalan/ })
      .first()
      .click();
    await plan.getByRole("button", { name: "Akhiri pembagian" }).click();
    await treasurer
      .getByRole("alertdialog")
      .getByRole("button", { name: "Akhiri pembagian" })
      .click();
    await expect(plan.getByText("Selesai")).toBeVisible();
    await shot(treasurer, width, "6-selesai");

    // A pupil who leaves waits in the list without any plan. The uncounted deposit holds it until the treasurer counts.
    const operator = await as(browser, "operator", width);
    const record = await operator.request.get(`/api/v1/people/students/${leaver.studentId}`, {
      headers,
    });
    const left = await operator.request.post(
      `/api/v1/people/students/${leaver.studentId}/withdraw`,
      {
        headers: { ...headers, "If-Match": `"${(await record.json()).version}"` },
        data: { reason: "moved_away", effectiveOn: today() },
      },
    );
    expect(left.ok(), await left.text()).toBe(true);
    await expect(async () => {
      await teller.goto(url);
      await expect(line(teller, leaver.name)).toContainText("Setoran menunggu", { timeout: 2_000 });
    }).toPass({ timeout: 30_000 });
    await line(teller, leaver.name).click();
    await expect(desk.getByRole("alert")).toContainText("belum dihitung bendahara");
    await expect(desk.getByRole("button", { name: "Konfirmasi PIN wali" })).toHaveCount(0);
    await shot(teller, width, "7-tertahan");

    // Earlier journeys pay money out of the same safe, and it cannot pay what it does not hold.
    await deposit(teller.request, unit, students["4B"]![0]!.accountId, 200_000);
    await count(teller.request, treasurer.request, unit);
    await treasurer.goto(url);
    await line(treasurer, leaver.name).click();
    await confirm(treasurer);
    await plan.getByRole("button", { name: "Serahkan ke wali" }).click();
    await treasurer.keyboard.type(guardianPin, { delay: 20 });
    await expect(plan.getByText(/Rekening ditutup/)).toBeVisible();
    await shot(treasurer, width, "8-ditutup");

    for (const page of [teller, treasurer, principal, operator]) {
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        width,
      );
      await page.context().close();
    }
  });
}

const as = async (browser: Browser, role: Role, width: number) => {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  return page;
};

const today = () => new Date().toLocaleDateString("sv-SE", { timeZone: "Asia/Jakarta" });

const button = (page: Page, name: string) =>
  page.getByRole("main").getByRole("button", { name }).filter({ visible: true });

const line = (page: Page, name: string) =>
  page.getByRole("main").getByRole("button", { name: new RegExp(name) });

async function confirm(page: Page) {
  await page.getByRole("dialog").getByRole("button", { name: "Konfirmasi PIN wali" }).click();
  await expect(page.getByRole("dialog").getByRole("button", { name: "Wali menolak" })).toHaveCount(
    0,
  );
}

async function deposit(
  request: APIRequestContext,
  unit: string,
  accountId: string,
  amount: number,
) {
  const saved = await request.post(`${savings}/deposits/teller`, {
    headers: { "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() },
    data: { accountId, amount },
  });
  expect(saved.ok(), await saved.text()).toBe(true);
}

async function cancelDeductions(request: APIRequestContext, unit: string, account: string) {
  const headers = { "X-Unit-ID": unit };
  const list = await request.get(
    `${savings}/deductions?status=pending_approval&accountId=${account}`,
    { headers },
  );
  expect(list.ok(), await list.text()).toBe(true);
  for (const { id, version } of (await list.json()).items as { id: string; version: number }[]) {
    const done = await request.post(`${savings}/deductions/${id}/cancel`, {
      headers: { ...headers, "If-Match": `"${version}"` },
      data: { reason: "Tabungan dibagikan" },
    });
    expect(done.ok(), await done.text()).toBe(true);
  }
}

async function balance(request: APIRequestContext, unit: string, account: string) {
  const answer = await request.get(`${savings}/accounts/${account}`, {
    headers: { "X-Unit-ID": unit },
  });
  return ((await answer.json()) as { balance: number }).balance;
}

/** The teller hands over all their cash and the treasurer counts it into the safe. */
async function count(teller: APIRequestContext, treasurer: APIRequestContext, unit: string) {
  const headers = () => ({ "X-Unit-ID": unit, "Idempotency-Key": crypto.randomUUID() });
  const held = await teller.get(`${savings}/custody-accounts?kind=staff`, { headers: headers() });
  const [cash] = (await held.json()).items as { id: string; balance: number }[];
  const sent = await teller.post(`${savings}/handovers`, {
    headers: headers(),
    data: { custodyAccountId: cash!.id },
  });
  expect(sent.ok(), await sent.text()).toBe(true);
  const handover = (await sent.json()) as { id: string; version: number };
  const counted = await treasurer.post(`${savings}/handovers/${handover.id}/count`, {
    headers: { ...headers(), "If-Match": `"${handover.version}"` },
    data: { countedAmount: cash!.balance },
  });
  expect(counted.ok(), await counted.text()).toBe(true);
}
