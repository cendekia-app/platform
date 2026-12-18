import { expect, test, type Locator, type Page } from "@playwright/test";

async function openAccounts(page: Page, width: number, text: number, rtl = false) {
  await page.setViewportSize({ width, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  const unit = new URL(page.url()).searchParams.get("unit")!;
  await page.goto(`/finance/savings?unit=${encodeURIComponent(unit)}`);
  await expect(page.getByRole("table", { name: "Rekening", exact: true })).toBeVisible();
  await page.locator("html").evaluate(
    (root, settings) => {
      root.style.fontSize = `${settings.text}%`;
      if (settings.rtl) root.setAttribute("dir", "rtl");
    },
    { text, rtl },
  );
  const button = page.getByRole("button", { name: "Ekspor", exact: true });
  return { button, menu: page.getByRole("menu") };
}

async function applyClassFilter(page: Page) {
  const filter = page.getByRole("button", { name: /^Filter/ });
  await filter.click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "Rombel" }).click();
  await page.getByRole("option", { name: "6C" }).click();
  await dialog.getByRole("button", { name: "Terapkan" }).click();
  await expect(filter).toHaveAttribute("aria-pressed", "true");
  return filter;
}

async function expectNamedScopes(page: Page, menu: Locator) {
  const shown = menu.getByRole("menuitem", { name: "CSV, Tampilan ini", exact: true });
  const all = menu.getByRole("menuitem", { name: "CSV, Semua data", exact: true });
  await page.keyboard.press("Home");
  await expect(shown).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(
    menu.getByRole("menuitem", { name: "Excel, Tampilan ini", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(
    menu.getByRole("menuitem", { name: "PDF, Tampilan ini", exact: true }),
  ).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(all).toBeFocused();
}

function geometry(menu: Locator) {
  return menu.evaluate((node) => {
    const r = node.getBoundingClientRect();
    return {
      inViewport:
        Math.round(r.left) >= 0 && Math.round(r.right) <= document.documentElement.clientWidth,
      contentFits: node.scrollWidth <= node.clientWidth + 1,
      width: Math.round(r.width),
    };
  });
}

for (const [width, rtl] of [
  [320, false],
  [390, true],
] as const) {
  test(`Ekspor stays in the viewport at ${width}px and 200% text`, async ({ page }) => {
    let downloads = 0;
    page.on("download", () => {
      downloads++;
    });
    const { button, menu } = await openAccounts(page, width, 200, rtl);
    const unitRoute = page.url();
    await button.focus();
    await page.keyboard.press("Enter");
    await expect(menu).toBeVisible();
    await expect.poll(() => geometry(menu)).toMatchObject({ inViewport: true, contentFits: true });
    await page.keyboard.press("Home");
    await expect(menu.getByRole("menuitem", { name: /^CSV/ })).toBeFocused();
    await page.keyboard.press("ArrowDown");
    await expect(menu.getByRole("menuitem", { name: /^Excel/ })).toBeFocused();
    await page.keyboard.press("End");
    await expect(menu.getByRole("menuitem", { name: /^PDF/ })).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(button).toBeFocused();

    const filter = await applyClassFilter(page);
    await button.focus();
    await page.keyboard.press("Enter");
    await expect(menu.getByText("Tampilan ini", { exact: true })).toBeVisible();
    await expect(menu.getByText("Semua data", { exact: true })).toBeAttached();
    await expectNamedScopes(page, menu);
    await expect.poll(() => geometry(menu)).toMatchObject({ inViewport: true, contentFits: true });
    await page.keyboard.press("Escape");
    await expect(button).toBeFocused();
    await expect(filter).toHaveAttribute("aria-pressed", "true");
    await expect(page).toHaveURL(unitRoute);
    const cells = page
      .getByRole("table", { name: "Rekening", exact: true })
      .locator("tbody td:last-child");
    await expect(cells.first()).toHaveText("6C");
    expect(new Set(await cells.allTextContents())).toEqual(new Set(["6C"]));
    expect(downloads).toBe(0);
  });
}

test("Ekspor keeps its usual minimum width at normal desktop text", async ({ page }) => {
  const { button, menu } = await openAccounts(page, 1440, 100);
  await button.focus();
  await page.keyboard.press("Enter");
  await expect.poll(() => geometry(menu)).toMatchObject({ width: 224, inViewport: true });
  await page.keyboard.press("Escape");
  await expect(button).toBeFocused();
  const unitRoute = page.url();
  const filter = await applyClassFilter(page);
  await button.focus();
  await page.keyboard.press("Enter");
  await expectNamedScopes(page, menu);
  await page.keyboard.press("Escape");
  await expect(button).toBeFocused();
  await expect(filter).toHaveAttribute("aria-pressed", "true");
  await expect(page).toHaveURL(unitRoute);
});

test("the foundation document menu uses the same responsive width without changing formats", async ({
  page,
}) => {
  let downloads = 0;
  page.on("download", () => {
    downloads++;
  });
  await page.setViewportSize({ width: 320, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  const button = page.getByRole("button", { name: "Unduh", exact: true });
  await expect(button).toBeVisible();
  await page.locator("html").evaluate((root) => {
    root.style.fontSize = "200%";
  });
  await button.focus();
  await page.keyboard.press("Enter");
  const menu = page.getByRole("menu");
  await expect(menu.getByText("Format dokumen", { exact: true })).toBeVisible();
  await expect(menu.getByRole("menuitem")).toHaveCount(2);
  await expect.poll(() => geometry(menu)).toMatchObject({ inViewport: true, contentFits: true });
  await page.keyboard.press("Home");
  await expect(menu.getByRole("menuitem", { name: /^Word/ })).toBeFocused();
  await page.keyboard.press("ArrowDown");
  await expect(menu.getByRole("menuitem", { name: /^PDF/ })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(button).toBeFocused();
  expect(downloads).toBe(0);
});
