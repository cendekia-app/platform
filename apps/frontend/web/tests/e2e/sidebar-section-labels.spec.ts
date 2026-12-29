import { expect, test } from "@playwright/test";

for (const scope of ["foundation", "school"] as const) {
  test(`the mobile drawer labels its own navigation sections in ${scope}`, async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 850 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("/");
    if (scope === "school") {
      await page
        .getByRole("button", { name: /Semua lembaga/ })
        .filter({ visible: true })
        .click();
      await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
      await expect(page).toHaveURL(/unit=/);
    }

    const open = page.getByRole("button", { name: "Buka menu" });
    const menu = page.getByRole("dialog", { name: "Menu" });
    await open.press("Enter");
    await menu.getByRole("button", { name: "Data Induk", exact: true }).click();
    await expect(page).not.toHaveURL(/\/(?:\?|$)/);
    await expect(menu).toBeHidden();
    await open.press("Enter");
    const nav = menu.getByRole("navigation", { name: "Data Induk" });
    await expect(nav.getByRole("heading", { name: "Lembaga", exact: true })).toBeVisible();

    const sections = nav.locator("section[aria-labelledby]");
    const labels = await sections.evaluateAll((elements) =>
      elements.map((section) => {
        const document = section.ownerDocument;
        const id = section.getAttribute("aria-labelledby");
        const matches = [...document.querySelectorAll("[id]")].filter(
          (candidate) => candidate.id === id,
        );
        return {
          headingCount: matches.length,
          localHeading: matches[0]?.matches("h3") && matches[0].parentElement === section,
        };
      }),
    );
    expect(labels).toHaveLength(await nav.getByRole("heading", { level: 3 }).count());
    for (const label of labels) expect(label).toEqual({ headingCount: 1, localHeading: true });
    await expect(nav.getByRole("region", { name: "Lembaga", exact: true })).toBeVisible();
  });
}
