import { expect, test } from "@playwright/test";

const savingsAsset = /\/assets\/savings-[^/]+\.js$/;

test("AC-021: retry a failed route asset and keep the selected unit", async ({
  context,
  isMobile,
  page,
}) => {
  const startupAssets = new Set<string>();
  const unavailableAssets = new Set<string>();
  const restoredAssets = new Set<string>();
  let visitingSavings = false;
  let unavailable = true;
  let documentRequests = 0;
  page.on("request", (request) => {
    if (request.isNavigationRequest() && request.resourceType() === "document") documentRequests++;
  });

  // The demo worker can make the network request itself. A context route sees that request too.
  await context.route(savingsAsset, (route) => {
    const asset = new URL(route.request().url()).pathname;
    if (!visitingSavings) {
      startupAssets.add(asset);
    } else if (!startupAssets.has(asset)) {
      // Leave the shared savings code needed by the shell alone, even if the router reloads the document.
      if (unavailable) {
        unavailableAssets.add(asset);
        return route.fulfill({ status: 503, headers: { "cache-control": "no-store" } });
      }
      if (unavailableAssets.has(asset)) restoredAssets.add(asset);
    }
    return route.continue();
  });

  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  await expect(page.getByRole("heading", { level: 1, name: /^Selamat / })).toBeVisible();
  const selectedUnit = new URL(page.url()).search;
  const destination = new URL("/finance/savings", page.url());
  destination.search = selectedUnit;

  if (isMobile) await page.getByRole("button", { name: "Buka menu" }).click();
  visitingSavings = true;
  await page.getByRole("button", { name: "Tabungan", exact: true }).click();

  const failure = page.getByRole("heading", { level: 1, name: "Halaman ini gagal dimuat" });
  const retry = page.getByRole("button", { name: "Muat ulang", exact: true });
  await expect(failure).toBeVisible();
  await expect(page.getByText("500", { exact: true })).toBeVisible();
  await expect(page).toHaveURL(destination.href);
  expect(unavailableAssets.size).toBeGreaterThan(0);

  const documentsBeforeRetry = documentRequests;
  unavailable = false;
  await retry.click();

  await expect(
    page.getByRole("heading", { level: 1, name: "Tabungan", exact: true }),
  ).toBeVisible();
  await expect(failure).not.toBeVisible();
  await expect(page).toHaveURL(destination.href);
  expect(restoredAssets.size).toBeGreaterThan(0);
  expect(documentRequests).toBe(documentsBeforeRetry);
});
