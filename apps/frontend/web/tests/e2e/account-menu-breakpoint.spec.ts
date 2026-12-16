import { expect, test } from "@playwright/test";

for (const width of [1023, 390]) {
  test(`a desktop account menu dismisses safely on resize to ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width: 1024, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("/tasks");
    const original = page.url();

    const profile = page
      .getByRole("complementary")
      .getByRole("button", { name: /Hana Prameswari/ });
    const menu = page.getByRole("menu");
    await profile.press("Enter");
    await expect(menu.getByRole("menuitem", { name: "Pengaturan akun" })).toBeFocused();

    await page.setViewportSize({ width, height: 900 });
    await expect(menu).toHaveCount(0);
    const opener = page.getByRole("button", { name: "Buka menu" });
    await expect(opener).toBeFocused();
    await expect(page).toHaveURL(original);

    await page.keyboard.press("Enter");
    const drawer = page.getByRole("dialog", { name: "Menu" });
    await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(opener).toBeFocused();

    await page.setViewportSize({ width: 1024, height: 900 });
    await expect(profile).toBeVisible();
    await expect(menu).toHaveCount(0);
    await profile.press("Enter");
    await page.keyboard.press("Escape");
    await expect(profile).toBeFocused();
  });
}
