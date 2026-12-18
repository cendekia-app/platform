import { expect, test, type Page } from "@playwright/test";

const names = [
  "Semua lembaga",
  "TK Bina Bangsa",
  "SD Bina Bangsa",
  "SMP Bina Bangsa",
  "SMA Bina Bangsa",
];

async function openUnitMenu(page: Page, width: number, text: number, rtl: boolean) {
  await page.setViewportSize({ width, height: 850 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  const workspace = page.getByRole("navigation", { name: "Lembaga aktif", exact: true });
  const trigger = (unit: string) =>
    workspace.getByRole("button", {
      name: `Pilih lembaga, sekarang ${unit}`,
      exact: true,
    });
  const current = trigger(names[0]!);
  await expect(current).toBeVisible();
  await page.locator("html").evaluate((node, size) => {
    node.style.fontSize = `${size}%`;
  }, text);
  if (rtl) await page.locator("html").evaluate((node) => node.setAttribute("dir", "rtl"));
  await current.focus();
  await page.keyboard.press("Enter");
  const menu = page.getByRole("menu");
  await expect(menu).toBeVisible();
  return { menu, trigger, current };
}

for (const [width, rtl] of [
  [320, false],
  [360, true],
] as const) {
  test(`workspace unit menu fits readable choices at ${width}px with 200% text`, async ({
    page,
  }) => {
    const { menu, trigger, current } = await openUnitMenu(page, width, 200, rtl);
    const route = page.url();
    const geometry = () =>
      menu.evaluate((node) => {
        const box = node.getBoundingClientRect();
        const viewportWidth = document.documentElement.clientWidth;
        return {
          bounds: Math.round(box.left) >= 0 && Math.round(box.right) <= viewportWidth,
          content: node.scrollWidth <= node.clientWidth + 1,
        };
      });
    await expect.poll(geometry).toEqual({ bounds: true, content: true });
    const choices = menu.getByRole("menuitemradio");
    await expect(choices).toHaveCount(names.length);
    const fits = await Promise.all(
      names.map(async (name) => {
        const choice =
          name === names[0]
            ? menu.getByRole("menuitemradio", { name: /^Semua lembaga\b/ })
            : menu.getByRole("menuitemradio", { name, exact: true });
        const label = choice.getByText(name, { exact: true });
        const ok = await label.evaluate((node) => {
          const r = node.getBoundingClientRect();
          const range = document.createRange();
          range.selectNodeContents(node);
          return [...range.getClientRects()].every(
            (text) => text.left >= r.left - 1 && text.right <= r.right + 1,
          );
        });
        return { name, ok };
      }),
    );
    for (const { name, ok } of fits) {
      expect(ok, name).toBe(true);
    }
    const overview = menu.getByRole("menuitemradio", { name: /^Semua lembaga\b/ });
    const tk = menu.getByRole("menuitemradio", { name: names[1], exact: true });
    const sd = menu.getByRole("menuitemradio", { name: names[2], exact: true });
    await expect(overview).toHaveAttribute("aria-checked", "true");
    await expect(sd).toHaveAccessibleDescription(/^SD\s*641 murid$/);
    await page.keyboard.press("Home");
    await expect(overview).toBeFocused();
    await page.keyboard.press("ArrowDown");
    await expect(tk).toBeFocused();
    await page.keyboard.press("ArrowDown");
    await expect(sd).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(current).toBeFocused();
    await expect(page).toHaveURL(route);

    await page.keyboard.press("Enter");
    await sd.focus();
    await page.keyboard.press("Enter");
    await expect(trigger(names[2]!)).toBeVisible();
    await expect(page).toHaveURL(/unit=/);
    await trigger(names[2]!).focus();
    await page.keyboard.press("Enter");
    await expect(sd).toHaveAttribute("aria-checked", "true");
    await expect(choices).toHaveCount(names.length);
    await expect.poll(geometry).toEqual({ bounds: true, content: true });
  });
}

test("workspace unit menu keeps its usual 288px width on desktop", async ({ page }) => {
  const { menu } = await openUnitMenu(page, 1440, 100, false);
  await expect.poll(async () => Math.round((await menu.boundingBox())?.width ?? 0)).toBe(288);
});
