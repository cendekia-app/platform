import { expect, test } from "@playwright/test";

test("AC-009: a workspace switch replaces an unsupported page with the new unit’s Beranda", async ({
  page,
}) => {
  // The stock synthetic tenant exposes Lembaga only at foundation scope, even before that page is implemented.
  await page.goto("/foundation-org/institutions?lens=kelola&class=old-class#old-record");
  const origin = page.url();
  const main = page.getByRole("main");
  await expect(main.getByRole("heading", { level: 1, name: "Lembaga" })).toBeVisible();
  const documentStart = await page.evaluate(() => performance.timeOrigin);
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();

  await expect(page).toHaveURL((url) => url.pathname === "/" && url.searchParams.has("unit"));
  const destination = new URL(page.url());
  expect([...destination.searchParams.keys()]).toEqual(["unit"]);
  expect(destination.hash).toBe("");
  await expect(main.getByRole("heading", { name: /^Selamat / })).toBeFocused();
  expect(await page.evaluate(() => performance.timeOrigin)).toBe(documentStart);

  await page.goBack();
  await expect(page).toHaveURL(origin);
  await expect(main.getByRole("heading", { level: 1, name: "Lembaga" })).toBeVisible();
  await page.goForward();
  await expect(page).toHaveURL(destination.href);
  await expect(main.getByRole("heading", { name: /^Selamat / })).toBeVisible();
});

test("a supported Setoran Kelas address stays on that page when changing units", async ({
  page,
}) => {
  await page.goto("/");
  const pick = async (from: RegExp, to: string) => {
    await page.getByRole("button", { name: from }).filter({ visible: true }).first().click();
    await page.getByRole("menuitemradio", { name: to }).click();
  };
  await pick(/Semua lembaga/, "SD Bina Bangsa");
  await expect(page).toHaveURL((url) => url.searchParams.has("unit"));
  const source = new URL(page.url()).searchParams.get("unit")!;
  await page.goto(`/finance/savings?unit=${source}&lens=kelola&class=keep-class#keep-anchor`);
  const pageTitle = page.getByRole("main").getByRole("heading", { name: "Tabungan", level: 1 });
  await expect(pageTitle).toBeVisible();
  await pick(/SD Bina Bangsa/, "SMP Bina Bangsa");
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === "/finance/savings" &&
      url.searchParams.has("unit") &&
      url.searchParams.get("unit") !== source &&
      url.searchParams.get("lens") === "kelola" &&
      url.searchParams.get("class") === "keep-class" &&
      url.hash === "#keep-anchor",
  );
  await expect(pageTitle).toBeVisible();
});
