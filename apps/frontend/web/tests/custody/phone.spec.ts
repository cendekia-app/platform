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

test.beforeEach(async ({ page }) => installRoutes(page));
async function installRoutes(page: Page) {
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
}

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
    return route.fulfill({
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

test("closing shows the class and visible amount of a disputed handover", async ({ page }) => {
  await page.route("**/api/v1/finance/savings/handovers?*", (route) =>
    route.fulfill({
      json: {
        items: [
          { ...handover, status: "disputed", classNames: ["7A", "7B"], expectedAmount: 485000 },
        ],
      },
    }),
  );
  await page.goto("/savings/closing?unit=" + unit);
  await expect(page.getByRole("link", { name: /7A, 7B.*485.000/ })).toBeVisible();
  await fits(page, "closing-disputed");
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
  await tellerRoutes(page);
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

async function tellerRoutes(page: Page) {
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
}

test("three sessions dispute, replay a lost recount and lock the day", async ({
  page,
  browser,
  baseURL,
}) => {
  const teller = await browser.newPage({ baseURL });
  const principal = await browser.newPage({ baseURL });
  try {
    await installRoutes(teller);
    await tellerRoutes(teller);
    await installRoutes(principal);
    await principal.route("**/me/access", (route) =>
      route.fulfill({
        json: {
          unitId: unit,
          roles: ["principal"],
          readOnly: true,
          permissions: [{ key: "finance.day_close.read", relation: "all" }],
        },
      }),
    );
    let submitted = false;
    await teller.route("**/handovers", (route) => {
      submitted = route.request().method() === "POST";
      return route.fulfill({ status: 201, json: handover });
    });
    await teller.goto("/teller-desk/handover?unit=" + unit);
    await teller.getByRole("button", { name: "Serahkan kas" }).click();
    await expect.poll(() => submitted).toBe(true);
    const disputed = {
      ...handover,
      status: "disputed",
      version: 2,
    };
    const keys: string[] = [];
    await page.route("**/api/v1/finance/savings/handovers?*", (route) =>
      route.fulfill({
        json: { items: keys.length >= 2 ? [] : [keys.length ? disputed : handover] },
      }),
    );
    await page.route("**/handovers/*/count", (route) => {
      const req = route.request();
      keys.push(req.headers()["idempotency-key"] ?? "");
      expect(req.postDataJSON().countedAmount).toBe(keys.length === 1 ? 6000 : 7000);
      if (keys.length === 2) return route.abort();
      return route.fulfill({
        json: keys.length === 1 ? disputed : { ...handover, status: "closed", version: 3 },
      });
    });
    await page.goto("/savings/handovers?unit=" + unit);
    const field = page.getByLabel("Jumlah uang yang dihitung");
    await field.fill("6000");
    await page.getByRole("button", { name: "Cocokkan" }).click();
    const recount = page.getByRole("button", { name: "Hitung ulang" });
    await recount.click();
    await expect(page.getByText(/7\.000/)).toHaveCount(0);
    await field.fill("7000");
    await recount.click();
    await page.getByRole("button", { name: "Coba lagi" }).click();
    await expect(page.getByText("Cocok dengan catatan wali kelas.")).toBeVisible();
    expect(keys[1]).toBeTruthy();
    expect(keys[1]).not.toBe(keys[0]);
    expect(keys[2]).toBe(keys[1]);
    const close = {
      businessDate: date,
      id: unit,
      version: 1,
      status: "counted",
      openingAmount: 0,
      expectedAmount: 7000,
      countedAmount: 7000,
      differenceAmount: 0,
      lines: [{ kind: "handover_in", amount: 7000 }],
    };
    let recounted = false;
    let saved = false;
    let locked = false;
    await Promise.all(
      [page, principal].map((session) =>
        session.route("**/day-closes**", (route) => {
          if (route.request().method() === "POST") {
            if (route.request().url().endsWith("/lock")) locked = true;
            else if (route.request().url().endsWith("/recount")) recounted = true;
            else saved = true;
          }
          const row = locked
            ? { ...close, version: 3, status: "locked", reportNumber: "BA/1" }
            : recounted
              ? { ...close, version: 2 }
              : { businessDate: date, id: unit, version: 1, status: "counted" };
          if (route.request().method() === "POST")
            return route.fulfill({ status: locked || recounted ? 200 : 201, json: row });
          return route.fulfill({ json: { items: saved ? [row] : [] } });
        }),
      ),
    );
    await page.goto("/savings/closing?unit=" + unit);
    await page.getByLabel(/Jumlah keping Rp\s*1.000/).fill("7");
    await page.getByRole("button", { name: "Simpan hitungan" }).click();
    await recount.click();
    await expect(page.getByRole("button", { name: "Kunci hari ini" })).toHaveCount(0);
    await page.getByLabel(/Jumlah keping Rp\s*1.000/).fill("7");
    await recount.click();
    await page.getByRole("button", { name: "Kunci hari ini" }).click();
    await expect(page.getByText(/BA\/1/)).toBeVisible();
    await principal.setViewportSize({ width: 1280, height: 800 });
    await principal.goto("/savings/closing?unit=" + unit);
    await expect(principal.getByText(/BA\/1/)).toBeVisible();
    await expect(
      principal.getByRole("button", { name: /Hitung ulang|Kunci hari ini/ }),
    ).toHaveCount(0);
  } finally {
    await teller.close();
    await principal.close();
  }
});

test("an operator proposes a purpose and a principal approves it", async ({ page }) => {
  let role = "operator";
  let state = "empty";
  const purpose = () => ({
    id: unit,
    name: "Buku sekolah",
    status: state,
    version: state === "active" ? 2 : 1,
    payableBalance: 0,
    ...(state === "proposed" ? { pendingAction: "activate" } : {}),
  });
  await page.route("**/api/v1/**", async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path.endsWith("/me/access"))
      return route.fulfill({
        json: {
          unitId: unit,
          roles: [role],
          readOnly: false,
          permissions: [
            "purpose.read",
            role === "operator" ? "purpose.propose" : "purpose.approve",
            "passbook.read",
            "task.read",
          ].map((key) => ({ key: "finance." + key, relation: "all" })),
        },
      });
    if (path.endsWith("/savings/purposes")) {
      if (route.request().method() === "GET")
        return route.fulfill({ json: { items: state === "empty" ? [] : [purpose()] } });
      expect(route.request().postDataJSON()).toEqual({ name: "Buku sekolah" });
      state = "proposed";
      return route.fulfill({ status: 201, json: purpose() });
    }
    if (path.endsWith("/purposes/" + unit + "/approve")) {
      expect(role).toBe("principal");
      expect(route.request().headers()["if-match"]).toMatch(/^"?1"?$/);
      state = "active";
      return route.fulfill({ json: purpose() });
    }
    return route.fallback();
  });
  await page.goto("/savings/purposes?unit=" + unit);
  await page.getByLabel("Nama keperluan").fill("Buku sekolah");
  await page.getByRole("button", { name: "Usulkan keperluan" }).click();
  await expect(page.getByText("Buku sekolah").first()).toBeVisible();
  await fits(page, "purpose");
  role = "principal";
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto("/approvals?unit=" + unit);
  await page.getByRole("button", { name: "Setujui", exact: true }).click();
  await page.getByRole("button", { name: "Konfirmasi" }).click();
  await expect.poll(() => state).toBe("active");
  role = "operator";
  await page.goto("/savings/purposes?unit=" + unit);
  await expect(page.getByText(/^Aktif ·/)).toBeVisible();
});

test("withdrawal desk separates the maker and the guardian decision", async ({ page }) => {
  let role = "treasurer";
  let status = "empty";
  const row = () => ({
    id: unit,
    studentId: unit,
    studentName: "Murid Contoh",
    accountId: unit,
    paidFromAccountId: unit,
    amount: 5000,
    status,
    version: status === "approved" ? 2 : 1,
  });
  await page.route("**/api/v1/**", async (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname;
    if (path.endsWith("/me/access"))
      return route.fulfill({
        json: {
          unitId: unit,
          roles: [role],
          readOnly: false,
          permissions: [
            "passbook.read",
            "task.read",
            "withdrawal.read",
            role === "treasurer" ? "withdrawal.create" : "withdrawal.approve",
          ].map((key) => ({ key: "finance." + key, relation: "all" })),
        },
      });
    if (path.endsWith("/savings/accounts"))
      return route.fulfill({
        json: { items: [{ id: unit, studentName: "Murid Contoh", status: "active" }] },
      });
    if (path.endsWith("/custody-accounts"))
      return route.fulfill({
        json: { items: [{ id: unit, kind: "safe", label: "Brankas", status: "active" }] },
      });
    if (path.endsWith("/guardians"))
      return route.fulfill({
        json: { items: [{ guardianId: unit, guardianName: "Wali Contoh" }] },
      });
    if (path.endsWith("/withdrawals")) {
      if (request.method() === "GET")
        return route.fulfill({ json: { items: status === "empty" ? [] : [row()] } });
      expect(role).toBe("treasurer");
      expect(request.postDataJSON()).toEqual({
        accountId: unit,
        paidFromAccountId: unit,
        amount: 5000,
      });
      status = "pending_approval";
      return route.fulfill({ status: 201, json: row() });
    }
    if (path.endsWith("/withdrawals/" + unit)) return route.fulfill({ json: row() });
    if (path.endsWith("/withdrawals/" + unit + "/approve")) {
      expect(role).toBe("teller");
      expect(request.headers()["if-match"]).toBe('"1"');
      if (request.postDataJSON().pin !== "734219")
        return route.fulfill({ status: 422, json: { title: "PIN salah" } });
      status = "approved";
      return route.fulfill({ json: row() });
    }
    return route.fallback();
  });
  const choose = async (index: number, name: string) => {
    await page.getByRole("combobox").nth(index).click();
    await page.getByRole("option", { name }).click();
  };
  const url = "/savings/withdrawals?unit=" + unit;
  await page.goto(url);
  await choose(0, "Murid Contoh");
  await choose(1, "Brankas");
  await page.getByLabel("Jumlah", { exact: true }).fill("5000");
  await page.getByRole("button", { name: "Simpan permintaan" }).click();
  await page.getByRole("button", { name: "Konfirmasi" }).click();
  await expect.poll(() => status).toBe("pending_approval");
  role = "teller";
  await page.goto(url);
  await page.getByRole("button", { name: "Minta persetujuan wali" }).click();
  await choose(0, "Wali Contoh");
  await fits(page, "desk");
  const submitPIN = async (pin: string) => {
    await pin.split("").reduce(async (previous, digit) => {
      await previous;
      await page.getByRole("button", { name: digit, exact: true }).click();
    }, Promise.resolve());
    await page.getByRole("button", { name: "Setujui", exact: true }).click();
  };
  await submitPIN("000000");
  await expect(page.getByText("PIN salah")).toBeVisible();
  await expect(page.getByLabel("PIN wali 6 digit")).toHaveValue("");
  await submitPIN("734219");
  await expect(page.getByText("Disetujui wali")).toBeVisible();
});
