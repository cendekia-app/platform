import { expect, type Page, test } from "@playwright/test";

async function openDemoSavings(page: Page) {
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  const unit = new URL(page.url()).searchParams.get("unit")!;
  await page.goto(`/finance/savings?unit=${encodeURIComponent(unit)}`);
}

test("demo reload restores a deposit without sending until the simulated connection returns", async ({
  page,
}) => {
  await page.setViewportSize({ width: 360, height: 780 });
  // Keep loopback assets available. Only the app's connectivity signal is controlled.
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "onLine", {
      configurable: true,
      get: () => sessionStorage.getItem("e2e-demo-simulate-offline") !== "1",
    });
  });
  await openDemoSavings(page);
  const account = page.getByLabel("ID rekening murid", { exact: true });
  const amount = page.getByLabel("Nominal", { exact: true });
  await expect(amount).toBeVisible();
  const accountIds = await account.evaluate((input) => {
    const id = input.getAttribute("list");
    const list = id ? document.getElementById(id) : null;
    return Array.from(list?.querySelectorAll("option") ?? [], ({ value }) => value).slice(0, 30);
  });
  expect(accountIds).toHaveLength(30);
  const add = page.getByRole("button", { name: "Tambah murid", exact: true });
  // Each click adds the next form row before Playwright can fill it.
  // oxlint-disable-next-line eslint/no-await-in-loop
  for (let index = 1; index < accountIds.length; index++) await add.click();
  for (const [index, accountId] of accountIds.entries()) {
    // Keep browser input focus sequential across the field pairs.
    // oxlint-disable-next-line eslint/no-await-in-loop
    await page.getByLabel(`ID rekening murid, baris ${index + 1}`, { exact: true }).fill(accountId);
    // oxlint-disable-next-line eslint/no-await-in-loop
    await page
      .getByLabel(`Nominal, baris ${index + 1}`, { exact: true })
      .fill(String(10_000 + index));
  }
  await page.evaluate(() => {
    sessionStorage.setItem("e2e-demo-simulate-offline", "1");
    window.dispatchEvent(new Event("offline"));
  });
  await page.getByRole("button", { name: "Catat setoran", exact: true }).click();
  const saved = page.getByText("Belum terkirim, tersimpan di tab demo ini.", { exact: true });
  await expect(saved).toBeVisible();
  await expect(page.getByText(/^Setoran 30 murid tercatat$/i)).toHaveCount(0);

  await page.reload();
  await expect(saved).toBeVisible();
  await Promise.all(
    accountIds.map(async (accountId, index) => {
      const rowAccount = page.getByLabel(`ID rekening murid, baris ${index + 1}`, { exact: true });
      const rowAmount = page.getByLabel(`Nominal, baris ${index + 1}`, { exact: true });
      await expect(rowAccount).toHaveValue(accountId);
      await expect(rowAmount).toHaveValue(String(10_000 + index));
      await expect(rowAmount).toHaveAttribute("readonly", "");
    }),
  );
  await expect(page.getByText(/^Setoran 30 murid tercatat$/i)).toHaveCount(0);
  await page.evaluate(() => {
    sessionStorage.removeItem("e2e-demo-simulate-offline");
    window.dispatchEvent(new Event("online"));
    window.dispatchEvent(new Event("online"));
  });
  await expect(page.getByText(/^Setoran 30 murid tercatat$/i)).toHaveCount(1);
  await expect(amount).toHaveValue("");
  await expect(saved).toHaveCount(0);
});

test("blocked demo tab storage never offers an ordinary offline send", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(window, "sessionStorage", {
      configurable: true,
      get() {
        throw new DOMException("Fixture disallows tab storage", "SecurityError");
      },
    });
  });
  await openDemoSavings(page);
  await expect(
    page.getByText("Penyimpanan tab demo tidak dapat diperiksa. Pengiriman diblokir.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Catat setoran", exact: true })).toBeDisabled();
  await page.evaluate(() => window.dispatchEvent(new Event("online")));
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(0);
});

test("a confirmed demo deposit stays confirmed when its queue marker cannot be removed", async ({
  page,
}) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "onLine", {
      configurable: true,
      get: () => sessionStorage.getItem("e2e-demo-simulate-offline") !== "1",
    });
    const removeItem = Object.getOwnPropertyDescriptor(Storage.prototype, "removeItem")?.value as (
      this: Storage,
      key: string,
    ) => void;
    Storage.prototype.removeItem = function (key) {
      if (this === sessionStorage && key.includes("cendekia:demo-queued-deposit:v1")) {
        throw new DOMException("Fixture denies removal of the demo queue slot", "SecurityError");
      }
      return removeItem.call(this, key);
    };
  });
  await openDemoSavings(page);
  const account = page.getByLabel("ID rekening murid", { exact: true });
  const amount = page.getByLabel("Nominal", { exact: true });
  const submit = page.getByRole("button", { name: "Catat setoran", exact: true });
  await expect(amount).toBeVisible();
  const accountId = await account.evaluate((input) => {
    const list = input.getAttribute("list");
    const accountList = list ? document.getElementById(list) : null;
    return accountList?.querySelector("option")?.value;
  });
  expect(accountId).toBeDefined();
  await page.evaluate(() => {
    sessionStorage.setItem("e2e-demo-simulate-offline", "1");
    window.dispatchEvent(new Event("offline"));
  });
  await account.fill(accountId!);
  await amount.fill("10000");
  await submit.click();
  await expect(page.getByText("Belum terkirim, tersimpan di tab demo ini.")).toBeVisible();

  await page.evaluate(() => {
    sessionStorage.removeItem("e2e-demo-simulate-offline");
    window.dispatchEvent(new Event("online"));
    window.dispatchEvent(new Event("online"));
  });
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(1);
  await expect(
    page.getByText(/Setoran demo tercatat\. Antrean di tab belum bisa dibersihkan/),
  ).toHaveRole("status");
  await expect(amount).toHaveValue("");
  await expect(submit).toBeDisabled();
});

test("an expired unsent demo draft can be discarded without dispatch", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "onLine", {
      configurable: true,
      get: () => sessionStorage.getItem("e2e-demo-simulate-offline") !== "1",
    });
  });
  await openDemoSavings(page);
  const account = page.getByLabel("ID rekening murid", { exact: true });
  const amount = page.getByLabel("Nominal", { exact: true });
  const submit = page.getByRole("button", { name: "Catat setoran", exact: true });
  await expect(amount).toBeVisible();
  const accountId = await account.evaluate((input) => {
    const list = input.getAttribute("list");
    return (list ? document.getElementById(list) : null)?.querySelector("option")?.value;
  });
  expect(accountId).toBeDefined();
  await page.evaluate(() => {
    sessionStorage.setItem("e2e-demo-simulate-offline", "1");
    window.dispatchEvent(new Event("offline"));
  });
  await account.fill(accountId!);
  await amount.fill("10000");
  await submit.click();
  await expect(page.getByText("Belum terkirim, tersimpan di tab demo ini.")).toBeVisible();

  // Age only this test-owned, never-dispatched demo slot before a reload.
  await page.evaluate(() => {
    const slot = Object.keys(sessionStorage).find((name) =>
      name.includes("cendekia:demo-queued-deposit:v1"),
    );
    if (!slot) throw new Error("Missing synthetic queue marker");
    const value = JSON.parse(sessionStorage.getItem(slot)!) as { phase: string; savedAt: number };
    if (value.phase !== "queued") throw new Error("Fixture must not have dispatched");
    sessionStorage.setItem(slot, JSON.stringify({ ...value, savedAt: Date.now() - 3_600_001 }));
    sessionStorage.removeItem("e2e-demo-simulate-offline");
  });
  await page.reload();
  await expect(page.getByText("Draf demo belum terkirim dan sudah kedaluwarsa.")).toHaveRole(
    "status",
  );
  await expect(submit).toBeDisabled();
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(0);
  await page.getByRole("button", { name: "Hapus draf demo", exact: true }).click();
  await expect(account).toBeFocused();
  await expect(account).not.toHaveAttribute("readonly");
  await expect(amount).toHaveValue("");
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(0);
});

test("only a fresh demo document can retire an older unknown dispatch marker", async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(navigator, "onLine", {
      configurable: true,
      get: () => sessionStorage.getItem("e2e-demo-simulate-offline") !== "1",
    });
    const removeItem = Object.getOwnPropertyDescriptor(Storage.prototype, "removeItem")?.value as (
      this: Storage,
      key: string,
    ) => void;
    Storage.prototype.removeItem = function (key) {
      if (
        this === sessionStorage &&
        key.includes("cendekia:demo-queued-deposit:v1") &&
        sessionStorage.getItem("e2e-demo-allow-marker-removal") !== "1"
      )
        throw new DOMException("Fixture leaves a guarded marker", "SecurityError");
      return removeItem.call(this, key);
    };
  });
  await openDemoSavings(page);
  const account = page.getByLabel("ID rekening murid", { exact: true });
  const amount = page.getByLabel("Nominal", { exact: true });
  const send = page.getByRole("button", { name: "Catat setoran", exact: true });
  const retire = page.getByRole("button", { name: "Bersihkan Penanda Demo", exact: true });
  await expect(amount).toBeVisible();
  const accountId = await account.evaluate((input) => {
    const list = input.getAttribute("list");
    return (list ? document.getElementById(list) : null)?.querySelector("option")?.value;
  });
  expect(accountId).toBeDefined();
  await page.evaluate(() => {
    sessionStorage.setItem("e2e-demo-simulate-offline", "1");
    window.dispatchEvent(new Event("offline"));
  });
  await account.fill(accountId!);
  await amount.fill("10000");
  await send.click();
  await expect(page.getByText("Belum terkirim, tersimpan di tab demo ini.")).toBeVisible();
  await page.evaluate(() => {
    sessionStorage.removeItem("e2e-demo-simulate-offline");
    window.dispatchEvent(new Event("online"));
  });
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(1);
  await expect(retire).toHaveCount(0);

  await page.evaluate(() => sessionStorage.setItem("e2e-demo-allow-marker-removal", "1"));
  await page.reload();
  await expect(retire).toBeVisible();
  await expect(send).toBeDisabled();
  await expect(amount).toHaveValue("");
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(0);

  // A BFCache restore revokes the displayed action even if the stored marker has not changed.
  await page.evaluate(() =>
    window.dispatchEvent(new PageTransitionEvent("pageshow", { persisted: true })),
  );
  await retire.click();
  await expect(retire).toHaveCount(0);
  await expect(send).toBeDisabled();

  await page.reload();
  await retire.click();
  await expect(account).toBeFocused();
  await expect(account).not.toHaveAttribute("readonly");
  await expect(amount).toHaveValue("");
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(0);
});
