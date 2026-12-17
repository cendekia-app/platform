import { expect, test, type Locator } from "@playwright/test";

/** Sample the solid chip surface and composite its rendered text color into sRGB, before antialiasing. */
function textContrast(text: Locator) {
  return text.evaluate((element) => {
    const style = getComputedStyle(element);
    const surface = getComputedStyle(element.parentElement!);
    if (surface.backgroundImage !== "none") throw new Error("Expected a solid filter-chip surface");

    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = 1;
    const paint = canvas.getContext("2d");
    if (!paint) throw new Error("A 2D canvas is needed to resolve the computed colors");
    const luminance = () => {
      const [r = 0, g = 0, b = 0, alpha] = paint.getImageData(0, 0, 1, 1).data;
      if (alpha !== 255) throw new Error("Expected an opaque filter-chip surface");
      const [red = 0, green = 0, blue = 0] = [r, g, b].map((channel) => {
        const srgb = channel / 255;
        return srgb <= 0.04045 ? srgb / 12.92 : ((srgb + 0.055) / 1.055) ** 2.4;
      });
      return 0.2126 * red + 0.7152 * green + 0.0722 * blue;
    };

    paint.fillStyle = surface.backgroundColor;
    paint.fillRect(0, 0, 1, 1);
    const background = luminance();
    paint.fillStyle = style.color;
    paint.fillRect(0, 0, 1, 1);
    const foreground = luminance();

    return {
      ratio: (Math.max(foreground, background) + 0.05) / (Math.min(foreground, background) + 0.05),
      color: style.color,
      background: surface.backgroundColor,
    };
  });
}

type Contrast = Awaited<ReturnType<typeof textContrast>>;

for (const theme of ["light", "dark"]) {
  test(`AC-003: active filter text meets AA in ${theme}`, async ({ page, isMobile }) => {
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    if (isMobile) await page.setViewportSize({ width: 390, height: 844 });
    await page.goto("/");
    await page
      .getByRole("button", { name: /Semua lembaga/ })
      .filter({ visible: true })
      .first()
      .click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
    await page.getByRole("button", { name: "Tabungan" }).filter({ visible: true }).first().click();
    await expect(page).toHaveURL(/\/finance\/savings/);
    const filter = page.getByRole("button", { name: "Filter", exact: true });
    await filter.click();
    await page.getByRole("combobox", { name: "Rombel" }).click();
    const option = page.getByRole("option").nth(1); // First real synthetic class after "Semua".
    await expect(option).toBeVisible();
    const value = (await option.innerText()).trim();
    await option.click();
    await page.getByRole("button", { name: "Terapkan", exact: true }).click();
    const clear = page.getByRole("button", { name: "Hapus filter Rombel" });
    const chip = clear.locator("..");
    const label = chip.getByText("Rombel", { exact: true });
    const selected = chip.getByText(value, { exact: true });
    await expect(label).toBeVisible();
    await expect(selected).toBeVisible();

    const samples: { state: string; label: Contrast; value: Contrast }[] = [];
    const measure = async (state: string) => {
      samples.push({
        state,
        label: await textContrast(label),
        value: await textContrast(selected),
      });
    };
    await measure("selected");
    if (!isMobile) {
      await clear.hover();
      await measure("clear-hover");
      await page.mouse.down();
      try {
        await measure("clear-pressed");
      } finally {
        await page.mouse.move(0, 0);
        await page.mouse.up();
      }
    }
    await page.getByRole("button", { name: /^Filter/ }).focus();
    await page.keyboard.press("Tab");
    await expect(clear).toBeFocused();
    await expect
      .poll(() => clear.evaluate((button) => button.matches(":focus-visible")))
      .toBe(true);
    await measure("clear-keyboard-focus");
    await page.keyboard.press("Enter");
    await expect(clear).toHaveCount(0);

    await test.info().attach("contrast", {
      contentType: "application/json",
      body: JSON.stringify(samples, null, 2),
    });
    for (const sample of samples) {
      expect
        .soft(sample.label.ratio, `${theme} ${sample.state}: label`)
        .toBeGreaterThanOrEqual(4.5);
      expect
        .soft(sample.value.ratio, `${theme} ${sample.state}: value`)
        .toBeGreaterThanOrEqual(4.5);
    }
  });
}
