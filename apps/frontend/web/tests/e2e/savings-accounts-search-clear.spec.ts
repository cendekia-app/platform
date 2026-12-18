import { expect, test, type Page } from "@playwright/test";

async function openAccountSearch(page: Page) {
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  const unit = new URL(page.url()).searchParams.get("unit");
  if (!unit) throw new Error("Expected the selected synthetic unit");
  await page.goto(`/finance/savings?unit=${encodeURIComponent(unit)}`);
  await expect(page.getByRole("table", { name: "Rekening" })).toBeVisible();
  const search = page.getByRole("textbox", { name: "Cari nama atau NIS", exact: true });
  const clear = page.getByRole("button", { name: "Hapus pencarian", exact: true });
  return { search, clear };
}

for (const [key, width, rtl] of [
  ["Enter", 320, false],
  ["Space", 390, true],
] as const) {
  test(`AC-005: clearing account search with ${key} restores search focus at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    const { search, clear } = await openAccountSearch(page);
    await page.locator("html").evaluate((root, isRtl) => {
      root.style.fontSize = "200%";
      if (isRtl) root.setAttribute("dir", "rtl");
    }, rtl);

    await search.focus();
    await page.keyboard.type("a");
    await expect(search).toHaveValue("a");
    await page.keyboard.press("Tab");
    await expect(clear).toBeFocused();
    await page.keyboard.press(key);

    await expect(clear).toHaveCount(0);
    await expect(search).toHaveValue("");
    await expect(search).toBeFocused();
    await page.keyboard.type("b");
    await expect(search).toHaveValue("b");
    await expect(clear).toBeVisible();
    await page.keyboard.press("Backspace");
    await expect(search).toHaveValue("");
    await page.keyboard.press("Tab");
    await expect(page.getByRole("button", { name: "Filter", exact: true })).toBeFocused();
  });
}

test("pointer clear does not move focus back into account search", async ({ page, isMobile }) => {
  await page.setViewportSize({ width: isMobile ? 390 : 1024, height: 900 });
  const { search, clear } = await openAccountSearch(page);
  if (isMobile) await search.tap();
  await search.fill("a");
  if (isMobile) await clear.tap();
  else await clear.click();
  await expect(clear).toHaveCount(0);
  await expect(search).toHaveValue("");
  await expect(search).not.toBeFocused();
});

for (const [width, rtl] of [
  [320, false],
  [390, true],
] as const) {
  test(`AC-005: narrow account search shows its full label at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const { search, clear } = await openAccountSearch(page);
    await page.locator("html").evaluate((root, isRtl) => {
      root.style.fontSize = "200%";
      if (isRtl) root.setAttribute("dir", "rtl");
    }, rtl);
    await page.evaluate(() => document.fonts.ready);
    await expect(search).toHaveAccessibleName("Cari nama atau NIS");

    const measure = () =>
      search.evaluate((node: HTMLInputElement) => {
        const field = node.getBoundingClientRect();
        const label = node.labels?.[0];
        const range = document.createRange();
        if (label) range.selectNodeContents(label);
        const rects = Array.from(range.getClientRects());
        const style = getComputedStyle(node);
        const availableText =
          field.width -
          parseFloat(style.paddingLeft) -
          parseFloat(style.paddingRight) -
          parseFloat(style.borderLeftWidth) -
          parseFloat(style.borderRightWidth);
        const metrics = document.createElement("canvas").getContext("2d")!;
        const placeholderStyle = getComputedStyle(node, "::placeholder");
        metrics.font = `${placeholderStyle.fontWeight} ${placeholderStyle.fontSize} ${placeholderStyle.fontFamily}`;
        return {
          labelVisibleAbove:
            rects.length > 0 &&
            rects.every(
              (rect) =>
                rect.left >= field.left - 1 &&
                rect.right <= field.right + 1 &&
                rect.bottom <= field.top + 1,
            ),
          labelText: label?.textContent ?? null,
          placeholderWidth: Math.round(metrics.measureText(node.placeholder).width),
          availableText: Math.round(availableText),
          gapFromLabel: label ? field.top - label.getBoundingClientRect().bottom : null,
          inputWidth: Math.round(field.width),
        };
      });
    const empty = await measure();
    expect(empty.labelVisibleAbove, JSON.stringify(empty)).toBe(true);
    expect(empty.labelText).toBe("Cari nama atau NIS");
    await search.fill("a");
    await expect(clear).toBeVisible();
    await expect(search).toHaveAccessibleName("Cari nama atau NIS");
    const filled = await measure();
    expect(filled.labelVisibleAbove).toBe(true);
    expect(filled.gapFromLabel).toBe(empty.gapFromLabel);
    expect(filled.inputWidth).toBe(empty.inputWidth);
    expect(filled.availableText, JSON.stringify(filled)).toBeGreaterThanOrEqual(48);
    expect(empty.availableText, JSON.stringify(empty)).toBeGreaterThan(filled.availableText);
  });
}

test("wide account search retains the inline prompt without a visible extra row", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  const { search } = await openAccountSearch(page);
  await expect(search).toHaveAttribute("placeholder", "Cari nama atau NIS");
  await expect(search).toHaveAccessibleName("Cari nama atau NIS");
  const geometry = await search.evaluate((node: HTMLInputElement) => {
    const label = node.labels?.[0]?.getBoundingClientRect();
    return {
      fieldHeight: node.getBoundingClientRect().height,
      hasVisibleLabel: Boolean(label && label.height > 1),
    };
  });
  expect(geometry.hasVisibleLabel).toBe(false);
  expect(geometry.fieldHeight).toBe(36);
});
