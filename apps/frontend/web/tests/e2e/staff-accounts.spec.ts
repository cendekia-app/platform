import { expect, test } from "@playwright/test";

import { selectSchool } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(`a principal invites a staff member and withdraws the invitation at ${width}px`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height: 800 });
    await page.goto("/");
    await selectSchool(page);
    await expect(page).toHaveURL(/unit=/);
    const url = new URL(page.url());
    url.pathname = "/access/users";
    url.searchParams.set("persona", "principal");
    url.searchParams.set("lens", "kelola");
    await page.goto(url.href);
    const invite = page.getByRole("button", { name: "Undang pegawai" });
    await invite.scrollIntoViewIfNeeded();
    const shot = async (name: string) => {
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      await page.screenshot({ path: `${dir}/${width}-akun-${name}.png` });
    };
    await shot("1-daftar");
    await invite.click();
    const dialog = page.getByRole("dialog", { name: "Undang pegawai" });
    await dialog.getByRole("combobox", { name: "Pegawai" }).click();
    await page.getByRole("option", { name: "Maya Anjani" }).click();
    await dialog.getByLabel("Email pegawai").fill("maya@example.invalid");
    await dialog.getByRole("combobox", { name: "Peran" }).click();
    await page.getByRole("option", { name: "Bendahara" }).click();
    await shot("2-undang");
    await dialog.getByRole("button", { name: "Kirim undangan" }).click();
    await expect(dialog).toBeHidden();

    await page.getByRole("button", { name: "Kelola akun Maya Anjani" }).click();
    await shot("3-menu");
    await page.getByRole("menuitem", { name: "Batalkan undangan" }).click();
    const confirm = page.getByRole("alertdialog", { name: "Batalkan undangan Maya Anjani?" });
    await expect(confirm).toBeVisible();
    await shot("4-batalkan");
    await confirm.getByRole("button", { name: "Batalkan undangan" }).click();
    await expect(page.getByRole("button", { name: "Kelola akun Maya Anjani" })).toHaveCount(0);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);
  });
}
