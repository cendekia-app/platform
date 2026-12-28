import { expect, type Page } from "@playwright/test";

import { capture, day, headers } from "./fee-fixture";

const proofTab = (page: Page) =>
  page.getByRole("main").getByRole("tab", { name: "Pemeriksaan", exact: true });
async function runNight(page: Page) {
  const status = await page.request.post("/api/_live/reconcile");
  expect(status.status()).toBe(204);
}

export async function beforeReport(page: Page, width: number) {
  await page.emulateMedia({ reducedMotion: "reduce" });
  if (width === 360) {
    const url = "**/finance/gateway-reconciliations?*";
    await page.route(url, (route) => route.abort());
    await proofTab(page).click();
    const retry = page.getByRole("main").getByRole("button", { name: "Muat ulang" });
    await expect(retry).toBeVisible();
    await capture(page, width, "check-error");
    await capture(page, 1280, "check-error");
    await page.unroute(url);
    await retry.click();
    await expect(page.getByText("Belum ada pemeriksaan pembayaran")).toBeVisible();
    await capture(page, width, "check-empty");
    await capture(page, 1280, "check-empty");
  }
  await runNight(page);
  await page.reload();
  await proofTab(page).click();
  const main = page.getByRole("main");
  await expect(main.getByText("Pembayaran belum masuk laporan pencairan.").first()).toBeVisible();
  await expect(main.getByText("Selisih Rp 0")).toHaveCount(0);
  if (width === 360) {
    await expect(main.getByText("Laporan belum lengkap", { exact: true })).toBeVisible();
    await capture(page, width, "check-incomplete");
    await capture(page, 1280, "check-incomplete");
  }
}

export async function checkBank(page: Page, width: number, net: number) {
  await proofTab(page).click();
  const main = page.getByRole("main");
  await expect(main.getByText("Perlu diperiksa", { exact: true })).toBeVisible();
  await expect(main.getByText("Seharusnya", { exact: false })).toContainText(
    net.toLocaleString("id-ID"),
  );
  await expect(main.getByText("Selisih Rp 0")).toHaveCount(0);
  await expect(main.getByText("Pencairan ini belum terlihat di mutasi bank.")).toBeVisible();
  if (await main.getByText("Rincian semua pembayaran").isVisible())
    await expect(main.getByText("Pencairan yang sudah dicocokkan")).toBeVisible();
  await capture(page, width, "check-bank");
  const retry = main.getByRole("button", { name: "Periksa ulang", exact: true });
  await retry.focus();
  await retry.press("Enter");
  const dialog = page.getByRole("dialog");
  await expect(dialog.locator('input[name="day"]')).toHaveValue(day());
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  await expect(retry).toBeFocused();
}

export async function nightlyProof(page: Page, principal: Page, width: number, unit: string) {
  await runNight(page);
  await proofTab(page).click();
  const main = page.getByRole("main");
  await expect(main.getByText("Selisih Rp 0")).toBeVisible();
  await expect(main.getByText(/^Otomatis,/)).toBeVisible();
  const response = await page.request.get("/api/v1/finance/gateway-reconciliations", {
    headers: headers(unit),
  });
  expect(response.status()).toBe(200);
  const { items } = await response.json();
  expect(items).toHaveLength(1);
  const [proof] = items;
  expect(proof).toMatchObject({
    source: "nightly",
    throughOn: day(),
    status: "matched",
    issueCount: 0,
    issues: [],
  });
  expect(proof.gross).toBeGreaterThan(0);
  expect(proof.captured).toBe(proof.gross);
  expect(proof.applied + proof.refunded).toBe(proof.captured);
  expect(proof.gross - proof.cost - proof.withheld).toBe(proof.bank);
  await main.getByText("Rincian semua pembayaran", { exact: true }).click();
  await capture(page, width, "check-matched");
  await main.getByRole("tab", { name: "Semua pemeriksaan" }).click();
  await expect(main.getByText("Perlu diperiksa").first()).toBeVisible();
  await capture(page, width, "check-history");
  await proofTab(principal).click();
  await expect(principal.getByRole("main").getByText("Selisih Rp 0")).toBeVisible();
  await principal.getByRole("main").getByRole("tab", { name: "Semua pemeriksaan" }).click();
  await expect(principal.getByText("Perlu diperiksa").first()).toBeVisible();
  await expect(principal.getByRole("button", { name: "Periksa ulang" })).toHaveCount(0);
  await expect(principal.getByRole("link", { name: "Buka mutasi bank" })).toHaveCount(0);
  await expect(
    principal.getByText("Pencairan ini belum terlihat di mutasi bank.").first(),
  ).toBeVisible();
  await capture(principal, width, "check-principal");
}
