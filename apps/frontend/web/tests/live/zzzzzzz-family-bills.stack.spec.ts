import { type Browser, expect, type Page, test } from "@playwright/test";

import { openMail, recordConsent } from "./family";
import { asRole, school } from "./stack";

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({
    path: `${dir}/${width}-tagihan-${name}.png`,
    animations: "disabled",
    fullPage: true,
  });
};

/** The office invites the guardian of one child, who signs in with the PIN of the desk. */
async function letGuardianIn(browser: Browser, width: number) {
  const unit = school().units[0];
  const child = school().students["4A"]![width === 360 ? 0 : 1]!;
  const role = width === 360 ? "pay_guardian" : "pay_second_guardian";
  const email = `${role}@example.test`;
  const office = await asRole(browser, "operator", { width: 1280 });
  office.setDefaultTimeout(20_000);
  const open = async () => {
    await office.goto(`/people-data/guardians?unit=${unit}`);
    const search = office.getByRole("textbox", { name: "Cari nama wali" });
    await search.fill(child.guardian);
    await search.press("Enter");
    await office
      .getByRole("button", { name: new RegExp(child.guardian) })
      .first()
      .click();
    await expect(office.getByRole("heading", { name: child.guardian, level: 1 })).toBeVisible();
  };
  await open();
  const card = office.locator('[data-slot="card"]').filter({ hasText: "Akses portal wali" });
  const consent = card.getByRole("link", { name: "Catat persetujuan" });
  const invite = card.getByRole("button", { name: "Undang wali" });
  const end = card.getByRole("button", { name: "Akhiri akses" });
  await expect(consent.or(invite).or(end)).toBeVisible();
  if (await end.isVisible()) {
    await end.click();
    await office.getByRole("dialog").getByRole("button", { name: "Akhiri akses" }).click();
  }
  await expect(consent.or(invite)).toBeVisible();
  if (await consent.isVisible()) {
    await consent.click();
    await recordConsent(office, child.name, "Melihat data anak di portal wali");
    await open();
  }
  await invite.click();
  await office.getByRole("dialog").getByLabel("Email wali").fill(email);
  await office.getByRole("dialog").getByRole("button", { name: "Kirim undangan" }).click();
  await expect(office.getByText("Menunggu", { exact: true }).first()).toBeVisible();
  const { page, link } = await openMail(browser, role, email, width);
  await page.goto(link);
  await page.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
  await page.getByRole("button", { name: "Buka data anak" }).click();
  await expect(page).toHaveURL(/\/my-children$/, { timeout: 20_000 });
  const revoke = async () => {
    await open();
    await card.getByRole("button", { name: "Akhiri akses" }).click();
    await office.getByRole("dialog").getByRole("button", { name: "Akhiri akses" }).click();
    await expect(invite).toBeVisible();
    await office.context().close();
  };
  return { page, child, revoke };
}

/** Cendekia's staff switch what guardians see of fees at the first school. */
async function showFees(browser: Browser, enabled: boolean) {
  const staff = await asRole(browser, "console", { width: 1280 });
  const base = "/api/v1/entitlement/console/flag-values";
  type Value = { id: string; key: string; unitId?: string; version: number };
  const find = async (cursor = ""): Promise<Value> => {
    const answer = await staff.request.get(`${base}?limit=200${cursor && `&cursor=${cursor}`}`);
    expect(answer.status()).toBe(200);
    const page = (await answer.json()) as { items: Value[]; nextCursor?: string };
    const found = page.items.find(
      (item) => item.key === "finance.guardian_fee_web" && item.unitId === school().units[0],
    );
    if (found) return found;
    if (!page.nextCursor) throw new Error("The school has no value for the switch");
    return find(page.nextCursor);
  };
  const value = await find();
  const saved = await staff.request.patch(`${base}/${value.id}`, {
    headers: { "If-Match": `"${value.version}"` },
    data: { enabled, reason: "Uji tampilan portal wali" },
  });
  expect(saved.status()).toBe(200);
  await staff.context().close();
}

for (const width of [360, 1280]) {
  test(`a guardian reads about fees only where the school shows them, at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(300_000);
    const { page, child, revoke } = await letGuardianIn(browser, width);
    const card = page.getByRole("region", { name: "Tagihan sekolah" });
    const navigation = page.getByRole("navigation", { name: child.name });
    const tab = navigation.getByRole("link", { name: "Tagihan" });
    const afterBalance = async (name: string) => {
      await navigation.getByRole("link", { name: "Saldo" }).focus();
      await page.keyboard.press("Tab");
      await expect(navigation.getByRole("link", { name })).toBeFocused();
    };
    const loaded = async () => {
      await expect(page.getByRole("heading", { name: child.name, level: 1 })).toBeVisible();
      await expect(page.getByRole("region", { name: "Tabungan" })).toBeVisible();
    };
    const nothing = async () => {
      await expect(card).toHaveCount(0);
      await expect(tab).toHaveCount(0);
      expect(await page.getByRole("main").ariaSnapshot()).not.toMatch(/tagihan/i);
      expect(await page.locator("main").innerText()).not.toMatch(/tagihan/i);
    };
    const bills = "**/api/v1/finance/family/bills*";
    const down = () =>
      page.route(bills, (route) =>
        route.fulfill({
          status: 503,
          contentType: "application/problem+json",
          body: JSON.stringify({ type: "about:blank", title: "Layanan sibuk", status: 503 }),
        }),
      );

    // The server remembers a switch for a while, so wait until it answers with the new value.
    const { items } = (await (await page.request.get("/api/v1/access/my-children")).json()) as {
      items: { id: string }[];
    };
    expect(items).toHaveLength(1);
    const childId = items[0]!.id;
    const read = () =>
      page.request.get("/api/v1/finance/family/bills", {
        headers: { "X-Child-ID": childId },
      });
    const answers = (status: number) =>
      expect
        .poll(async () => (await read()).status(), { timeout: 90_000, intervals: [5_000] })
        .toBe(status);

    // The school shows fees, and a later failure keeps the part with a way to try again.
    await expect(card).toBeVisible();
    await expect(tab).toBeVisible();
    await afterBalance("Tagihan");
    await shot(page, width, "1-dibuka");
    await down();
    await page.clock.install();
    await page.clock.fastForward(31_000);
    await page.evaluate(() => {
      document.dispatchEvent(new Event("visibilitychange"));
      window.dispatchEvent(new Event("visibilitychange"));
    });
    await page.clock.runFor(10_000);
    const retry = card.getByRole("button", { name: "Muat ulang" });
    await expect(retry).toBeVisible();
    await expect(tab).toBeVisible();
    await shot(page, width, "2-gagal-setelah-dibuka");
    await page.unroute(bills);
    await retry.click();
    await expect(retry).toHaveCount(0);
    await expect(card).toBeVisible();

    // The same failure before any confirmation says nothing about fees.
    await down();
    const failures: number[] = [];
    page.on("response", (answer) => {
      if (answer.url().includes("/finance/family/bills")) failures.push(answer.status());
    });
    await page.reload();
    await page.clock.resume();
    await loaded();
    await expect.poll(() => failures.length, { timeout: 20_000 }).toBe(3);
    await nothing();
    await afterBalance("Presensi");
    await shot(page, width, "3-gagal-sebelum-dibuka");
    await page.unroute(bills);

    // The school switches fees off for guardians: the real refusal, asked once.
    await showFees(browser, false);
    try {
      await answers(403);
      failures.length = 0;
      await page.reload();
      await loaded();
      await page.waitForTimeout(4_000);
      expect(failures).toEqual([403]);
      await nothing();
      await afterBalance("Presensi");
      await shot(page, width, "4-ditutup");

      // An address that points at the bills gets the ordinary empty card.
      await page.goto("about:blank");
      await page.goto("/my-children#child-bills");
      await loaded();
      await expect(page.getByText("Belum ada data yang bisa ditampilkan")).toBeVisible();
      await nothing();
      await afterBalance("Presensi");
      await shot(page, width, "5-tautan-langsung");
    } finally {
      await showFees(browser, true);
      await answers(200);
    }
    await page.reload();
    await expect(card).toBeVisible();
    await revoke();
    expect((await read()).status()).toBe(404);
    await page.goto("about:blank");
    await page.goto(`/my-children/${childId}#child-bills`);
    await expect(page.getByText("Belum ada data yang bisa ditampilkan")).toBeVisible();
    await expect(page.getByRole("heading", { name: child.name, level: 1 })).toHaveCount(0);
    await nothing();
    await page.context().close();
  });
}
