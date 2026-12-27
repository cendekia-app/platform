import { expect, test } from "@playwright/test";
import decodeQR from "qr/decode.js";

import { asRole, school } from "./stack";

/** The code on a printed card, read from the QR the way a scanner does. */
const readCode = (size: number, path: string) => {
  const scale = 8;
  const edge = (size + 8) * scale;
  const data = new Uint8ClampedArray(edge * edge * 4).fill(255);
  for (const [, x, y] of path.matchAll(/M(\d+) (\d+)/g))
    for (let dy = 0; dy < scale; dy += 1) {
      const at = (((Number(y) + 4) * scale + dy) * edge + (Number(x) + 4) * scale) * 4;
      for (let dx = 0; dx < scale; dx += 1) data.fill(0, at + dx * 4, at + dx * 4 + 3);
    }
  return decodeQR({ width: edge, height: edge, data });
};

for (const { width, group } of [
  { width: 360, group: "4A" },
  { width: 1280, group: "4B" },
]) {
  test(`class ${group} gets its cards and the desk reads one at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const child = school().students[group]![1]!;
    const operator = await asRole(browser, "operator", { width });
    await operator.addInitScript(() => {
      window.print = () => undefined;
    });
    const main = operator.getByRole("main");
    const dialog = operator.getByRole("dialog");
    const paper = operator.locator(".doc-print .doc-card");
    const card = paper.filter({ hasText: child.name });
    const code = async () => {
      const svg = card.locator("svg");
      const size = Number((await svg.getAttribute("viewBox"))?.split(" ")[2]);
      return readCode(size, (await svg.locator("path").getAttribute("d")) ?? "");
    };
    const printed = () =>
      operator.evaluate(() => window.dispatchEvent(new Event("afterprint")) && undefined);

    await operator.goto(`/people-data/cards?unit=${unit}`);
    await operator.getByRole("combobox", { name: "Rombel" }).press("Enter");
    await operator.getByRole("option", { name: group, exact: true }).press("Enter");
    await expect(main.getByRole("button", { name: new RegExp(child.name) })).toBeVisible();
    await operator
      .getByRole("button", { name: new RegExp(`^Cetak kartu ${group}`) })
      .filter({ visible: true })
      .click();
    await expect(card).toHaveCount(1);
    const first = await code();
    expect(first).toMatch(/^CDK1:[A-Z2-7]{26}$/);
    await printed();
    if (process.env.CDK_LIVE_SHOTS)
      await operator.screenshot({ path: `${process.env.CDK_LIVE_SHOTS}/${width}-kartu.png` });

    // The teller scans it like any savings card.
    const teller = await asRole(browser, "teller", { width });
    const lookup = async (text: string) => {
      const response = await teller.request.post("/api/v1/finance/savings/cards/lookup", {
        headers: { "X-Unit-ID": unit },
        data: { cardCode: text.replace("CDK1:", "") },
      });
      expect(response.status()).toBe(200);
      return ((await response.json()) as { items: { id: string; card?: { status: string } }[] })
        .items[0];
    };
    expect(await lookup(first)).toMatchObject({ id: child.accountId });

    // A lost card stops at once and the next one works.
    await main.getByRole("button", { name: new RegExp(child.name) }).click();
    await dialog.getByRole("button", { name: "Ganti kartu" }).click();
    await dialog.getByRole("button", { name: "Ganti kartu" }).click();
    await expect(paper).toHaveCount(1);
    const second = await code();
    await printed();
    expect(second).not.toBe(first);
    expect((await lookup(first))?.card?.status).toBe("blocked");
    expect((await lookup(second))?.card?.status).not.toBe("blocked");
    expect(await operator.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    for (const page of [operator, teller]) await page.context().close();
  });
}
