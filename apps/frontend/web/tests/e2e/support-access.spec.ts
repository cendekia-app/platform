import { expect, test } from "@playwright/test";

test("a principal grants Cendekia support access, then revokes it after a confirm", async ({
  page,
}) => {
  await page.goto("/access/support?persona=principal&lens=kelola");
  await expect(
    page.getByRole("heading", { name: "Akses dukungan Cendekia", level: 1 }),
  ).toBeVisible();

  await page.getByLabel("Alasan").fill("Memeriksa laporan setoran");
  await page.getByRole("button", { name: "Beri akses" }).click();
  await expect(page.getByText(/^Sisa /)).toBeVisible();
  await expect(page.getByText("Memeriksa laporan setoran")).toBeVisible();

  await page.getByRole("button", { name: "Cabut", exact: true }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Cabut", exact: true }).click();
  await expect(page.getByText(/tidak punya akses/)).toBeVisible();
});
