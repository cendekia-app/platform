import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

test("board sees both school reports and the combined percentage", async ({ browser }) => {
  const page = await asRole(browser, "foundation_board", { width: 360 });
  try {
    await page.goto("/data-quality/readiness?unit=" + school().units[0]);
    await page.getByRole("button", { name: "Semua lembaga", exact: true }).last().click();
    await expect(page.getByText("Data yang sudah terisi")).toHaveCount(2);
    await expect(
      page.getByRole("status").filter({ hasText: "Target murid dan rombel" }),
    ).toBeVisible();
  } finally {
    await page.context().close();
  }
});
