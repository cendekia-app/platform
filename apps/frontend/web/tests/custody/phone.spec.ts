import { expect, test, type Page } from "@playwright/test";

const unit = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";
const date = "2026-07-20";
const handover = {
  id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70",
  holderStaffId: unit,
  holderName: "Petugas contoh",
  version: 1,
  status: "open",
  businessDate: date,
  counts: [],
};
const permissions = [
  "handover.read",
  "handover.count",
  "handover.resolve",
  "day_close.read",
  "day_close.create",
  "day_close.lock",
  "task.read",
  "custody.read",
].map((key) => ({ key: "finance." + key, relation: "all" }));

test.beforeEach(async ({ page }) => {
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith("/me/access"))
      return route.fulfill({
        json: { unitId: unit, roles: ["treasurer"], permissions, readOnly: false },
      });
    if (path.endsWith("/business-day"))
      return route.fulfill({ json: { today: date, todayLocked: false, postingDate: date } });
    if (path.endsWith("/handovers")) return route.fulfill({ json: { items: [handover] } });
    if (path.endsWith("/entitlements"))
      return route.fulfill({ json: { items: [{ module: "finance", state: "active" }] } });
    if (path.endsWith("/policies"))
      return route.fulfill({
        json: {
          items: [
            {
              key: "finance.cash_denominations",
              value: {
                denominations: [
                  { form: "note", value: 100000 },
                  { form: "note", value: 50000 },
                  { form: "coin", value: 1000 },
                ],
              },
            },
          ],
        },
      });
    if (path.endsWith("/tasks"))
      return route.fulfill({
        json: {
          items: [
            { kind: "handover_awaiting_count", since: "2026-07-20T10:00:00Z", businessDate: date },
          ],
        },
      });
    if (path.endsWith("/custody-accounts"))
      return route.fulfill({
        json: {
          items: [{ id: unit, label: "Brankas", kind: "safe", balance: 500000, status: "active" }],
        },
      });
    return route.fulfill({ json: { items: [] } });
  });
});

async function fits(page: Page, file: string) {
  await expect
    .poll(() => page.evaluate(() => document.documentElement.scrollWidth))
    .toBeLessThanOrEqual(360);
  const clipped = await page
    .locator("main input:visible, main button:visible")
    .evaluateAll(
      (elements) =>
        elements.filter(
          (el) => el.getBoundingClientRect().right > 360 || el.getBoundingClientRect().left < 0,
        ).length,
    );
  expect(clipped).toBe(0);
  await page.screenshot({ path: test.info().outputPath(file + ".png"), fullPage: true });
}

test("a blind handover count survives a lost response at 360px", async ({ page }) => {
  const keys: string[] = [];
  await page.route("**/handovers/*/count", async (route) => {
    keys.push(route.request().headers()["idempotency-key"] ?? "");
    if (keys.length === 1) return route.abort();
    await route.fulfill({
      headers: { "Idempotent-Replayed": "true" },
      json: { ...handover, status: "closed", version: 2 },
    });
  });
  await page.goto("/savings/handovers?unit=" + unit);
  const field = page.getByLabel("Jumlah uang yang dihitung");
  await field.fill("475000");
  await fits(page, "handover");
  await page.getByRole("button", { name: "Cocokkan" }).click();
  await expect(
    page.getByText("Hasil pengiriman belum diketahui. Coba lagi dengan data yang sama."),
  ).toBeVisible();
  await expect(field).toHaveValue("475.000");
  await page.getByRole("button", { name: "Coba lagi" }).click();
  await expect(page.getByText("Cocok dengan catatan wali kelas.")).toBeVisible();
  expect(keys[0]).toBeTruthy();
  expect(keys).toEqual([keys[0], keys[0]]);
});

test("a denomination count fits at 360px", async ({ page }) => {
  await page.goto("/savings/closing?unit=" + unit);
  await page.getByLabel(/Jumlah lembar Rp\s*100.000/).focus();
  await page.keyboard.press("2");
  await page.keyboard.press("Tab");
  await expect(page.getByLabel(/Jumlah lembar Rp\s*50.000/)).toBeFocused();
  await expect(page.getByText(/Total dihitung/)).toContainText("200.000");
  await fits(page, "closing");
});

test("the task list and custody accounts fit at 360px", async ({ page }) => {
  await page.goto("/savings/tasks?unit=" + unit);
  await expect(page.getByText("Serah terima perlu dihitung")).toBeVisible();
  await fits(page, "tasks");
  await page.goto("/savings/custody?unit=" + unit);
  await expect(page.getByText("Brankas", { exact: true })).toBeVisible();
  await fits(page, "custody");
});

test("a teller hands over their own custody account without a demo balance", async ({ page }) => {
  await page.route("**/me/access", (route) =>
    route.fulfill({
      json: {
        unitId: unit,
        roles: ["teller"],
        readOnly: false,
        permissions: ["custody.read", "handover.read", "handover.create"].map((key) => ({
          key: "finance." + key,
          relation: "own",
        })),
      },
    }),
  );
  await page.route("**/custody-accounts", (route) =>
    route.fulfill({
      json: {
        items: [{ id: unit, label: "Kas loket", kind: "staff", status: "active", balance: 7000 }],
      },
    }),
  );
  await page.route("**/handovers", (route) => route.fulfill({ status: 201, json: handover }));
  await page.goto("/teller-desk/handover?unit=" + unit);
  await expect(page.getByText("Kas loket")).toBeVisible();
  const request = page.waitForRequest(
    (req) => req.url().endsWith("/handovers") && req.method() === "POST",
  );
  await page.getByRole("button", { name: "Serahkan kas" }).click();
  const submission = await request;
  expect(submission.headers()["x-unit-id"]).toBe(unit);
  expect(submission.postDataJSON()).toEqual({ custodyAccountId: unit });
});
