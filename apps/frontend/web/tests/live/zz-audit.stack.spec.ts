import { expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

// Runs after the journeys that change data, so the log has something to say.
for (const width of [360, 1280]) {
  test(`the principal reads who did what and who opened data at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const page = await asRole(browser, "principal", { width });
    page.setDefaultTimeout(15_000);
    const main = page.getByRole("main");
    const rows = main.getByRole("listitem");
    const shot = async (name: string) => {
      const dir = process.env.CDK_LIVE_SHOTS;
      if (!dir) return;
      await page.waitForTimeout(350);
      await page.screenshot({
        path: `${dir}/${width}-log-${name}.png`,
        animations: "disabled",
      });
    };

    await page.goto(`/access/audit?unit=${unit}`);
    await expect(rows.first()).toBeVisible();
    // The nightly check has not run on a stack this young.
    await expect(page.getByText(/^Catatan audit belum pernah diperiksa/)).toBeVisible();
    // Everyone is named, and nothing shows a code.
    await expect(rows.filter({ hasNotText: /[A-Z][a-z]+ [A-Z][a-z]+/ })).toHaveCount(0);
    const shown = await rows.allInnerTexts();
    expect(shown.filter((text) => /tidak dikenal|[a-z]\.[a-z]|\b[a-z]+[A-Z]/.test(text))).toEqual(
      [],
    );
    await shot("1-perubahan");

    await rows.first().getByRole("button").click();
    await expect(page.getByRole("dialog").getByText("Nomor urut")).toBeVisible();
    await shot("2-rincian");
    await page.keyboard.press("Escape");

    // Counting a handover is the treasurer's work: the filter finds it with their name.
    await choose(page, "Kegiatan", "Menghitung serah terima kas");
    await expect(rows.first()).toContainText("Menghitung serah terima kas");
    await expect(rows.filter({ hasNotText: "Menghitung serah terima kas" })).toHaveCount(0);
    await shot("3-saring");

    // The office opens a pupil's record, and the principal sees that they did.
    const operator = await asRole(browser, "operator", { width });
    await operator.goto(`/people-data/students?unit=${unit}`);
    const { name } = school().students["4A"]![0]!;
    await operator.getByRole("main").getByRole("textbox").first().fill(name);
    await operator
      .getByRole("main")
      .getByRole("button", { name: new RegExp(name) })
      .click();
    await expect(operator.getByRole("heading", { name, level: 1 })).toBeVisible();
    await page.getByRole("tab", { name: "Akses data" }).click();
    await expect(rows.filter({ hasText: "Data murid" }).first()).toBeVisible();
    await shot("4-akses");
    await page.context().close();

    // The office does this work but may not read the log about it.
    await operator.goto(`/access/audit?unit=${unit}`);
    await expect(operator.getByRole("heading", { level: 1, name: "Log aktivitas" })).toHaveCount(0);
    await expect(operator.getByText("Nomor urut")).toHaveCount(0);
    const answer = await operator.request.get("/api/v1/audit/entries", {
      headers: { "X-Unit-ID": unit },
    });
    expect(answer.status()).toBe(403);
    await operator.context().close();
  });
}

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("button", { name: new RegExp(`^${label}: `) }).click();
  await page.getByRole("option", { name: option, exact: true }).click();
}
