import { expect, test } from "@playwright/test";

const viewports = [
  { width: 320, text: 200 },
  { width: 390, text: 200 },
  { width: 768, text: 200 },
  { width: 1440, text: 100 },
] as const;

for (const theme of ["light", "dark"] as const) {
  for (const { width, text } of viewports) {
    test(`Rombel filter stays usable at ${width}px, ${text}% text, ${theme}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 820 });
      await page.emulateMedia({ colorScheme: theme, reducedMotion: "reduce" });
      await page.goto("/");
      await page
        .getByRole("button", { name: /Semua lembaga/ })
        .filter({ visible: true })
        .first()
        .click();
      await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
      const mobileMenu = page.getByRole("button", { name: "Buka menu" });
      if (await mobileMenu.isVisible()) await mobileMenu.click();
      await page
        .getByRole("button", { name: "Tabungan", exact: true })
        .filter({ visible: true })
        .first()
        .click();
      await expect(page.getByRole("table", { name: "Rekening" })).toBeVisible();
      await expect(page.locator("html")).toHaveClass(
        theme === "dark" ? /\bdark\b/ : /^(?!.*\bdark\b)/,
      );
      await page.evaluate((size) => {
        document.documentElement.style.fontSize = `${size}%`;
      }, text);

      const trigger = page.getByRole("button", { name: /^Filter/ });
      await trigger.scrollIntoViewIfNeeded();
      await trigger.focus();
      await expect(trigger).toBeInViewport({ ratio: 1 });
      await page.keyboard.press("Enter");
      const dialog = page.getByRole("dialog");
      const rombel = dialog.getByRole("combobox", { name: "Rombel" });
      const reset = dialog.getByRole("button", { name: "Atur ulang" });
      const apply = dialog.getByRole("button", { name: "Terapkan" });
      await expect(rombel).toBeFocused();

      // Check the intrinsic size before focusing an offscreen action scrolls it into view.
      const panel = await dialog.evaluate((n) => ({
        visible: n.clientWidth,
        content: n.scrollWidth,
      }));
      expect(panel.content).toBeLessThanOrEqual(panel.visible);
      await expect(reset).toBeInViewport({ ratio: 1 });
      await expect(apply).toBeInViewport({ ratio: 1 });
      if (text === 100) {
        const [resetBox, applyBox] = await Promise.all([reset.boundingBox(), apply.boundingBox()]);
        expect(applyBox?.y).toBe(resetBox?.y);
      }

      await page.keyboard.press("Space");
      await page.getByRole("option", { name: "6C", exact: true }).click();
      await expect(rombel).toBeFocused();
      await page.keyboard.press("Tab");
      await expect(reset).toBeFocused();
      await page.keyboard.press("Tab");
      await expect(apply).toBeFocused();
      await page.keyboard.press("Enter");
      await expect(dialog).toHaveCount(0);
      await expect(trigger).toBeFocused();
      await expect(trigger).toHaveAttribute("aria-pressed", "true");
      const cells = page.getByRole("table", { name: "Rekening" }).locator("tbody td:last-child");
      expect(await cells.count()).toBeGreaterThan(0);
      expect(new Set(await cells.allTextContents())).toEqual(new Set(["6C"]));
      const active = page.getByRole("button", { name: "Hapus filter Rombel", exact: true });

      await page.keyboard.press("Enter");
      await rombel.click();
      await page.getByRole("option", { name: "Semua", exact: true }).click();
      await expect(rombel).toHaveAttribute("aria-expanded", "false");
      await expect(rombel).toBeFocused();
      await page.keyboard.press("Escape");
      await expect(trigger).toHaveAttribute("aria-expanded", "false");
      await expect(dialog).toHaveCount(0);
      await expect(trigger).toBeFocused();
      await expect(active).toBeVisible();

      // Inspect the filter group before keyboard focus can pan a clipped chip into view.
      const group = await active.evaluate((button) => {
        const chip = button.parentElement!;
        const row = chip.parentElement!;
        return {
          visible: row.clientWidth,
          content: row.scrollWidth,
          height: chip.clientHeight,
          fullHeight: chip.scrollHeight,
        };
      });
      expect.soft(group.content).toBeLessThanOrEqual(group.visible);
      expect.soft(group.fullHeight).toBeLessThanOrEqual(group.height);
      if (text === 100) expect(group.height).toBe(36);

      await page.keyboard.press("Tab");
      await expect(active).toBeFocused();
      await page.keyboard.press("Enter");
      await expect(active).toHaveCount(0);
      await expect(trigger).not.toHaveAttribute("aria-pressed", "true");
      await expect(trigger).toBeFocused();
    });
  }
}
