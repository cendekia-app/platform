import { expect, test, type Page } from "@playwright/test";

async function openAccounts(page: Page, width: number, enlarged: boolean, rtl = false) {
  await page.setViewportSize({ width, height: 850 });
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
  const table = page.getByRole("table", { name: "Rekening", exact: true });
  await expect(table).toBeVisible();
  await page.locator("html").evaluate(
    (root, setup) => {
      root.style.fontSize = setup.enlarged ? "200%" : "100%";
      if (setup.rtl) root.setAttribute("dir", "rtl");
    },
    { enlarged, rtl },
  );
  const trigger = page.getByRole("button", { name: "Tampilan", exact: true });
  await trigger.focus();
  await page.keyboard.press("Enter");
  const menu = page.getByRole("menu");
  await expect(menu).toBeVisible();
  return { menu, trigger, table };
}

for (const [width, rtl] of [
  [320, false],
  [390, true],
] as const) {
  test(`Tampilan fits at ${width}px with enlarged text and keyboard access`, async ({ page }) => {
    const { menu, trigger, table } = await openAccounts(page, width, true, rtl);
    const route = page.url();
    const measure = () =>
      menu.evaluate((node) => {
        const r = node.getBoundingClientRect();
        const viewport = document.documentElement.clientWidth;
        return {
          bounds: Math.round(r.left) >= 0 && Math.round(r.right) <= viewport,
          scrollFits: node.scrollWidth <= node.clientWidth + 1,
          width: Math.round(r.width),
          viewport,
        };
      });
    await expect.poll(measure).toMatchObject({ bounds: true, scrollFits: true });

    const nis = menu.getByRole("menuitemcheckbox", { name: "NIS", exact: true });
    const rombel = menu.getByRole("menuitemcheckbox", { name: "Rombel", exact: true });
    const compact = menu.getByRole("menuitemradio", { name: "Rapat", exact: true });
    const comfortable = menu.getByRole("menuitemradio", { name: "Lega", exact: true });
    const column = table.getByRole("columnheader", { name: "Rombel", exact: true });
    await page.keyboard.press("Home");
    await expect(nis).toBeFocused();
    await page.keyboard.press("ArrowDown");
    await expect(rombel).toBeFocused();
    await page.keyboard.press("Space");
    await expect(rombel).toHaveAttribute("aria-checked", "false");
    await expect(column).toHaveCount(0);
    await expect(menu).toBeVisible();
    await page.keyboard.press("End");
    await expect(
      menu.getByRole("menuitem", { name: "Atur ulang tampilan", exact: true }),
    ).toBeFocused();
    await page.keyboard.press("ArrowUp");
    await expect(compact).toBeFocused();
    await page.keyboard.press("Space");
    await expect(menu).toHaveCount(0);
    await expect(trigger).toBeFocused();

    await page.keyboard.press("Enter");
    await expect(compact).toHaveAttribute("aria-checked", "true");
    await expect(comfortable).toHaveAttribute("aria-checked", "false");
    await expect(nis).toBeFocused();
    await page.keyboard.press("End");
    await expect(
      menu.getByRole("menuitem", { name: "Atur ulang tampilan", exact: true }),
    ).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(menu).toHaveCount(0);
    await expect(trigger).toBeFocused();
    await page.keyboard.press("Enter");
    await expect(rombel).toHaveAttribute("aria-checked", "true");
    await expect(comfortable).toHaveAttribute("aria-checked", "true");
    await page.keyboard.press("Escape");
    await expect(menu).toHaveCount(0);
    await expect(trigger).toBeFocused();
    await expect(column).toBeVisible();
    await expect(page).toHaveURL(route);
  });
}

test("Tampilan retains its 240px desktop width at normal text", async ({ page }) => {
  const { menu, trigger } = await openAccounts(page, 1440, false);
  await expect.poll(async () => Math.round((await menu.boundingBox())?.width ?? 0)).toBe(240);
  await page.keyboard.press("Escape");
  await expect(trigger).toBeFocused();
});
