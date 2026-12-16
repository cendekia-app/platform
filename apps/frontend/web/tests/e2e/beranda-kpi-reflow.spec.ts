import { expect, test } from "@playwright/test";

const cases = [
  { width: 390, fontSize: "200%", theme: "dark" },
  { width: 768, fontSize: "200%", theme: "light" },
  { width: 1440, fontSize: "100%", theme: "light" },
];

for (const { width, fontSize, theme } of cases) {
  test(`Beranda attendance KPI keeps its label, value and context at ${width}px and ${fontSize}`, async ({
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
    const card = page.getByRole("main").getByRole("link", { name: /Kehadiran murid.+hari ini/i });
    await expect(card).toBeVisible();
    await page.evaluate((size) => {
      document.documentElement.style.fontSize = size;
      return document.fonts.ready;
    }, fontSize);

    const fields = [
      card.getByText("Kehadiran murid", { exact: true }),
      card.getByText(/^[0-9,.]+%$/),
      card.getByText("hari ini", { exact: true }),
      card.getByText("Sakit, izin", { exact: true }),
      card.getByText(/^[+−][0-9,.]+%$/),
      card.getByText("dibanding periode lalu", { exact: true }),
    ];
    for (const field of fields) {
      // Read the rendered ranges: invisible ellipsized characters still remain in the DOM/accessibility tree.
      // oxlint-disable-next-line eslint/no-await-in-loop
      const visibleText = await field.evaluate((element) => {
        const box = element.getBoundingClientRect();
        const tile = element.closest("a")!.getBoundingClientRect();
        const left = Math.max(box.left, tile.left);
        const right = Math.min(box.right, tile.right);
        const range = document.createRange();
        range.selectNodeContents(element);
        const lines = [...range.getClientRects()].filter((line) => line.width > 0);
        return {
          text: element.textContent,
          fits:
            lines.length > 0 &&
            lines.every((line) => line.left >= left - 1 && line.right <= right + 1),
        };
      });
      expect(visibleText.fits, visibleText.text ?? "KPI text").toBe(true);
    }

    const positions = await card.evaluate((tile) => {
      const snippets = Array.from(tile.querySelectorAll("span")).filter(
        (node) => !node.childElementCount,
      );
      const change = snippets.find((node) => /^[+−][0-9,.]+%$/.test(node.textContent ?? ""));
      const caption = snippets.find((node) => node.textContent === "dibanding periode lalu");
      const label = snippets.find((node) => node.textContent === "Kehadiran murid");
      const arrow = change?.parentElement?.querySelector("svg");
      if (!change || !caption || !label || !arrow) return null;
      const delta = document.createRange();
      delta.selectNodeContents(change);
      const changeLines = Array.from(delta.getClientRects()).filter((rect) => rect.width > 0);
      const frame = tile.getBoundingClientRect();
      const icon = arrow.getBoundingClientRect();
      const changeBeforeCaption =
        (change.compareDocumentPosition(caption) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
      const captionBeforeTitle =
        (caption.compareDocumentPosition(label) & Node.DOCUMENT_POSITION_FOLLOWING) !== 0;
      return {
        changeLineCount: new Set(changeLines.map((rect) => Math.round(rect.top))).size,
        arrowFits: icon.width > 0 && icon.left >= frame.left - 1 && icon.right <= frame.right + 1,
        domOrder: changeBeforeCaption && captionBeforeTitle,
        visualOrder:
          change.getBoundingClientRect().bottom <= caption.getBoundingClientRect().top + 1 &&
          caption.getBoundingClientRect().bottom <= label.getBoundingClientRect().top + 1,
      };
    });
    expect(positions).toEqual({
      changeLineCount: 1,
      arrowFits: true,
      domOrder: true,
      visualOrder: true,
    });
    if (width === 390) {
      const main = await page.getByRole("main").evaluate((element) => ({
        client: element.clientWidth,
        scroll: element.scrollWidth,
      }));
      expect(main.scroll).toBe(main.client);
    }
  });
}
