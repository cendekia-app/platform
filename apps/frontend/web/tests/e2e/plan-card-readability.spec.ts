import { expect, test } from "@playwright/test";

const cases = [
  { width: 390, scale: 2, theme: "light" },
  { width: 390, scale: 2, theme: "dark" },
  { width: 1440, scale: 1, theme: "light" },
];

for (const { width, scale, theme } of cases) {
  test(`module names and states stay readable at ${width}px and ${scale * 100}% text in ${theme}`, async ({
    page,
    isMobile,
  }) => {
    test.skip(isMobile, "This suite sets every tested width itself.");
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/");
    const menu = page.getByRole("button", { name: "Buka menu", exact: true });
    if (width === 390) await menu.click();
    const root = page.locator("html");
    if (theme === "dark") {
      await expect(root).toHaveClass(/\bdark\b/);
    } else {
      await expect(root).not.toHaveClass(/\bdark\b/);
    }
    await page.evaluate(
      (size) => {
        document.documentElement.style.fontSize = size;
        return document.fonts.ready;
      },
      `${scale * 100}%`,
    );

    const progress = page.getByRole("progressbar", { name: "Uji coba Pembelajaran" });
    await expect(progress).toHaveAttribute("value", "80");
    const open = page.getByRole("button", { name: "Lihat modul" });
    await open.press("Enter");
    const dialog = page.getByRole("dialog", { name: "Modul lembaga" });
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText("Uji coba", { exact: true })).toBeVisible();
    await expect(dialog.getByText("Belum aktif", { exact: true }).first()).toBeVisible();

    const rows = dialog.getByRole("listitem");
    const readings = await rows.evaluateAll((items) =>
      items.map((item) => {
        const text = (index: number) => {
          const element = item.children[index]!;
          const range = document.createRange();
          range.selectNodeContents(element);
          const bounds = element.getBoundingClientRect();
          const rowBounds = item.getBoundingClientRect();
          const lines = Array.from(range.getClientRects()).filter((rect) => rect.width > 0);
          return {
            font: Number.parseFloat(getComputedStyle(element).fontSize),
            fitsRow: lines.every(
              (line) => line.top >= rowBounds.top - 1 && line.bottom <= rowBounds.bottom + 1,
            ),
            fitsWidth:
              lines.length > 0 &&
              lines.every((line) => line.left >= bounds.left - 1 && line.right <= bounds.right + 1),
          };
        };
        return { name: item.children[1]?.textContent, label: text(1), status: text(2) };
      }),
    );
    expect(readings.length).toBeGreaterThan(1);
    expect
      .soft(readings.filter(({ status }) => status.font < 14 * scale).map(({ name }) => name))
      .toEqual([]);
    expect
      .soft(
        readings
          .filter(({ label, status }) => !label.fitsWidth || !status.fitsWidth)
          .map(({ name }) => name),
      )
      .toEqual([]);
    expect
      .soft(
        readings
          .filter(({ label, status }) => !label.fitsRow || !status.fitsRow)
          .map(({ name }) => name),
      )
      .toEqual([]);

    const last = rows.last();
    await last.scrollIntoViewIfNeeded();
    await expect(last).toBeInViewport({ ratio: 1 });
    const horizontalOverflow = await dialog
      .locator('[data-slot="dialog-body"]')
      .evaluate((body) => body.scrollWidth - body.clientWidth);
    expect(horizontalOverflow).toBeLessThanOrEqual(1);
    await page.keyboard.press("Escape");
    await expect(dialog).toBeHidden();
    await expect(open).toBeFocused();
  });
}
