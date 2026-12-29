import { expect, test } from "@playwright/test";

test("the users page lists roles highest first and refuses to revoke the last operator", async ({
  page,
}) => {
  await page.goto("/access/users?persona=principal&lens=kelola");
  await expect(page.getByRole("heading", { name: "Pengguna dan peran", level: 1 })).toBeVisible();
  await expect(page.getByText("Peran, dari yang tertinggi")).toBeVisible();

  const own = page
    .getByRole("list", { name: "Pengguna" })
    .getByRole("listitem")
    .filter({ hasText: "Hana Prameswari" });
  await expect(own.getByText("Anda")).toBeVisible();
  await expect(own.getByRole("button")).toHaveCount(0);

  await page.getByRole("button", { name: "Atur akses Dewi Lestari" }).click();
  await page.getByRole("menuitem", { name: "Cabut akses" }).click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Cabut akses", exact: true })
    .click();
  await expect(page.getByRole("alert")).toContainText(
    "Unit harus punya setidaknya satu operator aktif",
  );
});
