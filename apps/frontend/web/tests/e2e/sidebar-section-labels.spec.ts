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

    await page.getByRole("button", { name: "Buka menu" }).press("Enter");
    const menu = page.getByRole("dialog", { name: "Menu" });
    const nav = menu.getByRole("navigation", { name: "Beranda" });
    await expect(nav.getByRole("heading", { name: "Dasbor", exact: true })).toBeVisible();
    await expect(nav.getByRole("heading", { name: "Kerja", exact: true })).toBeVisible();

    const sections = nav.locator("section[aria-labelledby]");
    await expect(sections).toHaveCount(2);
    expect(
      await sections.evaluateAll((elements) =>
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
      ),
    ).toEqual([
      { headingCount: 1, localHeading: true },
      { headingCount: 1, localHeading: true },
    ]);

    await expect(nav.getByRole("region", { name: "Dasbor", exact: true })).toBeVisible();
    await expect(nav.getByRole("region", { name: "Kerja", exact: true })).toBeVisible();
  });
}
