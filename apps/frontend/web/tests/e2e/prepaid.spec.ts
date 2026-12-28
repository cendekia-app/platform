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
  await expect(page.getByRole("progressbar", { name: "Kuota murid" })).toBeVisible();
  await expect(page.getByText("216", { exact: true })).toBeVisible();
  await expect(page.getByText("Sekolah Mandiri")).toBeVisible();
  url.pathname = "/configuration/credits";
  url.searchParams.set("lens", "kelola");
  await page.goto(url.href);
  await expect(page.getByText(/Saldo kredit hampir habis/)).toBeVisible();
  await page.getByRole("button", { name: "Ajukan isi ulang" }).click();
  const request = page.getByRole("dialog", { name: "Ajukan isi ulang" });
  await request.getByLabel("Jumlah isi ulang").fill("200000");
  await request.getByRole("button", { name: "Kirim pengajuan" }).click();
  await expect(request.getByText(/Pengajuan KRD-.* terkirim/)).toBeVisible();
  await request.getByRole("button", { name: "Selesai" }).click();
  await page.getByRole("button", { name: /KRD-/ }).click();
  await page.getByRole("button", { name: "Batalkan pengajuan" }).click();
  await page.getByRole("button", { name: "Ya, batalkan pengajuan" }).click();
  await expect(page.getByText("Tidak ada pengajuan yang menunggu")).toBeVisible();
  await expect(page.getByRole("button", { name: /KRD-/ })).toHaveCount(0);
});
