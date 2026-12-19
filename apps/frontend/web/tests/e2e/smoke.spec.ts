import { expect, test } from "@playwright/test";

import { openSavings } from "./workspace-helpers";

test("home page loads and, inside a unit, the Tabungan system opens on its class deposits page", async ({
  page,
  isMobile,
}) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  // The demo superadmin opens Tabungan inside a unit, not in the yayasan view, as in the prototype.
  await openSavings(page, isMobile);
  if (!isMobile)
    await expect(page.getByRole("link", { name: "Setoran Kelas" })).toHaveAttribute(
      "aria-current",
      "page",
    );
});
