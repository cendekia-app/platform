import { expect, test } from "@playwright/test";

for (const [width, savingsRoute] of [
  [320, false],
  [360, false],
  [360, true],
  [390, false],
  [390, true],
  [1440, false],
] as const) {
  test(`current unit name fits at ${width}px, ${savingsRoute ? "Tabungan" : "Beranda"}`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("/");
    const header = page.getByRole("banner");
    const scope = header.getByRole("navigation", { name: "Lembaga aktif", exact: true });
    await scope
      .getByRole("button", { name: "Pilih lembaga, sekarang Semua lembaga", exact: true })
      .click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa", exact: true }).click();
    await expect(page).toHaveURL(/unit=/);
    if (savingsRoute) {
      const unit = new URL(page.url()).searchParams.get("unit")!;
      await page.goto(`/finance/savings?unit=${encodeURIComponent(unit)}`);
      await expect(page.getByRole("table", { name: "Rekening", exact: true })).toBeVisible();
    }
    await expect(page.locator("html")).toHaveCSS("font-size", "16px");
    await page.evaluate(() => document.fonts.ready);
    const active = scope.getByRole("button", {
      name: "Pilih lembaga, sekarang SD Bina Bangsa",
      exact: true,
    });
    const caption = active.getByText("SD Bina Bangsa", { exact: true });
    await expect(caption).toBeVisible();
    const measure = () =>
      caption.evaluate((node) => {
        const box = node.getBoundingClientRect();
        const range = document.createRange();
        range.selectNodeContents(node);
        const rects = Array.from(range.getClientRects());
        const header = node.closest("header")!;
        return {
          textFits:
            rects.length > 0 &&
            rects.every((r) => r.left >= box.left - 1 && r.right <= box.right + 1),
          headerFits: header.scrollWidth <= header.clientWidth + 1,
          captionWidth: Math.round(box.width),
          headerHeight: Math.round(header.getBoundingClientRect().height),
        };
      });
    await expect.poll(measure).toMatchObject({ textFits: true, headerFits: true });
    await expect(active).toBeInViewport({ ratio: 1 });
    if (width >= 390 && !savingsRoute) expect((await measure()).headerHeight).toBe(64);
  });
}
