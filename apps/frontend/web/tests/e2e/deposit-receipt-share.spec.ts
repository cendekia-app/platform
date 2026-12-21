import { expect, test, type Page } from "@playwright/test";

import { selectSchool } from "./workspace-helpers";

/** Records one deposit in the demo school and returns with its receipt on screen. */
async function recordDeposit(page: Page) {
  await page.goto("/");
  await selectSchool(page);
  await page.goto(page.url().replace(/\/[^/?]*\?/, "/finance/savings?"));
  const account = page.getByLabel("Nama murid", { exact: true });
  await expect(account).toHaveAttribute("list", /.+/);
  const list = await account.getAttribute("list");
  const first = page.locator(`[id="${list}"] option`).first();
  const name = ((await first.getAttribute("value")) ?? "").split(" · ")[0]!;
  await account.fill((await first.getAttribute("value")) ?? "");
  await page.getByLabel("Nominal", { exact: true }).fill("10000");
  await page.getByRole("button", { name: "Catat setoran" }).click();
  const receipt = page.getByRole("region", { name: "Struk setoran terakhir" });
  await expect(receipt).toBeVisible();
  await expect(receipt.getByRole("link", { name: "Mutasi Kelas" })).toHaveAttribute(
    "href",
    /class-savings\/history/,
  );
  return { receipt, name };
}

test.describe("receipt after a collective deposit", () => {
  test("desktop: shows who and what was recorded, and opens the receipts PDF", async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 900 });
    await page.addInitScript(() => {
      Object.defineProperty(navigator, "canShare", { value: undefined, configurable: true });
    });
    const { receipt, name } = await recordDeposit(page);
    await expect(receipt.getByText("Kelas", { exact: true })).toBeVisible();
    await expect(receipt.getByText("Tanggal setoran")).toBeVisible();
    await expect(receipt.getByText("Kode setoran")).toBeVisible();
    await expect(receipt.getByText(name, { exact: false }).first()).toBeVisible();
    const asked = page.waitForRequest(/\/savings\/deposits\/[^/]+\/receipts/);
    const popup = page.waitForEvent("popup");
    await receipt.getByRole("button", { name: "Cetak atau bagikan struk" }).click();
    await asked;
    await popup;
  });

  for (const width of [360, 390])
    test(`mobile ${width}px: hands the PDF to the share sheet and keeps the page inside the screen`, async ({
      page,
    }) => {
      await page.setViewportSize({ width, height: 844 });
      await page.addInitScript(() => {
        const shared: { title?: string; name?: string }[] = [];
        Object.assign(window, { sharedFiles: shared });
        Object.defineProperty(navigator, "canShare", { value: () => true, configurable: true });
        Object.defineProperty(navigator, "share", {
          value: (data: { title?: string; files?: File[] }) => {
            shared.push({ title: data.title, name: data.files?.[0]?.name });
            return Promise.resolve();
          },
          configurable: true,
        });
      });
      const { receipt } = await recordDeposit(page);
      await receipt.getByRole("button", { name: "Cetak atau bagikan struk" }).click();
      await expect
        .poll(() =>
          page.evaluate(() => (window as unknown as { sharedFiles: unknown[] }).sharedFiles.length),
        )
        .toBe(1);
      const shared = await page.evaluate(
        () =>
          (window as unknown as { sharedFiles: { title: string; name: string }[] }).sharedFiles[0],
      );
      expect(shared?.name).toMatch(/^struk-[0-9A-F]{8}\.pdf$/);
      expect(
        await page.evaluate(
          () => document.documentElement.scrollWidth === document.documentElement.clientWidth,
        ),
      ).toBe(true);
    });
});
