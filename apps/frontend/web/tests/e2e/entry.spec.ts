import { expect, test } from "@playwright/test";

test("select a synthetic account and return to the explicit foundation view", async ({
  page,
}, info) => {
  await page.setViewportSize({ width: info.project.name === "mobile" ? 360 : 1280, height: 850 });
  await page.goto("/demo");
  await expect(page.getByRole("heading", { name: "Pilih akun demo" })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.getByRole("link", { name: "Super admin" }).click();
  await expect(page).toHaveURL(/persona=superadmin.*unit=overview/);
  await page.goto("/recover");
  await expect(page.getByRole("heading", { name: "Butuh bantuan untuk masuk?" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Pilih akun demo" })).toBeVisible();
});
