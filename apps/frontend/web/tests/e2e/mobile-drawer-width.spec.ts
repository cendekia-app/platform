import { expect, test } from "@playwright/test";

test.use({ reducedMotion: "reduce" });

const fitsDrawer = (element: Element, text: boolean) => {
  const bounds = element.closest('[role="dialog"]')!.getBoundingClientRect();
  const start = Math.max(0, bounds.left);
  const end = Math.min(window.innerWidth, bounds.right);
  const range = document.createRange();
  range.selectNodeContents(element);
  const painted = text
    ? Array.from(range.getClientRects()).filter((rect) => rect.width > 0)
    : [element.getBoundingClientRect()];
  return (
    painted.length > 0 && painted.every((rect) => rect.left >= start - 1 && rect.right <= end + 1)
  );
};

for (const [theme, width] of [
  ["light", 390],
  ["dark", 390],
  ["light", 360],
] as const) {
  test(`the drawer contains its trial labels and action at ${width}px and 200% text in ${theme}`, async ({
    page,
  }) => {
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/");
    const originalUrl = page.url();
    await page.evaluate(async () => {
      document.documentElement.style.fontSize = "200%";
      await document.fonts.ready;
    });

    const opener = page.getByRole("button", { name: "Buka menu", exact: true });
    await opener.focus();
    await page.keyboard.press("Enter");
    const drawer = page.getByRole("dialog", { name: "Menu", exact: true });
    await expect(drawer.getByRole("button", { name: "Tutup menu", exact: true })).toBeFocused();

    const title = drawer.getByText("Uji coba Pembelajaran", { exact: true });
    const expiry = drawer.getByText(/^Sampai /);
    const action = drawer.getByRole("button", { name: "Lihat modul", exact: true });
    await expect(title).toBeVisible();
    await expect(expiry).toBeVisible();
    await expect(action).toBeVisible();
    if (theme === "dark") await expect(page.locator("html")).toHaveClass(/\bdark\b/);
    else await expect(page.locator("html")).not.toHaveClass(/\bdark\b/);

    await expect
      .poll(async () => ({
        title: await title.evaluate(fitsDrawer, true),
        expiry: await expiry.evaluate(fitsDrawer, true),
        action: await action.evaluate(fitsDrawer, false),
        sidebar: await drawer.locator("aside").evaluate(fitsDrawer, false),
      }))
      .toEqual({ title: true, expiry: true, action: true, sidebar: true });

    await action.click({ trial: true });
    await action.focus();
    await page.keyboard.press("Escape");
    await expect(drawer).toBeHidden();
    await expect(opener).toBeFocused();
    await expect(page).toHaveURL(originalUrl);
  });
}

test("the desktop sidebar keeps its expanded width token", async ({ page, isMobile }) => {
  test.skip(isMobile, "The desktop layout is covered in the desktop project.");
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto("/");
  const sidebar = page.locator("[data-desktop-sidebar]");
  await expect(sidebar).toBeVisible();
  await expect
    .poll(() => sidebar.evaluate((element) => element.getBoundingClientRect().width))
    .toBe(280);
  await expect(page.getByRole("button", { name: "Buka menu", exact: true })).toBeHidden();
});
