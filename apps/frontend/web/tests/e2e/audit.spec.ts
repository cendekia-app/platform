import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("the principal reads and narrows the activity log at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/access/audit?unit=" + unit);
    const row = (name: RegExp) => page.getByRole("listitem").filter({ hasText: name });
    await expect(
      page.getByText(/^Catatan audit utuh\. Terakhir diperiksa .* WIB\.$/),
    ).toBeVisible();
    await expect(row(/Menghitung serah terima kas/).first()).toContainText(
      "Status: Terbuka menjadi Dihitung",
    );
    // A policy reads as it does in the settings, never as its key.
    await expect(row(/Mengusulkan kebijakan/).first()).toContainText(
      /Rp\s200\.000 menjadi Rp\s300\.000/,
    );
    await expect(page.getByRole("main")).not.toContainText("finance.");
    await shoot(page, "perubahan-" + width);

    // One entry in full, then everything that happened to the same record.
    await row(/Mengubah murid/)
      .first()
      .getByRole("button")
      .click();
    const sheet = page.getByRole("dialog");
    await expect(sheet.getByText("Nilai disembunyikan")).toBeVisible();
    await shoot(page, "rincian-" + width);
    await sheet.getByRole("button", { name: "Lihat kegiatan lain pada data ini" }).click();
    await expect(sheet).toHaveCount(0);
    await expect(page.getByText("Satu data saja")).toBeVisible();
    await expect(page.getByRole("button", { name: "Berikutnya" })).toHaveCount(0);
    await page.getByRole("button", { name: /^Hapus filter/ }).click();

    // Pages go forward and back without repeating a row.
    const first = await page.getByRole("main").getByRole("listitem").first().innerText();
    await page.getByRole("button", { name: "Berikutnya" }).click();
    await expect(page.getByRole("button", { name: "Sebelumnya" })).toBeEnabled();
    await expect(page.getByRole("main").getByRole("listitem").first()).not.toHaveText(first);
    await page.getByRole("button", { name: "Sebelumnya" }).click();

    await page.getByRole("button", { name: "Kegiatan", exact: true }).click();
    await page.getByRole("option", { name: "Mengunci tutup kas" }).click();
    await expect(row(/Mengunci tutup kas/).first()).toBeVisible();
    await expect(row(/Membuat setoran/)).toHaveCount(0);

    await page.getByRole("tab", { name: "Akses data" }).click();
    await expect(row(/Data murid/).first()).toContainText("Dilihat");
    await expect(row(/Laporan tabungan/).first()).toContainText("Diunduh · 214 data");
    await shoot(page, "akses-" + width);

    await page.getByRole("button", { name: "Unduh log" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: "Siapkan berkas" }).click();
    await expect(dialog.getByText("Berkas siap. Tautannya berlaku 15 menit.")).toBeVisible();
    await expect(dialog.getByRole("link", { name: "Unduh CSV" })).toHaveAttribute("href", /csv/);
    await shoot(page, "unduh-" + width);
    await page.keyboard.press("Escape");
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
  });
}

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(400); // the sheet has settled
  await page.screenshot({
    path: `${dir}/${name}.png`,
    style: ".tsqd-parent-container,.TanStackRouterDevtools{visibility:hidden !important}",
  });
}
