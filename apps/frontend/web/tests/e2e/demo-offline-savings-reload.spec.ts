import { expect, test } from "@playwright/test";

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
    await page.getByLabel(`ID rekening murid, baris ${index + 1}`, { exact: true }).fill(accountId);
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
  await expect(
    page.getByText("Penyimpanan tab demo tidak dapat diperiksa. Pengiriman diblokir.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Catat setoran", exact: true })).toBeDisabled();
  await page.evaluate(() => window.dispatchEvent(new Event("online")));
  await expect(page.getByText(/^Setoran 1 murid tercatat$/i)).toHaveCount(0);
});
