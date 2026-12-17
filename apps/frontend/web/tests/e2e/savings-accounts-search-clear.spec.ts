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
