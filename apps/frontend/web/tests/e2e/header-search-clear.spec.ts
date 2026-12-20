import { expect, test } from "@playwright/test";

test("clearing a page search never activates its selected result", async ({ page, isMobile }) => {
  await page.setViewportSize({ width: isMobile ? 320 : 360, height: 780 });
  await page.goto("/");
  if (!isMobile)
    await page.locator("html").evaluate((root) => {
      root.style.fontSize = "200%";
    });
  const original = page.url();
  const trigger = page.getByRole("button", { name: "Cari", exact: true });
  await trigger.focus();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Cari halaman" });
  const input = dialog.getByRole("combobox");
  await expect(input).toBeFocused();
  await input.fill("Lembaga");
  const match = dialog.getByRole("option", { name: /^Lembaga/ }).first();
  await expect(match).toBeVisible();
  await expect(dialog.getByRole("option", { name: /^Ringkasan/ })).toHaveCount(0);
  await match.hover();
  await expect(input).toBeFocused();
  await expect(match).toHaveAttribute("aria-selected", "true");

  const clear = dialog.getByRole("button", { name: "Hapus pencarian", exact: true });
  await expect(clear).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(clear).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(input).toHaveValue("");
  await expect(input).toBeFocused();
  await expect(dialog.getByRole("option", { name: /^Tugas/ }).first()).toBeVisible();
  await expect(page).toHaveURL(original);

  await page.keyboard.press("Escape");
  await expect(dialog).not.toBeVisible();
  await expect(trigger).toBeFocused();
});

test("Escape restores focus to the header search control", async ({ page }) => {
  await page.goto("/");
  const trigger = page.getByRole("button", { name: "Cari", exact: true });
  await trigger.focus();
  await page.keyboard.press("Enter");
  const dialog = page.getByRole("dialog", { name: "Cari halaman" });
  await expect(dialog.getByRole("combobox")).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(dialog).not.toBeVisible();
  await expect(trigger).toBeFocused();
});

test("clearing works by tap at 320px with enlarged text", async ({ page, isMobile }) => {
  test.skip(!isMobile, "This check uses a touch-enabled browser profile.");
  await page.setViewportSize({ width: 320, height: 780 });
  await page.goto("/");
  if (!isMobile)
    await page.locator("html").evaluate((root) => {
      root.style.fontSize = "200%";
    });
  const original = page.url();
  await page.getByRole("button", { name: "Cari", exact: true }).tap();
  const dialog = page.getByRole("dialog", { name: "Cari halaman" });
  const input = dialog.getByRole("combobox");
  await page.addStyleTag({ content: "html { font-size: 200% !important; }" });
  await input.fill("Lembaga");
  const clear = dialog.getByRole("button", { name: "Hapus pencarian", exact: true });
  await expect(clear).toBeInViewport();
  await clear.tap();

  await expect(input).toHaveValue("");
  await expect(input).toBeFocused();
  await expect(dialog).toBeVisible();
  await expect(page).toHaveURL(original);
});
