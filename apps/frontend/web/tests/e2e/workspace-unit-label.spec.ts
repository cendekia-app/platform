import { expect, test } from "@playwright/test";

for (const width of [320, 360]) {
  test(`the school name fits its header control and is readable in full at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto("/");
    const header = page.getByRole("banner");
    await header.getByRole("button", { name: /Semua lembaga/ }).click();
    const name = "SMA Bina Bangsa";
    const choice = page.getByRole("menuitemradio", { name, exact: true });
    await choice.click();
    const current = header.getByRole("button", { name: `Pilih lembaga, sekarang ${name}` });
    await expect(current).toBeVisible();
    await page.evaluate(() => {
      document.documentElement.style.fontSize = "125%";
      return document.fonts.ready;
    });
    const geometry = await current.getByText(name, { exact: true }).evaluate((label) => {
      const button = label.closest("button");
      if (!button) throw new Error("The school label is not inside a button");
      const headerElement = button.closest("header");
      if (!headerElement) throw new Error("The school button is not inside the header");
      const box = button.getBoundingClientRect();
      const text = label.getBoundingClientRect();
      const peers = headerElement.querySelectorAll("button");
      return {
        multiline: text.height > Number.parseFloat(getComputedStyle(label).lineHeight),
        contained:
          text.top >= box.top &&
          text.bottom <= box.bottom &&
          text.left >= box.left &&
          text.right <= box.right,
        overlap: [...peers].some((peer) => {
          if (peer === button || !peer.offsetWidth) return false;
          const r = peer.getBoundingClientRect();
          return (
            r.left < box.right && r.right > box.left && r.top < box.bottom && r.bottom > box.top
          );
        }),
      };
    });
    expect(geometry).toEqual({ multiline: true, contained: true, overlap: false });
    await current.press("Enter");
    await expect(choice).toHaveAttribute("aria-checked", "true");
    const full = choice.getByText(name, { exact: true });
    await expect(full).toBeVisible();
    expect(
      await full.evaluate(
        (e) => e.scrollWidth <= e.clientWidth && e.scrollHeight <= e.clientHeight,
      ),
    ).toBe(true);
    await page.keyboard.press("Escape");
    await expect(current).toBeFocused();
  });
}

test("the current unit stays named when switching by keyboard at 360px", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 900 });
  await page.goto("/");
  const menuButton = (unit: string) =>
    page.getByRole("button", { name: new RegExp(unit), exact: false });
  const overview = menuButton("Semua lembaga").filter({ visible: true }).first();
  await overview.focus();
  await page.keyboard.press("Enter");
  const sd = page.getByRole("menuitemradio", { name: "SD Bina Bangsa", exact: true });
  await sd.focus();
  await page.keyboard.press("Enter");

  const current = menuButton("SD Bina Bangsa");
  await expect(current).toHaveAccessibleName(/SD Bina Bangsa/);
  await expect(current).toBeInViewport({ ratio: 1 });
  const label = current.getByText("SD Bina Bangsa", { exact: true });
  await expect(label).toBeVisible();
  expect(
    await label.evaluate((node) => {
      const box = node.getBoundingClientRect();
      const range = document.createRange();
      range.selectNodeContents(node);
      return Array.from(range.getClientRects()).every(
        (rect) => rect.left >= box.left - 1 && rect.right <= box.right + 1,
      );
    }),
  ).toBe(true);
  const sdUrl = page.url();
  await current.focus();
  await page.keyboard.press("Enter");
  await expect(sd).toHaveAttribute("aria-checked", "true");
  const smp = page.getByRole("menuitemradio", { name: "SMP Bina Bangsa", exact: true });
  await smp.focus();
  await page.keyboard.press("Enter");
  await expect(menuButton("SMP Bina Bangsa")).toHaveAccessibleName(/SMP Bina Bangsa/);
  await expect.poll(() => page.url()).not.toBe(sdUrl);
  await expect(page).toHaveURL(/unit=/);
});
