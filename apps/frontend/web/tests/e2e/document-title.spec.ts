import { expect, test } from "@playwright/test";

test("the tab uses a short page title as workspace navigation changes", async ({
  page,
  isMobile,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await expect(page).toHaveTitle("Ringkasan | Cendekia");
  const documentStartedAt = await page.evaluate(() => performance.timeOrigin);

  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
  await page.getByRole("button", { name: "Tabungan" }).filter({ visible: true }).first().click();

  await expect(page).toHaveURL(/\/finance\/savings/);
  await expect(page).toHaveTitle("Tabungan | Cendekia");
  expect(await page.evaluate(() => performance.timeOrigin)).toBe(documentStartedAt);
  // This is a same-document SPA back step, not a second page load.
  await page.evaluate(() => window.history.back());
  await expect(page).toHaveURL(/\/\?unit=/);
  await expect(page).toHaveTitle("Ringkasan | Cendekia");
  expect(await page.evaluate(() => performance.timeOrigin)).toBe(documentStartedAt);
});

test("an existing placeholder uses its own page title", async ({ page }) => {
  await page.goto("/tasks");
  await expect(page.getByRole("heading", { name: "Tugas", level: 1 })).toBeVisible();
  await expect(page).toHaveTitle("Tugas | Cendekia");
});

test("refused and unknown pages do not disclose a route in the tab title", async ({ page }) => {
  await page.goto("/finance/savings");
  await expect(page.getByText("403", { exact: true })).toBeVisible();
  await expect(page).toHaveTitle("Cendekia");

  await page.goto("/jalan-tidak-dikenal");
  await expect(page.getByText("404", { exact: true })).toBeVisible();
  await expect(page).toHaveTitle("Cendekia");
});
