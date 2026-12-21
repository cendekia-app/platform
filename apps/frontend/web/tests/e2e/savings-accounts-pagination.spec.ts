import { expect, test, type Locator, type Page } from "@playwright/test";

async function openAccounts(page: Page, width: number, theme: string, percent: number) {
  await page.setViewportSize({ width, height: 900 });
  await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
  await page.goto("/");
  await page
    .getByRole("button", { name: /Semua lembaga/ })
    .filter({ visible: true })
    .first()
    .click();
  await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
  await expect(page).toHaveURL(/unit=/);
  const unit = new URL(page.url()).searchParams.get("unit");
  if (!unit) throw new Error("Expected the explicitly selected synthetic unit");
  await page.goto(`/finance/savings?unit=${encodeURIComponent(unit)}`);
  await expect(page.getByRole("table", { name: "Rekening" })).toBeVisible();
  await page.locator("html").evaluate(async (root, textSize) => {
    root.style.fontSize = `${textSize}%`;
    await document.fonts.ready;
  }, percent);
}

/** Includes the card boundary: viewport-only overflow checks miss this failure. */
async function pagerGeometry(next: Locator) {
  return next.evaluate((button) => {
    const card = button.closest('[data-slot="card"]');
    const pager = button.closest("nav") ?? button.parentElement?.parentElement;
    const controls = button.parentElement;
    const scroller = card?.querySelector("div.overflow-x-auto");
    if (!card || !pager || !controls || !scroller)
      throw new Error("Expected a grid pager and its card");
    pager.scrollIntoView({ block: "center", inline: "nearest" });
    const bounds = button.getBoundingClientRect();
    const cardBox = card.getBoundingClientRect();
    const pagerBox = pager.getBoundingClientRect();
    const controlsBox = controls.getBoundingClientRect();
    const viewport = document.documentElement.clientWidth;
    const left = Math.max(0, cardBox.left, pagerBox.left, bounds.left);
    const right = Math.min(viewport, cardBox.right, pagerBox.right, bounds.right);
    const hit = document.elementFromPoint(
      bounds.x + bounds.width / 2,
      bounds.y + bounds.height / 2,
    );
    return {
      visibleWidth: Math.max(0, Math.round(right - left)),
      buttonWidth: Math.round(bounds.width),
      hit: button.contains(hit),
      pageHasOverflow: document.documentElement.scrollWidth !== viewport,
      pagerWidth: Math.round(pagerBox.width),
      pagerScrollWidth: pager.scrollWidth,
      pagerHeight: Math.round(pagerBox.height),
      controlsWidth: Math.round(controlsBox.width),
      controlsHeight: Math.round(controlsBox.height),
      countAndControlsShareRow:
        Math.abs(pager.firstElementChild!.getBoundingClientRect().top - bounds.top) < 15,
      tablePan: scroller.scrollLeft,
      tableStillPannable: scroller.scrollWidth > scroller.clientWidth,
    };
  });
}

async function tapCenter(page: Page, target: Locator) {
  const box = await target.boundingBox();
  if (!box) throw new Error("Expected a hit-testable pagination button");
  await page.touchscreen.tap(box.x + box.width / 2, box.y + box.height / 2);
}

for (const [width, theme] of [
  [320, "dark"],
  [360, "light"],
  [390, "light"],
  [1024, "dark"],
] as const) {
  test(`AC-016: account pagination stays operable at 200% text and ${width}px`, async ({
    page,
    isMobile,
  }) => {
    await openAccounts(page, width, theme, 200);
    const next = page.getByRole("button", { name: "Berikutnya" });
    const prev = page.getByRole("button", { name: "Sebelumnya" });
    await expect(next).toBeEnabled();
    await expect(prev).toBeDisabled();

    const before = await pagerGeometry(next);
    await test.info().attach("account-pager-geometry", {
      body: JSON.stringify(before),
      contentType: "application/json",
    });
    expect(before.visibleWidth, JSON.stringify(before)).toBe(before.buttonWidth);
    expect(before.hit).toBe(true);
    expect(before.pagerScrollWidth).toBe(before.pagerWidth);
    expect(before.countAndControlsShareRow).toBe(false);
    expect(before.tableStillPannable).toBe(true);
    expect(before.tablePan).toBe(0);
    expect(before.pageHasOverflow).toBe(false);

    const pager = page.getByRole("navigation", { name: "Rekening", exact: true });
    await expect(pager).toContainText("Menampilkan 25 dari 641");
    await expect(pager.getByRole("button", { name: "Halaman 1", exact: true })).toHaveAttribute(
      "aria-current",
      "page",
    );
    if (isMobile) {
      await tapCenter(page, next);
    } else {
      await pager
        .getByRole("button", { name: /^Halaman \d+$/ })
        .last()
        .focus();
      await page.keyboard.press("Tab");
      await expect(next).toBeFocused();
      await page.keyboard.press("Enter");
    }
    await expect(pager.getByRole("button", { name: "Halaman 2", exact: true })).toHaveAttribute(
      "aria-current",
      "page",
    );
    await expect(prev).toBeEnabled();
    const after = await pagerGeometry(next);
    expect(after.tablePan).toBe(0);
    if (isMobile) await tapCenter(page, prev);
    else await prev.press("Space");
    await expect(prev).toBeDisabled();
    await expect(pager.getByRole("button", { name: "Halaman 1", exact: true })).toHaveAttribute(
      "aria-current",
      "page",
    );
    await expect(pager).toContainText("Menampilkan 25 dari 641");
  });
}

test("AC-016: account pagination keeps its usual desktop alignment at 100% text", async ({
  page,
}) => {
  await openAccounts(page, 1440, "light", 100);
  const next = page.getByRole("button", { name: "Berikutnya" });
  const desktop = await pagerGeometry(next);
  expect(desktop.countAndControlsShareRow).toBe(true);
  expect(desktop.controlsWidth).toBe(216);
  expect(desktop.pagerHeight).toBe(53);
  expect(desktop.visibleWidth).toBe(desktop.buttonWidth);
  expect(desktop.hit).toBe(true);
});
