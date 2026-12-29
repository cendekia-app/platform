import { expect, test } from "@playwright/test";

for (const [scope, theme] of [
  ["foundation", "light"],
  ["foundation", "dark"],
  ["school", "light"],
  ["school", "dark"],
] as const) {
  test(`Beranda keeps its date clear of toolbar controls in ${scope}, ${theme}`, async ({
    page,
  }, info) => {
    const width = info.project.name === "mobile" ? 390 : 320;
    await page.setViewportSize({ width, height: 850 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.clock.setFixedTime(new Date("2026-12-16T12:00:00+07:00"));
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

    const header = page.getByRole("heading", { level: 1 }).locator("..");
    const action =
      scope === "school"
        ? header.getByRole("link", { name: "Persetujuan", exact: true })
        : page.getByRole("main").getByRole("button", { name: /^TK Bina Bangsa/ });
    await expect(action).toBeVisible();
    const date = header.getByText("Rabu, 16 Desember 2026", { exact: true });
    await expect(date).toBeVisible();
    await page.evaluate(() => document.fonts.ready);
    expect(await date.evaluate((node) => node.parentElement!.getBoundingClientRect().height)).toBe(
      24,
    );

    await page.locator("html").evaluate(async (root) => {
      root.style.fontSize = "200%";
      await document.fonts.ready;
    });
    await expect
      .poll(async () => {
        const actionBox = await action.boundingBox();
        if (!actionBox) return null;
        return date.evaluate((node, top) => {
          const chip = node.parentElement!.getBoundingClientRect();
          const range = document.createRange();
          range.selectNodeContents(node);
          const text = range.getBoundingClientRect();
          return {
            fitsChip:
              text.top >= chip.top &&
              text.bottom <= chip.bottom &&
              text.left >= chip.left &&
              text.right <= chip.right,
            clearsAction: text.bottom <= top,
          };
        }, actionBox.y);
      })
      .toEqual({ fitsChip: true, clearsAction: true });
  });
}
