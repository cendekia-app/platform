import { expect, test, type Browser } from "@playwright/test";

import { openMail, recordConsent } from "./family";
import { bill, capture, headers } from "./fee-fixture";
import { settlement } from "./settlement";
import { asRole, school } from "./stack";

async function family(
  browser: Browser,
  width: number,
  unit: string,
  child: { name: string; guardian: string },
) {
  const role = width === 360 ? "pay_guardian" : "pay_second_guardian";
  const email = `${role}@example.test`;
  const office = await asRole(browser, "operator", { width });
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
  await card.getByRole("link", { name: "Catat persetujuan" }).click();
  await recordConsent(office, child.name, "Melihat data anak di portal wali");
  await open();
  await card.getByRole("button", { name: "Undang wali" }).click();
  const box = office.getByRole("dialog");
  await box.getByLabel("Email wali").fill(email);
  await box.getByRole("button", { name: "Kirim undangan" }).click();
  await expect(office.getByText("Menunggu", { exact: true }).first()).toBeVisible();
  const { page, link } = await openMail(browser, role, email, width);
  await page.goto(link);
  await page.getByLabel("PIN 6 angka dari loket sekolah").fill(school().guardianPin);
  await page.getByRole("button", { name: "Buka data anak" }).click();
  await expect(page).toHaveURL(/\/my-children$/, { timeout: 20_000 });
  async function revoke() {
    await open();
    await card.getByRole("button", { name: "Akhiri akses" }).click();
    await box.getByRole("button", { name: "Akhiri akses" }).click();
    await expect(office.getByRole("button", { name: "Undang wali" })).toBeVisible();
    await office.context().close();
  }
  return { guardian: page, revoke };
}

for (const width of [360, 1280]) {
  test(`guardian online payment at ${width} px`, async ({ browser }) => {
    test.setTimeout(300_000);
    const unit = school().units[0];
    const child = school().students["4A"]![width === 360 ? 2 : 3]!;
    const treasurer = await asRole(browser, "treasurer", { width });
    const principal = await asRole(browser, "principal", { width });
    const { guardian, revoke } = await family(browser, width, unit, child);
    await guardian.emulateMedia({ reducedMotion: "reduce" });
    const card = guardian.getByRole("region", { name: "Tagihan sekolah" });
    await expect(card).toBeVisible();
    if ((await card.getByRole("listitem").count()) === 0)
      await expect(card).toContainText("Belum ada tagihan");
    await capture(guardian, width, "empty");
    const amount = 130000 + width;
    const id = await bill(treasurer, principal, width, unit, child.studentId, amount, "online");
    const forged = await guardian.request.post(
      `/api/v1/finance/gateway-webhooks/${crypto.randomUUID()}`,
      { data: {} },
    );
    expect(forged.status()).toBe(401);
    const denied = await guardian.request.get("/api/v1/finance/gateway-payments", {
      headers: headers(unit),
    });
    expect(denied.status()).toBe(403);
    await guardian.reload();
    const row = card
      .getByRole("listitem")
      .filter({ hasText: /Kunjungan/ })
      .filter({ has: guardian.getByRole("button", { name: "Pilih cara bayar" }) })
      .first();
    await row.getByRole("button", { name: "Pilih cara bayar" }).click();
    const dialog = guardian.getByRole("dialog");
    await dialog.getByRole("radio", { name: "QRIS" }).check();
    await capture(guardian, width, "choice");
    const issued = guardian.waitForResponse(
      (r) => r.url().endsWith("/collection-instructions") && r.request().method() === "POST",
    );
    await dialog.getByRole("button", { name: "Lihat petunjuk" }).click();
    expect((await issued).status()).toBe(201);
    await expect(dialog.getByRole("img", { name: /Kode QR/ })).toBeVisible();
    await capture(guardian, width, "qr");
    await dialog.getByRole("button", { name: "Ganti cara bayar" }).click();
    await dialog.getByRole("radio", { name: "Virtual account" }).check();
    const created = guardian.waitForResponse(
      (r) => r.url().endsWith("/collection-instructions") && r.request().method() === "POST",
    );
    await dialog.getByRole("button", { name: "Lihat petunjuk" }).click();
    const response = await created;
    expect(response.status()).toBe(201);
    const chosen = await response.request().headerValue("X-Child-ID");
    const order = await response.json();
    expect(order.invoiceId).toBe(id);
    await expect(dialog).toContainText("UJI-");
    await capture(guardian, width, "va");
    await guardian
      .context()
      .grantPermissions(["clipboard-write"], { origin: new URL(guardian.url()).origin });
    await dialog.getByRole("button", { name: "Salin nomor" }).click();
    await expect(guardian.getByText("Nomor tersalin")).toBeVisible();
    await guardian.context().setOffline(true);
    const check = dialog.getByRole("button", { name: "Periksa pembayaran" });
    await check.click();
    await expect(dialog.getByRole("alert")).toBeVisible();
    await capture(guardian, width, "offline");
    await guardian.context().setOffline(false);
    await dialog.getByRole("button", { name: "Muat ulang" }).click();
    await expect(dialog).toContainText("UJI-");
    await guardian.reload();
    await card.getByRole("button", { name: "Lihat tagihan" }).click();
    await expect(dialog).toContainText("UJI-");
    const received = await principal.request.post("/api/_live/credit", {
      data: { order: order.id, amount },
    });
    expect(received.status()).toBe(204);
    await check.click();
    await expect(dialog).toContainText("Kuitansi");
    await expect(dialog).toContainText("Lunas");
    await capture(guardian, width, "receipt");
    await guardian.keyboard.press("Escape");
    await expect(card.getByRole("button", { name: "Lihat tagihan" })).toBeFocused();
    await guardian.reload();
    await expect(card).toContainText("Lunas");
    const path = `/billing/online-payments?unit=${unit}`;
    await treasurer.goto(path);
    const main = treasurer.getByRole("main");
    await expect(main.getByText("Cocok").filter({ visible: true }).first()).toBeVisible();
    await expect(main.getByRole("button", { name: "Unduh kuitansi" }).first()).toBeVisible();
    await expect(main).not.toContainText("UJI-");
    await capture(treasurer, width, "staff");
    const download = treasurer.waitForEvent("download");
    await main.getByRole("button", { name: "Unduh kuitansi" }).first().click();
    expect((await download).suggestedFilename()).toMatch(/\.pdf$/);
    await settlement({
      treasurer,
      principal,
      guardian,
      width,
      unit,
      order: order.id,
      amount,
      first: received.headers()["x-live-payment"]!,
    });
    await revoke();
    const former = await guardian.request.get(
      `/api/v1/finance/collection-instructions/${order.id}`,
      { headers: { "X-Child-ID": chosen ?? "" } },
    );
    expect(former.status()).toBe(404);
    await Promise.all([guardian, treasurer, principal].map((page) => page.context().close()));
  });
}
