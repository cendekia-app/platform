import { expect, test } from "@playwright/test";

for (const [width, theme] of [
  [320, "light"],
  [390, "dark"],
  [820, "dark"],
] as const) {
  test(`AC-020: the menu opens from the left at ${width}px in ${theme}`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.goto("/");

    const open = page.getByRole("button", { name: "Buka menu" });
    await open.click();
    const drawer = page.getByRole("dialog", { name: "Menu" });
    await expect(drawer).toBeVisible();
    await expect
      .poll(() =>
        drawer.evaluate((panel) => {
          const { left, top, width: panelWidth, height } = panel.getBoundingClientRect();
          return [left, top, panelWidth, height].map(Math.round);
        }),
      )
      .toEqual([0, 0, 280, 900]);
  });
}

test("AC-020: a named menu close is reachable and returns focus to the opener", async ({
  page,
  isMobile,
}) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.goto("/");
  const open = page.getByRole("button", { name: "Buka menu" });
  const url = page.url();
  await open.press("Enter");
  const drawer = page.getByRole("dialog", { name: "Menu" });
  const close = drawer.getByRole("button", { name: "Tutup menu" });
  await expect(close).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect
    .poll(() => drawer.evaluate((panel) => panel.contains(document.activeElement)))
    .toBe(true);
  await page.keyboard.press("Tab");
  await expect(close).toBeFocused();
  await expect(close).toBeInViewport({ ratio: 1 });

  if (isMobile) {
    await close.tap();
  } else {
    await page.keyboard.press("Space");
  }

  await expect(drawer).not.toBeVisible();
  await expect(open).toBeFocused();
  await expect(page).toHaveURL(url);
});
