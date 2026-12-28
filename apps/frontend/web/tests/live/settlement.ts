import { expect, type Page } from "@playwright/test";

import { capture, day, headers } from "./fee-fixture";
import { beforeReport, checkBank, nightlyProof } from "./gateway-proof";

async function matchBank(
  treasurer: Page,
  width: number,
  unit: string,
  reference: string,
  net: number,
) {
  await treasurer.getByRole("main").getByRole("link", { name: "Buka mutasi bank" }).click();
  await expect(treasurer).toHaveURL(new RegExp(`/billing/bank-statements.*unit=${unit}`));
  await treasurer.getByRole("button", { name: "Impor mutasi" }).click();
  const dialog = treasurer.getByRole("dialog");
  const account = dialog.getByRole("combobox", { name: "Rekening sekolah" });
  await expect(account).toBeVisible();
  if (!(await account.innerText()).includes("Pembayaran daring")) {
    await account.click();
    await treasurer.getByRole("option", { name: /Pembayaran daring/ }).click();
  }
  await dialog.locator('input[type="file"]').setInputFiles({
    name: "pencairan.csv",
    mimeType: "text/csv",
    buffer: Buffer.from(`rekening,tanggal,referensi,jumlah\n9371,${day()},${reference},${net}\n`),
  });
  await capture(treasurer, width, "bank-credit");
  await dialog.getByRole("button", { name: "Simpan mutasi" }).click();
  await expect(dialog).toHaveCount(0);
}

export async function settlement({
  treasurer,
  principal,
  guardian,
  width,
  unit,
  order,
  amount,
  first,
}: {
  treasurer: Page;
  principal: Page;
  guardian: Page;
  width: number;
  unit: string;
  order: string;
  amount: number;
  first: string;
}) {
  const path = `/billing/online-payments?unit=${unit}`;
  const main = treasurer.getByRole("main");
  const dialog = treasurer.getByRole("dialog");
  const ask = "Ajukan pengembalian";
  const duplicate = await principal.request.post("/api/_live/credit", { data: { order, amount } });
  expect(duplicate.status()).toBe(204);
  await Promise.all(
    [
      "collection-refunds",
      "gateway-settlements",
      "gateway-reconciliations",
      "gateway-reconciliations?history=true",
    ].map(async (resource) => {
      const denied = await guardian.request.get(`/api/v1/finance/${resource}`, {
        headers: headers(unit),
      });
      expect(denied.status()).toBe(403);
    }),
  );
  await treasurer.reload();
  await main.getByRole("button", { name: ask }).click();
  const input = dialog.getByRole("textbox", { name: "Jumlah pengembalian" });
  await input.fill(String(amount + 1));
  await dialog.getByRole("button", { name: ask }).click();
  await expect(dialog.getByText(/Masukkan Rp 1 sampai/)).toBeVisible();
  await expect(input).toBeFocused();
  await capture(treasurer, width, "refund-limit");
  await input.fill(String(amount));
  const created = treasurer.waitForResponse(
    (r) => r.url().endsWith("/collection-refunds") && r.request().method() === "POST",
  );
  await dialog.getByRole("button", { name: ask }).click();
  const response = await created;
  expect(response.status()).toBe(201);
  const refund = await response.json();
  expect(refund.amount).toBe(amount);
  expect(refund.paymentId).toBe(duplicate.headers()["x-live-payment"]);
  await expect(
    main.locator('[data-slot="badge"]').filter({ hasText: /^Menunggu keputusan$/, visible: true }),
  ).toBeVisible();
  await expect(main.getByRole("button", { name: "Periksa pengajuan" })).toHaveCount(0);
  const denied = await treasurer.request.post(
    `/api/v1/finance/collection-refunds/${refund.id}/decide`,
    {
      headers: { ...headers(unit), "If-Match": '"1"' },
      data: { decision: "approve", decisionReason: "evidence_confirmed" },
    },
  );
  expect(denied.status()).toBe(403);
  await principal.goto(path);
  const review = principal.getByRole("main");
  await expect(review.getByRole("button", { name: ask })).toHaveCount(0);
  await expect(review.getByRole("tab", { name: "Pengembalian" })).toHaveAttribute(
    "aria-selected",
    "true",
  );
  await expect(review.getByRole("button", { name: "Periksa pengajuan" })).toBeVisible();
  await capture(principal, width, "pending-return");
  await review.getByRole("button", { name: "Periksa pengajuan" }).click();
  const approval = principal.getByRole("dialog");
  await expect(approval).toContainText(refund.paymentId);
  await capture(principal, width, "refund-decision");
  await approval.getByRole("combobox", { name: "Keputusan" }).click();
  await principal.getByRole("option", { name: "Bukti sesuai" }).click();
  await approval.getByRole("button", { name: "Setujui", exact: true }).click();
  await expect(
    review.getByText("Disetujui", { exact: true }).filter({ visible: true }),
  ).toBeVisible();
  await capture(principal, width, "approved");
  await review.getByRole("tab", { name: "Menunggu keputusan" }).click();
  await expect(review.getByText("Tidak ada pengembalian yang menunggu keputusan")).toBeVisible();
  await capture(principal, width, "decisions-clear");
  await review.getByRole("tab", { name: "Pencairan" }).click();
  await expect(review.getByRole("button", { name: "Periksa laporan" })).toHaveCount(0);

  await beforeReport(treasurer, width);
  const reference = `BATCH-${1000 + width}`;
  const cost = 4000;
  const publish = await principal.request.post("/api/_live/settlement", {
    data: { request: refund.id, payment: refund.paymentId, first, amount, cost, reference },
  });
  expect(publish.status()).toBe(204);
  await main.getByRole("tab", { name: "Pencairan" }).click();
  if (width === 360) {
    await expect(main.getByText("Belum ada laporan pencairan")).toBeVisible();
    await capture(treasurer, width, "payout-empty");
    await capture(treasurer, 1280, "payout-empty");
  }
  await main.getByRole("button", { name: "Periksa laporan" }).click();
  await expect(dialog.getByRole("button", { name: "Tanggal laporan" })).toBeVisible();
  await expect(dialog.locator('input[name="day"]')).toHaveValue(day());
  const endpoint = "/gateway-reconciliations/retry";
  await treasurer.context().setOffline(true);
  const submit = dialog.getByRole("button", { name: "Periksa laporan" });
  await expect(submit).toBeDisabled();
  await expect(dialog.getByRole("alert")).toContainText("Koneksi terputus");
  await capture(treasurer, width, "payout-offline");
  await treasurer.context().setOffline(false);
  await expect(submit).toBeEnabled();
  // Lose the response after the real server has committed this submission.
  await treasurer.route(
    `**${endpoint}`,
    async (route) => {
      const posted = await route.fetch();
      expect(posted.status()).toBe(200);
      await route.abort();
    },
    { times: 1 },
  );
  const lost = treasurer.waitForRequest((r) => r.url().endsWith(endpoint), { timeout: 15000 });
  await submit.click();
  const key = await (await lost).headerValue("Idempotency-Key");
  expect(key).toBeTruthy();
  const retry = dialog.getByRole("button", { name: "Coba lagi" });
  await expect(retry).toBeVisible();
  await capture(treasurer, width, "payout-retry");
  const checked = treasurer.waitForResponse((r) => r.url().endsWith(endpoint));
  await retry.click();
  const report = await checked;
  expect(await report.request().headerValue("Idempotency-Key")).toBe(key);
  expect(report.status()).toBe(200);
  expect(await report.json()).toMatchObject({ settlements: 1, refunds: 1, exceptions: 0 });
  await expect(main.getByText("Menunggu mutasi", { exact: true })).toBeVisible();
  await capture(treasurer, width, "awaiting-bank");
  await checkBank(treasurer, width, amount - 2 * cost);
  await matchBank(treasurer, width, unit, reference, amount - 2 * cost);
  await treasurer.goto(path);
  await main.getByRole("tab", { name: "Pencairan" }).click();
  await expect(main.getByText("Sesuai mutasi", { exact: true }).first()).toBeVisible();
  const verified = await treasurer.request.get("/api/v1/finance/gateway-settlements", {
    headers: headers(unit),
  });
  expect(verified.status()).toBe(200);
  const { items } = await verified.json();
  expect(items).toContainEqual(
    expect.objectContaining({
      status: "matched",
      gross: 2 * amount,
      cost: 2 * cost,
      withheld: amount,
      net: amount - 2 * cost,
      lineId: expect.any(String),
    }),
  );
  await capture(treasurer, width, "settled");
  await main.getByRole("tab", { name: "Pengembalian" }).click();
  await expect(
    main.getByText("Dana dikembalikan", { exact: true }).filter({ visible: true }).first(),
  ).toBeVisible();
  await capture(treasurer, width, "returned");
  await nightlyProof(treasurer, principal, width, unit);
}
