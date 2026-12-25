import { expect, test } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test(`a school reads a policy and answers a finding, and the board sees all at ${width}`, async ({
    page,
  }) => {
    test.setTimeout(120_000);
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    const shot = async (name: string) => {
      expect(
        await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth),
      ).toBeLessThanOrEqual(0);
      const dir = process.env["SHOTS"];
      if (dir)
        await page.screenshot({ path: `${dir}/kelola-${name}-${width}.png`, fullPage: true });
    };
    const title = (name: string) => main.getByRole("heading", { level: 1, name });
    const unit = await openSchoolHome(page);

    await page.goto(`/foundation-org/policies?unit=${unit}`);
    await expect(title("Kebijakan yayasan")).toBeVisible({ timeout: 20_000 });
    await shot("kebijakan");
    await main.getByRole("button", { name: "Baca", exact: true }).click();
    await expect(dialog).toContainText("Hitung uang sebelum pukul 15.00");
    await shot("kebijakan-baca");
    await dialog.getByRole("button", { name: "Saya sudah membaca" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(main.getByRole("button", { name: "Baca", exact: true })).toHaveCount(0);

    await page.goto(`/foundation-org/audit?unit=${unit}`);
    await expect(title("Audit internal")).toBeVisible({ timeout: 20_000 });
    await shot("audit");
    await main.getByRole("button", { name: "Buka audit" }).click();
    await expect(title("Kas dan tabungan murid")).toBeVisible();
    await shot("audit-rincian");
    await main.getByRole("button", { name: "Jawab temuan" }).click();
    await dialog.getByLabel("Apa yang sudah dilakukan").fill("Wakil kepala menggantikan.");
    await shot("audit-jawab");
    await dialog.getByRole("button", { name: "Jawab temuan" }).click();
    await expect(dialog).toHaveCount(0);
    await expect(main).toContainText("Wakil kepala menggantikan.");

    // The board reads the same pages for the whole foundation and changes nothing.
    for (const [path, name] of [
      ["profile", "Profil yayasan"],
      ["policies", "Kebijakan yayasan"],
      ["audit", "Audit internal"],
    ] as const) {
      await page.goto(`/foundation-org/${path}`);
      await expect(title(name)).toBeVisible({ timeout: 20_000 });
      await shot(`pengurus-${path}`);
    }
    await page.goto(`/foundation-org/profile?unit=${unit}`);
    await expect(title("Profil yayasan")).toHaveCount(0);
  });
}
