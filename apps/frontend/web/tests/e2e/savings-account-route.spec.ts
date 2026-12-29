import { expect, test } from "@playwright/test";

test("a direct savings account navigation renders the page after the demo worker starts", async ({
  page,
}) => {
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa", exact: true }).click();
  await expect(page).toHaveURL(/unit=/);
  const response = await page.goto(`/savings/accounts${new URL(page.url()).search}`);
  expect(response?.headers()["content-type"]).toContain("text/html");
  await expect(page.getByRole("heading", { name: "Rekening", level: 1 })).toBeVisible();
  await expect(page.getByRole("tab", { name: /Aktif/ })).toBeVisible();
  const search = page.getByRole("textbox", { name: "Cari nama atau kelas" });
  await search.fill("unknown-fixture");
  await expect(page.getByText("Tidak ada rekening", { exact: true })).toBeVisible();
  await search.clear();
  await expect(page.getByRole("button", { name: "Halaman 2", exact: true })).toBeVisible();
});
