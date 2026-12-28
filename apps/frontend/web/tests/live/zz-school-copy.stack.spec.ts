import { execFileSync } from "node:child_process";

import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

for (const width of [360, 1280]) {
  test(`the principal takes the school's own data at ${width} px`, async ({ browser }) => {
    test.setTimeout(120_000);
    const principal = await open(browser, "principal", width);
    await expect(main(principal).getByRole("heading", { name: "Salinan data" })).toBeVisible();
    const copies = main(principal).locator(".divide-y > li");
    // The principal of the other width has made one already.
    if (width === 1280) await expect(copies).toHaveCount(1);
    else await expect(principal.getByText("Belum ada salinan")).toBeVisible();
    const before = await copies.count();
    await principal.getByRole("button", { name: "Buat salinan" }).filter({ visible: true }).click();
    await expect(principal.getByText("Salinan sedang dibuat")).toBeVisible();
    await expect(copies).toHaveCount(before + 1);
    const newest = copies.first();
    await expect(newest).toContainText("Siap diunduh", { timeout: 60_000 });
    await shot(principal, width);

    const [file] = await Promise.all([
      principal.waitForEvent("download"),
      newest.getByRole("button", { name: "Unduh" }).click(),
    ]);
    expect(file.suggestedFilename()).toMatch(/^salinan-data-sekolah-\d{4}-\d\d-\d\d\.zip$/);
    const path = await file.path();
    const read = (name: string) => execFileSync("unzip", ["-p", path, name]).toString();
    expect(read("BACA-DULU.txt")).toContain("SALINAN DATA SEKOLAH");
    const [ours] = Object.values(school().students).flat();
    expect(read("data/siswa.csv")).toContain(ours!.name);
    expect(read("data/wali.csv")).toMatch(/"08\d{8,11}"/);
    expect(read("data/profil-sekolah.csv")).toContain(school().units[0]);
    expect(read("data/profil-sekolah.csv")).not.toContain(school().units[1]);
    expect(read("data/baris-jurnal.csv").split("\r\n").length).toBeGreaterThan(2);

    const refused = await asRole(browser, "operator", { width });
    const answer = await refused.request.post("/api/v1/importer/exports", {
      headers: { "X-Unit-ID": school().units[0], "Idempotency-Key": crypto.randomUUID() },
      data: { source: "importer.school_copy", format: "zip" },
    });
    expect(answer.status()).toBe(403);
    await principal.context().close();
    await refused.context().close();
  });
}

const main = (page: Page) => page.getByRole("main");

async function open(browser: Browser, role: Role, width: number) {
  const page = await asRole(browser, role, { width });
  await page.goto(`/relationship/export?unit=${school().units[0]}`);
  return page;
}

async function shot(page: Page, width: number) {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-salinan-data.png`, animations: "disabled" });
}
