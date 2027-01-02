import { expect, test } from "@playwright/test";

const top = (element: Element) => element.getBoundingClientRect().top;

test("Beranda aligns rupiah and attendance figures in the same row", async ({ page }) => {
  await page.setViewportSize({ width: 1920, height: 1041 });
  await page.clock.setFixedTime(new Date("2026-12-16T12:00:00+07:00"));
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  const main = page.getByRole("main");
  const attendance = main.getByRole("link", { name: /Hadir hari ini/i });
  const savings = main.getByRole("link", { name: /Tabungan murid/i });
  const percent = attendance.getByText(/^[\d,.]+%$/);
  const amount = savings.getByText(/^[\d,.]+$/).first();
  await expect(percent).toBeVisible();
  await expect(amount).toBeVisible();
  const queue = main.getByRole("heading", { name: "Menunggu Anda" });
  await expect(queue).toBeVisible();
  await page.evaluate(() => document.fonts.ready);
  await expect(amount).toHaveCSS(
    "font-size",
    await percent.evaluate((el) => getComputedStyle(el).fontSize),
  );
  expect(Math.abs((await amount.evaluate(top)) - (await percent.evaluate(top)))).toBeLessThan(1);
  expect(await queue.evaluate(top)).toBeGreaterThan(await percent.evaluate(top));
  const queueCard = main
    .locator("section")
    .filter({ has: page.getByRole("heading", { name: "Menunggu Anda" }) });
  const toggle = queueCard.getByRole("button", { name: "Lihat semua", exact: true });
  await toggle.click();
  expect(await queueCard.getByRole("link").count()).toBeGreaterThan(2);
  expect(await queueCard.evaluate((el) => el.clientWidth === el.parentElement?.clientWidth)).toBe(
    true,
  );
  await main.getByRole("button", { name: "Ringkas", exact: true }).click();
  await expect(toggle).toBeFocused();
});

const cases = [
  { width: 360, fontSize: "200%", theme: "dark" },
  { width: 390, fontSize: "200%", theme: "dark" },
  { width: 768, fontSize: "200%", theme: "light" },
  { width: 1440, fontSize: "100%", theme: "light" },
];

for (const { width, fontSize, theme } of cases) {
  test(`Beranda attendance KPI keeps its label, value and context at ${width}px and ${fontSize}`, async ({
    page,
  }) => {
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.setViewportSize({ width, height: 900 });
    await page.clock.setFixedTime(new Date("2026-12-16T12:00:00+07:00"));
    await page.goto("/");
    await page
      .getByRole("button", { name: /Semua lembaga/ })
      .filter({ visible: true })
      .first()
      .click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(page).toHaveURL(/unit=/);
    const card = page.getByRole("main").getByRole("link", { name: /Hadir hari ini/i });
    await expect(card).toBeVisible();
    await page.evaluate((size) => {
      document.documentElement.style.fontSize = size;
      return document.fonts.ready;
    }, fontSize);

    const fields = [
      card.getByText("Hadir hari ini", { exact: true }),
      card.getByText(/^[0-9,.]+%$/),
      card.getByText(/\d+ dari \d+ rombel/),
      card.getByText("Sakit, izin", { exact: true }),
      card.getByText("Alpa", { exact: true }),
    ];
    await Promise.all(
      fields.map(async (field) => {
        // Read the rendered ranges: invisible ellipsized characters still remain in the DOM/accessibility tree.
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
      }),
    );

    if (width <= 390) {
      const main = await page.getByRole("main").evaluate((element) => ({
        client: element.clientWidth,
        scroll: element.scrollWidth,
      }));
      expect(main.scroll).toBe(main.client);
    }
  });
}
