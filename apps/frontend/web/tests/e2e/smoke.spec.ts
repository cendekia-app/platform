import { expect, test } from "@playwright/test";

test("home page loads and the Tabungan menu opens", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.getByRole("link", { name: "Tabungan" }).filter({ visible: true }).first().click();
  await expect(page).toHaveURL(/\/finance\/savings/);
});
