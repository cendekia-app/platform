import { expect, test } from "@playwright/test";

const labels = { light: "Ganti ke mode terang", dark: "Ganti ke mode gelap" };

for (const width of [320, 390]) {
  for (const initial of ["light", "dark"] as const) {
    test(`AC-020: the header can change theme at ${width} px from ${initial}`, async ({
      page,
      isMobile,
    }) => {
      await page.setViewportSize({ width, height: 900 });
      await page.addInitScript((theme) => localStorage.setItem("cendekia-theme", theme), initial);
      await page.goto("/");

      const header = page.getByRole("banner");
      await header.getByRole("button", { name: /Semua lembaga/ }).click();
      await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
      await expect(page).toHaveURL(/unit=/);
      const currentPage = page.url();

      const next = initial === "light" ? "dark" : "light";
      const toggle = header.getByRole("button", { name: labels[next] });
      await expect(toggle).toBeVisible();
      if (isMobile) {
        const target = await toggle.evaluate((button) => {
          const {
            left,
            right,
            top,
            bottom,
            width: targetWidth,
            height,
          } = button.getBoundingClientRect();
          const corners = [
            { x: left + 1, y: top + 1 },
            { x: right - 1, y: top + 1 },
            { x: left + 1, y: bottom - 1 },
            { x: right - 1, y: bottom - 1 },
          ] as const;
          const sides = [
            { x: left + 0.5, y: top + height / 2 },
            { x: right - 0.5, y: top + height / 2 },
          ];
          return {
            width: targetWidth,
            height,
            corners,
            hits: [...corners, ...sides].map(({ x, y }) =>
              button.contains(document.elementFromPoint(x, y)),
            ),
          };
        });
        expect(target.width).toBeGreaterThanOrEqual(44);
        expect(target.height).toBeGreaterThanOrEqual(44);
        expect(target.hits).toEqual([true, true, true, true, true, true]);
        await page.touchscreen.tap(target.corners[0].x, target.corners[0].y);
        await expect(header.getByRole("button", { name: labels[initial] })).toBeVisible();
        await page.touchscreen.tap(target.corners[3].x, target.corners[3].y);
        await expect(toggle).toBeVisible();
      }
      await toggle.focus();
      await expect(toggle).toBeFocused();
      await page.keyboard.press("Space");

      const toggled = header.getByRole("button", { name: labels[initial] });
      await expect(toggled).toBeFocused();
      await expect
        .poll(() =>
          page.evaluate(() => ({
            dark: document.documentElement.classList.contains("dark"),
            saved: localStorage.getItem("cendekia-theme"),
          })),
        )
        .toEqual({ dark: next === "dark", saved: next });
      await expect(page).toHaveURL(currentPage);

      const [scrollWidth, clientWidth] = await header.evaluate((node) => [
        node.scrollWidth,
        node.clientWidth,
      ]);
      expect(scrollWidth).toBeLessThanOrEqual(clientWidth);
      await expect(header.getByRole("button", { name: /SD Bina Bangsa/ })).toBeInViewport();
    });
  }
}

test.describe("AC-020: enlarged touch targets", () => {
  test.use({ hasTouch: true });
  test("keeps the controls reachable and search separate from theme", async ({ page }) => {
    await page.goto("/");
    const header = page.getByRole("banner");
    const search = header.getByRole("button", { name: "Cari", exact: true });
    await expect(search).toBeVisible();
    for (const [width, size] of [
      [320, "17px"],
      [360, "125%"],
      [360, "200%"],
    ] as const) {
      await page.setViewportSize({ width, height: 800 });
      await page.locator("html").evaluate((root, z) => (root.style.fontSize = z), size);
      const safe = await header.getByRole("button").evaluateAll((buttons) =>
        buttons.every((button) => {
          const rect = button.getBoundingClientRect();
          return (
            rect.width >= 44 &&
            rect.height >= 44 &&
            rect.left >= 0 &&
            rect.right <= innerWidth &&
            [rect.left + 3, rect.right - 3].every(
              (x) =>
                document.elementFromPoint(x, rect.top + rect.height / 2)?.closest("button") ===
                button,
            )
          );
        }),
      );
      expect(safe, `${width} at ${size}`).toBe(true);
    }
  });
});

test("AC-020: larger text keeps every mobile header control inside the viewport", async ({
  page,
}) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await page.addInitScript(() => localStorage.setItem("cendekia-theme", "light"));
  await page.goto("/");

  const header = page.getByRole("banner");
  await expect(header.getByRole("button", { name: /Semua lembaga/ })).toBeVisible();
  await page.evaluate(() => {
    document.documentElement.style.fontSize = "200%";
    return document.fonts.ready;
  });

  const controls = ["Buka menu", /Semua lembaga/, "Cari", labels.dark, /Notifikasi/, "Asisten AI"];
  await Promise.all(
    controls.map((name) =>
      expect(header.getByRole("button", { name })).toBeInViewport({ ratio: 1 }),
    ),
  );
  const [scrollWidth, clientWidth] = await header.evaluate((node) => [
    node.scrollWidth,
    node.clientWidth,
  ]);
  expect(scrollWidth).toBeLessThanOrEqual(clientWidth);
});

test("AC-020: a phone header can wrap before its controls clip at 17px text", async ({ page }) => {
  await page.setViewportSize({ width: 320, height: 900 });
  await page.goto("/finance/savings");
  const header = page.getByRole("banner");
  const assistant = header.getByRole("button", { name: "Asisten AI" });

  await expect(assistant).toBeInViewport({ ratio: 1 });
  await expect(header).toHaveCSS("flex-wrap", "nowrap");

  await page.evaluate(() => {
    document.documentElement.style.fontSize = "17px";
    return document.fonts.ready;
  });
  // Keep the same space budget for pages that add a lens control to this header.
  await expect(header).toHaveCSS("flex-wrap", "wrap");
  await expect(assistant).toBeInViewport({ ratio: 1 });
});
