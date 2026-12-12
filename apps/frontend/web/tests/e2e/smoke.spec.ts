import { expect, test } from "@playwright/test";

test("home page loads and the class deposits page opens from the Tabungan menu", async ({
  page,
  isMobile,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
  await page.getByRole("button", { name: "Tabungan" }).filter({ visible: true }).first().click();
  await page.getByRole("link", { name: "Setoran Kelas" }).filter({ visible: true }).first().click();
  await expect(page).toHaveURL(/\/finance\/savings/);
});
