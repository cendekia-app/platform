import { expect, test } from "@playwright/test";

for (const width of [320, 1440]) {
  test(`Notifikasi is a named dialog and Escape restores focus at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 850 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("/");

    const bell = page.getByRole("button", { name: /^Notifikasi(?:,|$)/ });
    await bell.press("Enter");
    const dialog = page.getByRole("dialog");
    await expect(dialog.getByRole("heading", { name: "Notifikasi", exact: true })).toBeVisible();
    await expect(dialog).toHaveAccessibleName("Notifikasi");

    await page.keyboard.press("Escape");
    await expect(dialog).toHaveCount(0);
    await expect(bell).toBeFocused();
  });
}
