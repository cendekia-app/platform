import { expect, test } from "@playwright/test";

const cases = [
  { width: 390, fontSize: "200%", theme: "dark" },
  { width: 768, fontSize: "200%", theme: "light" },
  { width: 1440, fontSize: "100%", theme: "light" },
];

for (const { width, fontSize, theme } of cases) {
  test(`Beranda heatmap preserves the visible percentages at ${width}px and ${fontSize}`, async ({
    page,
    isMobile,
  }) => {
    test.skip(isMobile, "This suite sets every tested width itself.");
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/");
    await page
      .getByRole("button", { name: /Semua lembaga/ })
      .filter({ visible: true })
      .first()
      .click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(page).toHaveURL(/unit=/);
    const chart = page.locator("main section").filter({
      has: page.getByRole("heading", { name: "Kehadiran per rombel", exact: true }),
    });
    const cells = chart.locator("figure span[title]");
    await expect(cells.first()).toBeVisible();
    await page.evaluate((size) => {
      document.documentElement.style.fontSize = size;
      return document.fonts.ready;
    }, fontSize);

    const readings = await cells.evaluateAll((tiles) =>
      tiles.map((tile) => {
        const title = tile.getAttribute("title");
        const bounds = tile.getBoundingClientRect();
        const content = tile.firstElementChild;
        if (!content) return { title, matches: false, fits: false };
        const range = document.createRange();
        range.selectNodeContents(content);
        const glyphs = Array.from(range.getClientRects()).filter((box) => box.width > 0);
        return {
          title,
          matches: title?.endsWith(`: ${content.textContent}`),
          fits:
            glyphs.length > 0 &&
            glyphs.every((box) => box.left >= bounds.left - 1 && box.right <= bounds.right + 1),
        };
      }),
    );
    expect(readings.length).toBeGreaterThan(0);
    expect(readings.filter(({ matches, fits }) => !matches || !fits)).toEqual([]);

    const viewport = chart.getByRole("region", { name: "Kehadiran per rombel", exact: true });
    const queue = page.locator("main section").filter({
      has: page.getByRole("heading", { name: "Menunggu keputusan", exact: true }),
    });
    const agenda = page.locator("main section").filter({
      has: page.getByRole("heading", { name: "Agenda pekan ini", exact: true }),
    });
    const finalDecision = queue.getByRole("link").last();
    const agendaLink = agenda.getByRole("link", { name: "Semua", exact: true });

    if (width === 390) {
      await expect(viewport).toHaveAttribute("tabindex", "0");
      await finalDecision.focus();
      await page.keyboard.press("Tab");
      await expect(viewport).toBeFocused();
      const lastColumn = cells.nth(3);
      const lastColumnIsExposed = () =>
        lastColumn.evaluate((cell) => {
          const clip = cell.closest("section")!.getBoundingClientRect();
          const bounds = cell.getBoundingClientRect();
          return bounds.left >= clip.left - 1 && bounds.right <= clip.right + 1;
        });
      expect(await lastColumnIsExposed()).toBe(false);
      for (let step = 0; step < 6; step++) {
        // oxlint-disable-next-line eslint/no-await-in-loop
        await page.keyboard.press("ArrowRight");
      }
      await expect.poll(lastColumnIsExposed).toBe(true);
      await page.keyboard.press("Tab");
      await expect(agendaLink).toBeFocused();

      await viewport.evaluate((element) => {
        element.scrollLeft = 0;
      });
      expect(await lastColumnIsExposed()).toBe(false);
      await viewport.hover();
      await page.mouse.wheel(520, 0);
      await expect.poll(lastColumnIsExposed).toBe(true);
    } else {
      await expect(viewport).not.toHaveAttribute("tabindex", "0");
      await finalDecision.focus();
      await page.keyboard.press("Tab");
      await expect(agendaLink).toBeFocused();
    }

    const fitsCard = await chart.evaluate((element) => element.scrollWidth === element.clientWidth);
    expect(fitsCard).toBe(true);
  });
}
