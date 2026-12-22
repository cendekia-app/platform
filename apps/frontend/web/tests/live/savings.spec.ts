import { randomUUID } from "node:crypto";

import { expect, test } from "@playwright/test";

import { asRupiah } from "../../src/lib/rupiah";

const api = process.env.LIVE_API;
const unit = process.env.LIVE_UNIT ?? "";
const accountId = process.env.LIVE_ACCOUNT;
if (!api || !unit || !accountId) throw new Error("Missing TestSavingsBrowser fixture");
const savings = api + "/api/v1/finance/savings";

test("the collective deposit screen reads the API without a service worker", async ({ page }) => {
  const accounts = page.waitForResponse(
    (response) =>
      response.url().startsWith(savings + "/accounts") && response.request().method() === "GET",
  );
  await page.goto("/finance/savings?unit=" + unit);
  const response = await accounts;
  expect(response.fromServiceWorker()).toBe(false);
  expect(response.request().headers()["x-unit-id"]).toBe(unit);
  expect(response.status()).toBe(200);
  // The scenario creates opening balances without roster or ledger links.
  expect((await response.json()).items).toEqual([]);
  await expect(page.getByText("Belum ada rekening", { exact: true })).toBeVisible();
});

test("a local opening-balance account accepts one deposit across retries", async ({ request }) => {
  const headers = { "X-Unit-ID": unit };
  const balance = async () => {
    const response = await request.get(savings + "/accounts/" + accountId, { headers });
    expect(response.status()).toBe(200);
    return asRupiah((await response.json()).balance);
  };
  const before = await balance();
  const options = {
    headers: { ...headers, "Idempotency-Key": randomUUID() },
    data: { lines: [{ accountId, amount: 10000 }] },
  };
  const post = () => request.post(savings + "/deposits/collective", options);
  const recorded = await post();
  expect(recorded.status()).toBe(201);
  const { id } = await recorded.json();
  expect(id).toBeTruthy();
  const replay = await post();
  expect(replay.status()).toBe(201);
  expect((await replay.json()).id).toBe(id);
  expect(await balance()).toBe(before + 10000n);
  const receipt = await request.get(savings + "/deposits/" + id + "/receipts", { headers });
  expect(receipt.status()).toBe(404);
  expect((await receipt.json()).type).toBe("https://cendekia.app/problems/not-found");
});

// With Clerk disabled all requests have the same local subject. Probe each
// contract independently so an unavailable operation cannot hide later gaps.
test("local savings journey exposes the current backend boundaries", async ({ request }) => {
  const headers = { "X-Unit-ID": unit };
  const id = randomUUID();
  const period = "?from=2026-07-01&to=2026-07-31";
  async function probe(operation: string, path: string, status: number, data?: object) {
    await test.step(operation, async () => {
      const res = await request.fetch(savings + path, {
        method: data ? "POST" : "GET",
        headers: {
          ...headers,
          ...(data && { "Idempotency-Key": randomUUID() }),
          ...(operation === "countHandover" && { "If-Match": '"1"' }),
        },
        data,
      });
      if (status === 501) {
        expect
          .soft((await res.json()).type, operation)
          .toBe("https://cendekia.app/problems/not-implemented");
      }
      expect.soft(res.status(), operation).toBe(status);
    });
  }
  await probe("listHandovers", "/handovers", 200);
  await probe("countHandover", "/handovers/" + id + "/count", 404, { countedAmount: 10000 });
  await probe("getBusinessDay", "/business-day", 200);
  await probe("listDayCloses", "/day-closes", 200);
  await probe("createDayClose", "/day-closes", 501, {
    businessDate: "2026-07-31",
    denominations: [{ value: 10000, form: "note", quantity: 1 }],
  });
  await probe("getSavingsAccount", "/accounts/" + accountId, 200);
  // The reports are served. The legacy account has no student link and the class is unknown.
  await probe("getStudentStatement", "/reports/accounts/" + accountId + period, 404);
  await probe("listClassGroupReport", "/reports/class-groups/" + id + period, 404);
  await probe("listUnitReport", "/reports/unit" + period, 200);
});
