import { expect, test } from "@playwright/test";

import { asRole, school } from "./stack";

for (const width of [360, 1280]) {
  test(`the search box finds a person and opens them at ${width} px`, async ({ browser }) => {
    const unit = school().units[0];
    const { name, guardian } = school().students["4A"]![0]!;
    const shot = async (label: string) => {
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      await page.screenshot({ path: `${dir}/${width}-cari-${label}.png`, animations: "disabled" });
    };
    const page = await asRole(browser, "operator", { width });
    const box = page.getByRole("dialog");
    const find = async (term: string) => {
      await page.getByRole("button", { name: "Cari", exact: true }).click();
      await box.getByRole("combobox").fill(term);
    };
    await page.goto(`/?unit=${unit}`);
    await find(name);
    await expect(box.getByRole("option", { name })).toBeVisible();
    await shot("1-murid");
    await page.keyboard.press("Enter");
    await expect(page.getByRole("heading", { name })).toBeVisible();
    await shot("2-data-murid");
    // From one record straight to another, on another page.
    await find(guardian);
    await box.getByRole("option", { name: guardian }).click();
    await expect(page.getByRole("heading", { name: guardian })).toBeVisible();
    await find("Tono Teller");
    await box.getByRole("option", { name: "Tono Teller" }).click();
    await expect(page.getByRole("dialog", { name: "Tono Teller" })).toBeVisible();
    await shot("3-pegawai");
    expect(page.url()).not.toMatch(/Tono|open=/);
    await page.keyboard.press("Escape");
    await find("zzqx");
    await expect(box.getByText("Tidak ada yang cocok.").first()).toBeVisible();
    await shot("4-kosong");
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);

    // A homeroom teacher finds only what their role may read; a pupil of another class stays out.
    const teacher = await asRole(browser, "homeroom_teacher", { width });
    await teacher.goto(`/?unit=${unit}`);
    await teacher.getByRole("button", { name: "Cari", exact: true }).click();
    const other = school().students["4B"]![0]!.name;
    await teacher.getByRole("dialog").getByRole("combobox").fill(other);
    await expect(
      teacher.getByRole("dialog").getByText("Tidak ada yang cocok.").first(),
    ).toBeVisible();
    await expect(teacher.getByRole("dialog").getByRole("option", { name: other })).toHaveCount(0);
    await page.context().close();
    await teacher.context().close();
  });
}
