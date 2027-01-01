import { devices, expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

const long = "SD Contoh Pendidikan Bersama bagi Semua Anak Nusantara Barat";

for (const { width, observer } of [
  { width: 320, observer: true },
  { width: 360, observer: true },
  { width: 320, observer: false },
  { width: 360, observer: false },
]) {
  const mode = observer ? "" : " without ResizeObserver";
  test(`a principal can read a clipped school name without switching schools at ${width}px${mode}`, async ({
    browser,
  }) => {
    const principal = await asRole(browser, "principal", { width });
    await principal.goto("/");
    const baseURL = new URL(principal.url()).origin;
    await principal.context().close();
    const page = await browser.newPage({
      ...devices["Pixel 7"],
      baseURL,
      viewport: { width, height: 780 },
      locale: "id-ID",
      serviceWorkers: "block",
    });
    const home = `/?unit=${school().units[0]}`;
    if (!observer)
      await page.addInitScript(() => {
        Reflect.deleteProperty(window, "ResizeObserver");
      });
    const workspace = page.getByRole("navigation", { name: "Lembaga aktif" });
    let name = long;
    await page.route("**/api/v1/org/me/units**", async (route) => {
      const response = await route.fetch();
      const data = await response.json();
      expect(data.items).toHaveLength(1);
      data.items[0].unit.name = name;
      await route.fulfill({ response, json: data });
    });
    await page.goto(home);
    const current = workspace.getByRole("button", { name: long, exact: true });
    await expect(current).toBeVisible();
    const menu = page.getByRole("button", { name: "Buka menu", exact: true });
    await menu.tap();
    await expect(page.getByRole("dialog")).toBeVisible();
    await page.keyboard.press("Escape");
    await expect(menu).toBeFocused();
    const url = page.url();
    const label = page.getByRole("dialog", { name: long }).getByText(long, { exact: true });
    for (const input of ["touch", "keyboard"]) {
      if (input === "touch") await current.tap();
      else await current.press("Enter");
      await expect(label).toBeInViewport({ ratio: 1 });
      expect(
        await label.evaluate(
          (node) => node.scrollWidth <= node.clientWidth && node.scrollHeight <= node.clientHeight,
        ),
      ).toBe(true);
      await page.keyboard.press("Escape");
      await expect(label).toBeHidden();
      await expect(current).toBeFocused();
      await expect(page).toHaveURL(url);
    }
    name = "SD Contoh";
    await page.reload();
    await expect(workspace.getByText(name, { exact: true })).toBeVisible();
    await expect(workspace.getByRole("button")).toHaveCount(0);
    await page.context().close();
  });
}
