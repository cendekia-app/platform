import { expect, test } from "@playwright/test";

test("AC-011: the app shows its version and carries it in a meta tag", async ({ page }) => {
  await page.goto("/");
  await expect(page.locator('meta[name="cendekia-version"]')).toHaveAttribute("content", "dev");
  const menu = page.getByRole("button", { name: "Buka menu" });
  const version = page.getByText("Versi dev").filter({ visible: true });
  // The page starts slowly under load, so wait for either layout before choosing one.
  await expect(menu.or(version).first()).toBeVisible();
  if (await menu.isVisible()) await menu.click();
  await expect(version).toBeVisible();
});
