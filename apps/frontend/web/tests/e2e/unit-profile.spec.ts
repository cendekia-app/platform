import { expect, test } from "@playwright/test";

import { pickDate } from "../pick-date";
import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("unit profile, signed logo upload and appointments at " + width, async ({ page }) => {
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto("/institution/profile?lens=kelola&unit=" + unit);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const save = async () => {
      await dialog.getByRole("button", { name: "Simpan" }).click();
    };
    await expect(
      page.getByRole("listitem").getByText("Rina", { exact: true }).last(),
    ).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
      width,
    );
    await button("Ubah profil").press("Enter");
    await dialog.getByLabel("Jalan").fill("Jalan Melati");
    await dialog.getByLabel("Telepon").fill("0231 123456");
    await dialog.getByLabel("Keterangan di bawah nama sekolah").fill("Mawar");
    await save();
    await expect(page.getByText("+62231123456")).toBeVisible();
    await expect(page.getByText(/Jalan Melati/)).toBeVisible();
    await expect(page.getByText("Mawar", { exact: true })).toBeVisible();
    const file = page.locator('input[type="file"]');
    const invalid = async (mimeType: string, buffer: Buffer) =>
      file.setInputFiles({ name: "logo.png", mimeType, buffer });
    await invalid("image/gif", Buffer.from("GIF"));
    await expect(page.getByText("Logo harus berupa PNG atau JPEG")).toBeVisible();
    await invalid("image/jpeg", Buffer.alloc(1048577));
    await expect(page.getByText("Ukuran logo paling besar 1 MB")).toBeVisible();
    const logo = page.getByRole("img", { name: "Logo", exact: true });
    await invalid(
      "image/png",
      Buffer.from(
        "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=",
        "base64",
      ),
    );
    await expect(logo).toBeVisible();
    // The chosen file shows while it is sent; the saved address replaces it.
    await expect(button("Ganti logo")).not.toHaveAttribute("aria-busy", "true");
    const previous = await logo.getAttribute("src");
    await invalid("image/png", Buffer.from("%PDF-123"));
    await expect(page.getByText("Logo harus berupa PNG atau JPEG")).toBeVisible();
    await expect(logo).toHaveAttribute("src", previous ?? "");
    await button("Tetapkan Kepala sekolah").click();
    await dialog.getByLabel("Nama lengkap").fill("Dedi");
    await pickDate(dialog, "Berlaku mulai", "2026-07-01");
    await save();
    await expect(dialog.getByRole("alert")).toContainText("setelah penetapan terakhir");
    await pickDate(dialog, "Berlaku mulai", "2099-01-04");
    await save();
    await expect(page.getByText("Berlaku sejak 4 Januari 2099")).toBeVisible();
    await button("Koreksi Rina").click();
    await expect(dialog.getByLabel("Berlaku mulai")).toHaveCount(0);
    await dialog.getByLabel("Nama lengkap").fill("Ratna");
    await save();
    await expect(button("Koreksi Ratna")).toBeVisible();
    await button("Batalkan").click();
    await dialog.getByRole("button", { name: "Batalkan" }).click();
    await expect(button("Koreksi Dedi")).toHaveCount(0);
    await expect(button("Batalkan")).toHaveCount(0);
    const response = page.waitForResponse((r) => r.url().endsWith("/org/unit/letterhead"));
    await button("Lihat contoh kop surat").click();
    const pdf = await response;
    expect(pdf.request().headers()["x-unit-id"]).toBe(unit);
    expect(pdf.request().headers().accept).toBe("application/pdf");
    expect(pdf.headers()["content-type"]).toBe("application/pdf");
    await page.goto("/institution/profile?persona=homeroom_teacher&lens=pantau&unit=" + unit);
    await expect(button("Lihat contoh kop surat")).toBeVisible();
    await expect(
      page.getByRole("listitem").getByText("Rina", { exact: true }).last(),
    ).toBeVisible();
    await expect(button("Ubah profil")).toHaveCount(0);
    await expect(file).toHaveCount(0);
    await expect(page.getByRole("button", { name: /^(Koreksi|Tetapkan|Batalkan)/ })).toHaveCount(0);
  });
}
