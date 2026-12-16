import { expect, test } from "@playwright/test";

const cases = [
  { width: 390, fontSize: "200%", theme: "dark", stacked: true },
  { width: 768, fontSize: "200%", theme: "light", stacked: false },
  { width: 1440, fontSize: "100%", theme: "light", stacked: false },
];

for (const { width, fontSize, theme, stacked } of cases) {
  test(`Beranda grade rows fit and retain their values at ${width}px and ${fontSize}`, async ({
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
      has: page.getByRole("heading", { name: "Rata-rata nilai per tingkat", exact: true }),
    });
    const rows = chart.getByRole("listitem");
    await expect(rows).toHaveCount(6);
    await page.evaluate((size) => {
      document.documentElement.style.fontSize = size;
      return document.fonts.ready;
    }, fontSize);

    const layouts = await rows.evaluateAll((items) =>
      items.map((row) => {
        const [label, track] = row.children;
        const [fill, chip] = track?.children ?? [];
        if (!label || !track || !(fill instanceof HTMLElement) || !chip) return null;
        const flow = row.getBoundingClientRect();
        const bar = track.getBoundingClientRect();
        const ink = fill.getBoundingClientRect();
        const rate = chip.getBoundingClientRect();
        const title = label.getBoundingClientRect();
        const range = document.createRange();
        range.selectNodeContents(label);

        return {
          label: label.textContent,
          trackFits: bar.width > 0 && bar.left >= flow.left - 1 && bar.right <= flow.right + 1,
          fillFits: ink.left >= bar.left - 1 && ink.right <= bar.right + 1,
          chipFits: rate.left >= bar.left - 1 && rate.right <= bar.right + 1,
          labelFits: [...range.getClientRects()].every(
            (rect) => rect.left >= title.left - 1 && rect.right <= title.right + 1,
          ),
          stacked: bar.top >= title.bottom,
          display: chip.textContent,
          tag: fill.textContent,
          ratio: Number.parseFloat(fill.style.getPropertyValue("--w")),
        };
      }),
    );
    expect(layouts.map((row) => row?.label)).toEqual([
      "Kelas 1",
      "Kelas 2",
      "Kelas 3",
      "Kelas 4",
      "Kelas 5",
      "Kelas 6",
    ]);
    for (const layout of layouts) {
      expect(layout, JSON.stringify(layout)).toMatchObject({
        trackFits: true,
        fillFits: true,
        chipFits: true,
        labelFits: true,
        stacked,
      });
      expect(layout?.display).toBe(`${layout?.tag}%`);
      expect(layout?.ratio).toBeCloseTo(Number.parseFloat(layout?.tag ?? ""));
    }
  });
}
