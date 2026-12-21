import { test, expect } from "@playwright/test";

import { selectSchool } from "./workspace-helpers";

test("school checks quota, requests service credit and cancels the pending transfer", async ({
  page,
}) => {
  await page.goto("/");
  await selectSchool(page);
  await expect(page).toHaveURL(/unit=/);
  const url = new URL(page.url());
  url.pathname = "/configuration/subscription";
  await page.goto(url.href);
  await expect(page.getByRole("meter")).toHaveAttribute("value", "216");
  await expect(page.getByText("Sekolah Mandiri")).toBeVisible();
  url.pathname = "/configuration/credits";
  url.searchParams.set("lens", "kelola");
  await page.goto(url.href);
  await expect(page.getByText(/Saldo kredit hampir habis/)).toBeVisible();
  await page.getByLabel("Jumlah (Rp)").fill("200000");
  await page.getByRole("button", { name: "Ajukan isi ulang" }).click();
  await page.getByRole("button", { name: "Konfirmasi" }).click();
  await expect(page.getByText(/KRD-.*Tim Cendekia/)).toBeVisible();
  await page.getByRole("button", { name: "Batalkan", exact: true }).click();
  await page.getByRole("button", { name: "Konfirmasi" }).click();
  await expect(page.getByText(/KRD-.*Tim Cendekia/)).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Batalkan", exact: true })).toHaveCount(0);
});
