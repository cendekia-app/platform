import { expect, test } from "@playwright/test";

const entryAsset = /\/assets\/index-[^/]+\.js$/;
const recoveryTitle = "Cendekia belum terbuka";
const berandaGreeting = /^Selamat (datang|pagi|siang|sore|malam)/;

test("AC-021: keyboard retry opens the same Beranda after the startup module fails", async ({
  page,
}) => {
  let startupRequests = 0;
  // Vite's preview serves the built entry, not the development module path.
  page.on("request", (request) => {
    if (entryAsset.test(request.url())) startupRequests += 1;
  });
  await page.route(entryAsset, (route) => route.abort());

  await page.goto("/?recovery=1");
  const originalUrl = page.url();
  expect(startupRequests).toBe(1);
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: berandaGreeting })).toHaveCount(0);

  const retry = page.getByRole("link", { name: "Muat ulang", exact: true });
  await page.keyboard.press("Tab");
  await expect(retry).toBeFocused();
  // A route that stays also holds up every other file of the page.
  await page.unroute(entryAsset);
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

test("the document retry has a touch target without styles or scripts and preserves the unit", async ({
  baseURL,
  browser,
  isMobile,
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
  await page.setViewportSize({ width: 320, height: 700 });
  await page.emulateMedia({ colorScheme: "dark", reducedMotion: "reduce" });

  let unavailable = true;
  let blockedStyles = 0;
  await page.route(url.href, async (route) => {
    if (!unavailable) return route.continue();
    const response = await route.fetch();
    // Model a host that refuses inline CSS and JavaScript without changing the app's policy.
    return route.fulfill({
      response,
      headers: {
        ...response.headers(),
        "content-security-policy": "style-src 'self'; script-src 'self'",
      },
    });
  });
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
  const retryAtEdge = async (corner: "top-left" | "bottom-right") => {
    const { x, y, width, height } = await retry.evaluate((link) =>
      (link.firstElementChild ?? link).getBoundingClientRect().toJSON(),
    );
    expect(width).toBeGreaterThanOrEqual(44);
    expect(height).toBeGreaterThanOrEqual(44);
    const left = corner === "top-left";
    const point = {
      x: x + (left ? 2 : width - 2),
      y: y + (left ? 2 : height - 2),
    };
    const retrying = page.waitForRequest(
      (request) => request.isNavigationRequest() && request.url() === url.href,
    );
    const reloaded = page.waitForEvent("load");
    if (isMobile) await page.touchscreen.tap(point.x, point.y);
    else await page.mouse.click(point.x, point.y);
    await Promise.all([retrying, reloaded]);
  };
  // A persistent failure still has a manual retry; recovering the assets does not auto-redirect.
  await retryAtEdge("bottom-right");
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toBeVisible();
  unavailable = false;
  await retryAtEdge("top-left");
  await expect(page).toHaveURL(url.href);
  await expect(page.getByRole("heading", { level: 1, name: "Setoran Kelas" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1, name: recoveryTitle })).toHaveCount(0);
});
