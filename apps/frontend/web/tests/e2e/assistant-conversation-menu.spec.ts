import { expect, test } from "@playwright/test";

for (const theme of ["light", "dark"] as const) {
  test(`Kia options fit a phone with enlarged text in ${theme}`, async ({ page }, info) => {
    const width = info.project.name === "mobile" ? 390 : 320;
    await page.setViewportSize({ width, height: 820 });
    await page.emulateMedia({ colorScheme: theme });
    await page.goto("/");
    await page.addStyleTag({ content: "html { font-size: 200% }" });

    await page.getByRole("button", { name: "Asisten AI", exact: true }).click();
    const options = page.getByRole("button", { name: "Opsi percakapan", exact: true });
    await options.focus();
    await page.keyboard.press("Enter");
    const menu = page.getByRole("menu");
    await expect(menu).toBeVisible();

    await expect
      .poll(async () => {
        const box = await menu.boundingBox();
        return !!box && box.x >= -1 && box.x + box.width <= width + 1;
      })
      .toBe(true);

    await Promise.all(
      ["Percakapan baru", "Tutup panel"].map(async (entry) => {
        const option = menu.getByRole("menuitem", { name: entry, exact: true });
        await expect(option).toBeVisible();
        const clips = await option.evaluate(
          (el) => el.scrollWidth > el.clientWidth + 1 || el.scrollHeight > el.clientHeight + 1,
        );
        expect(clips).toBe(false);
      }),
    );

    await page.keyboard.press("Escape");
    await expect(menu).toBeHidden();
    await expect(options).toBeFocused();
  });
}
