import { expect, test } from "@playwright/test";

for (const [scope, theme] of [
  ["foundation", "light"],
  ["foundation", "dark"],
  ["school", "light"],
  ["school", "dark"],
] as const) {
  test(`Beranda custom dates and comparison fit enlarged text in ${scope}, ${theme}`, async ({
    page,
  }, info) => {
    const width = info.project.name === "mobile" ? 390 : 320;
    await page.setViewportSize({ width, height: 850 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.clock.setFixedTime(new Date("2026-12-14T12:00:00+07:00"));
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.goto("/");
    if (scope === "school") {
      await page
        .getByRole("button", { name: /Semua lembaga/ })
        .filter({ visible: true })
        .click();
      await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
      await expect(page).toHaveURL(/unit=/);
    }
    await page.locator("html").evaluate((root) => {
      root.style.fontSize = "200%";
    });
    const url = page.url();
    const picker = page.getByRole("button", { name: /^Periode:/ });
    await picker.focus();
    await page.keyboard.press("Enter");
    const custom = page.getByRole("button", { name: "Rentang khusus" });
    await custom.click();
    const month = page.getByRole("group", { name: "Desember 2026" });
    await expect(month).toBeVisible();

    await page.evaluate(() => document.fonts.ready);
    await expect
      .poll(() =>
        month.evaluate((grid) => {
          const popover = grid.closest<HTMLElement>("[data-slot=popover-content]")!;
          const rect = popover.getBoundingClientRect();
          const gridBounds = grid.getBoundingClientRect();
          const fits = (inner: DOMRect, outer: DOMRect = gridBounds) =>
            inner.left >= outer.left - 1 && inner.right <= outer.right + 1;
          const days = [...grid.querySelectorAll("button")];
          const weekdays = [...grid.querySelectorAll(":scope > [aria-hidden]")];
          const compare = popover.querySelector("[role=switch]")!.parentElement!;
          const row = compare.getBoundingClientRect();
          const compareLabel = compare.querySelector("span")!.getBoundingClientRect();
          return {
            comparisonFits: compareLabel.top >= row.top && compareLabel.bottom <= row.bottom,
            panelFits: rect.left >= 0 && rect.right <= document.documentElement.clientWidth + 1,
            noHorizontalScroll: popover.scrollWidth <= popover.clientWidth + 1,
            daysFit:
              days.length >= 28 &&
              days.every((day) => {
                const bounds = day.getBoundingClientRect();
                const text = document.createRange();
                text.selectNodeContents(day);
                return fits(bounds) && fits(text.getBoundingClientRect(), bounds);
              }),
            weekdaysFit:
              weekdays.length === 7 &&
              weekdays.every((label) => {
                const text = document.createRange();
                text.selectNodeContents(label);
                return fits(text.getBoundingClientRect(), label.getBoundingClientRect());
              }),
          };
        }),
      )
      .toEqual({
        comparisonFits: true,
        panelFits: true,
        noHorizontalScroll: true,
        daysFit: true,
        weekdaysFit: true,
      });

    const compare = page.getByRole("switch", { name: "Bandingkan dengan periode lalu" });
    await compare.focus();
    await page.keyboard.press("Space");
    await expect(compare).toHaveAttribute("aria-checked", "false");
    await page.keyboard.press("Escape");
    await expect(month).toBeHidden();
    await expect(picker).toBeFocused();
    await page.keyboard.press("Enter");
    if ((await custom.getAttribute("aria-pressed")) === "false") await custom.click();

    const today = month.getByRole("button", { name: "14 Desember 2026" });
    await today.focus();
    await page.keyboard.press("ArrowLeft");
    await expect(month.getByRole("button", { name: "13 Desember 2026" })).toBeFocused();
    await page.keyboard.press("Enter");
    await page.keyboard.press("ArrowRight");
    await expect(today).toBeFocused();
    await page.keyboard.press("Enter");
    const apply = page.getByRole("button", { name: "Terapkan" });
    await expect(apply).toBeEnabled();
    await apply.focus();
    await page.keyboard.press("Enter");
    await expect(picker).toHaveAccessibleName("Periode: 13 Des – 14 Des 2026");
    await expect(month).toBeHidden();
    await expect(picker).toBeFocused();
    await expect(page).toHaveURL(url);
  });
}
