import { expect, test } from "@playwright/test";

const sizes = [
  { width: 320, text: 200 },
  { width: 390, text: 200 },
  { width: 1440, text: 100 },
] as const;

for (const theme of ["light", "dark"] as const) {
  for (const { width, text } of sizes) {
    test(`Notifications stays usable at ${width}px, ${text}% text, ${theme}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 820 });
      await page.emulateMedia({ reducedMotion: "reduce" });
      await page.addInitScript(
        (selected) => localStorage.setItem("cendekia-theme", selected),
        theme,
      );
      await page.goto("/");
      const header = page.getByRole("banner");
      const workspace = header.getByRole("button", { name: /Semua lembaga/ });
      await workspace.click();
      await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
      await expect(page).toHaveURL(/unit=/);
      const currentPage = page.url();

      const bell = header.getByRole("button", { name: "Notifikasi, 3 belum dibaca", exact: true });
      await expect(bell).toBeVisible();
      await expect(page.locator("html")).toHaveClass(
        theme === "dark" ? /\bdark\b/ : /^(?!.*\bdark\b)/,
      );
      await page.evaluate(async (size) => {
        document.documentElement.style.fontSize = `${size}%`;
        await document.fonts.ready;
        await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
      }, text);
      await expect(page.locator("html")).toHaveCSS("font-size", `${(text / 100) * 16}px`);

      await bell.focus();
      await page.keyboard.press("Enter");
      await expect(bell).toHaveAttribute("aria-expanded", "true");
      const panel = page.getByRole("dialog");
      const title = panel.getByRole("heading", { name: "Notifikasi", exact: true });
      const action = panel.getByRole("button", { name: "Tandai dibaca", exact: true });
      await expect(panel.getByRole("listitem")).toHaveCount(4);
      await panel.evaluate((node) =>
        Promise.all(node.getAnimations().map((animation) => animation.finished.catch(() => {}))),
      );
      // Measure before bringing a clipped control into view.
      const size = await panel.evaluate((node) => ({
        left: node.getBoundingClientRect().left,
        right: node.getBoundingClientRect().right,
        visible: node.clientWidth,
        content: node.scrollWidth,
      }));
      expect.soft(size.content).toBeLessThanOrEqual(size.visible);
      expect.soft(size.left).toBeGreaterThanOrEqual(0);
      expect.soft(size.right).toBeLessThanOrEqual(width);
      await expect.soft(title).toBeInViewport({ ratio: 1 });
      await expect.soft(action).toBeInViewport({ ratio: 1 });
      if (text === 100) {
        const [titleBox, actionBox] = await Promise.all([
          title.boundingBox(),
          action.boundingBox(),
        ]);
        expect(titleBox).not.toBeNull();
        expect(actionBox).not.toBeNull();
        expect(actionBox!.y).toBeLessThan(titleBox!.y + titleBox!.height);
        expect(actionBox!.y + actionBox!.height).toBeGreaterThan(titleBox!.y);
      }

      await expect(action).toBeFocused();
      // Do not mark notices read: this exercises the current dismiss and return-focus path only.
      await page.keyboard.press("Escape");
      await expect(bell).toHaveAttribute("aria-expanded", "false");
      await expect(panel).toHaveCount(0);
      await expect(bell).toBeFocused();
      await expect(page).toHaveURL(currentPage);
    });
  }
}
