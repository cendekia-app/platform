import { expect, test } from "@playwright/test";

const entryAsset = /\/assets\/index-[^/]+\.js$/;
const recoveryTitle = "Cendekia belum terbuka";
const berandaGreeting = /^Selamat (datang|pagi|siang|sore|malam)/;

test("AC-021: keyboard retry opens the same Beranda after the startup module fails", async ({
  page,
}) => {
  let unavailable = true;
  let startupRequests = 0;
  // Vite's preview serves the built entry, not the development module path.
  await page.route(entryAsset, (route) => {
    startupRequests += 1;
    return unavailable ? route.abort() : route.continue();
  });

  await page.goto("/?recovery=1");
  const originalUrl = page.url();
  expect(startupRequests).toBe(1);
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: berandaGreeting })).toHaveCount(0);

  const retry = page.getByRole("link", { name: "Muat ulang", exact: true });
  await page.keyboard.press("Tab");
  await expect(retry).toBeFocused();
  unavailable = false;
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(originalUrl);
  await expect(page.getByRole("heading", { level: 1, name: berandaGreeting })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toHaveCount(0);
  expect(startupRequests).toBe(2);
});

test("normal startup shows Beranda without leaving a recovery message", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1, name: berandaGreeting })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toHaveCount(0);
});

test("a retry before styles or scripts load preserves a Setoran Kelas link and its unit", async ({
  baseURL,
  browser,
  page,
}) => {
  // Discover a real demo unit in a separate context so its worker and cache cannot warm this cold load.
  const setup = await browser.newContext({ baseURL });
  let url: URL;
  try {
    const unitPage = await setup.newPage();
    await unitPage.goto("/");
    await unitPage
      .getByRole("button", { name: /Semua lembaga/ })
      .filter({ visible: true })
      .first()
      .click();
    await unitPage.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(unitPage).toHaveURL(/unit=/);
    url = new URL("/finance/savings", unitPage.url());
    url.search = new URL(unitPage.url()).search;
  } finally {
    await setup.close();
  }
  await page.emulateMedia({ colorScheme: "dark" });

  let unavailable = true;
  let blockedStyles = 0;
  await page.route(entryAsset, (route) => (unavailable ? route.abort() : route.continue()));
  await page.route(/\/assets\/[^/]+\.css$/, (route) => {
    if (!unavailable) return route.continue();
    blockedStyles += 1;
    return route.abort();
  });
  await page.goto(url.href);
  expect(blockedStyles).toBeGreaterThan(0);
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toBeVisible();

  const retry = page.getByRole("link", { name: "Muat ulang", exact: true });
  await page.keyboard.press("Tab");
  await expect(retry).toBeFocused();
  await expect(retry).toHaveCSS("text-decoration-line", "underline");
  const retrying = page.waitForRequest(
    (request) => request.isNavigationRequest() && request.url() === url.href,
  );
  // A persistent failure still has a manual retry; recovering the assets does not auto-redirect.
  const reloaded = page.waitForEvent("load");
  await page.keyboard.press("Enter");
  await Promise.all([retrying, reloaded]);
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toBeVisible();
  unavailable = false;
  await page.keyboard.press("Tab");
  await expect(retry).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(url.href);
  await expect(page.getByRole("heading", { level: 1, name: "Tabungan" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toHaveCount(0);
});
