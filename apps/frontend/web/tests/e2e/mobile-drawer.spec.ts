import { expect, test, type Page } from "@playwright/test";

type State = "open" | "closed";
type Frames = { duration: number; positions: [number, number][] };
type MotionWindow = Window & { drawerFrameProof?: Promise<Frames>; heldDrawerExit?: Animation };

/** Observe the native CSS animation before Playwright's hit testing can wait for it to settle. */
async function recordMotion(page: Page, targetState: State, holdExit = false) {
  await page.evaluate(
    ({ state, hold }) => {
      const proofWindow = window as MotionWindow;
      proofWindow.drawerFrameProof = new Promise<Frames>((resolve, reject) => {
        const observer = new MutationObserver(capture);
        const timeout = window.setTimeout(() => {
          observer.disconnect();
          reject(new Error(`The drawer never started its ${state} animation`));
        }, 10_000); // a busy CI runner may take seconds before the tap lands

        function capture() {
          const panel = document.querySelector<HTMLElement>(
            `[data-slot="sheet-content"][data-state="${state}"]`,
          );
          const expected = state === "open" ? "enter" : "exit";
          const animation = panel
            ?.getAnimations()
            .find(
              (candidate) =>
                candidate instanceof CSSAnimation && candidate.animationName === expected,
            );
          if (!panel || !animation) return;
          observer.disconnect();
          window.clearTimeout(timeout);
          const duration = animation.effect?.getComputedTiming().duration;
          if (typeof duration !== "number") {
            reject(new Error(`The drawer's ${state} animation has no measurable duration`));
            return;
          }
          // Seek the compiled CSS timeline, not a substitute animation. Each seek computes actual geometry.
          animation.pause();
          const positions: [number, number][] = [0, 0.1, 0.4, 0.85].map((fraction) => {
            animation.currentTime = duration * fraction;
            const { left, top } = panel.getBoundingClientRect();
            return [Math.round(left), Math.round(top)];
          });
          if (hold) {
            animation.currentTime = duration * 0.5;
            proofWindow.heldDrawerExit = animation;
          } else {
            animation.finish();
          }
          resolve({ duration, positions });
        }

        observer.observe(document.body, {
          childList: true,
          subtree: true,
          attributes: true,
          attributeFilter: ["data-state"],
        });
        capture();
      });
    },
    { state: targetState, hold: holdExit },
  );
}

async function capturedMotion(page: Page): Promise<Frames> {
  return page.evaluate(async () => {
    const proofWindow = window as MotionWindow;
    if (!proofWindow.drawerFrameProof) throw new Error("No drawer animation capture was armed");
    return proofWindow.drawerFrameProof;
  });
}

for (const [width, theme] of [
  [320, "light"],
  [390, "dark"],
  [768, "light"],
  [820, "dark"],
] as const) {
  test(`AC-020: the menu opens and closes horizontally at ${width}px in ${theme}`, async ({
    page,
    isMobile,
  }) => {
    await page.setViewportSize({ width, height: 900 });
    await page.emulateMedia({ reducedMotion: "no-preference" });
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.goto("/");

    const open = page.getByRole("button", { name: "Buka menu" });
    await expect(open).toBeVisible();
    await recordMotion(page, "open");
    if (isMobile) await open.tap();
    else await open.click();
    const entrance = await capturedMotion(page);

    const drawer = page.getByRole("dialog", { name: "Menu" });
    await expect(drawer).toBeVisible();
    await expect
      .poll(() =>
        drawer.evaluate((panel) => {
          const { left, top, width: panelWidth, height } = panel.getBoundingClientRect();
          return [left, top, panelWidth, height].map(Math.round);
        }),
      )
      .toEqual([0, 0, 280, 900]);

    await recordMotion(page, "closed");
    const close = drawer.getByRole("button", { name: "Tutup menu" });
    if (isMobile) await close.tap();
    else await close.click();
    const exit = await capturedMotion(page);
    await test.info().attach("drawer-css-frames", {
      body: JSON.stringify({ entrance, exit }),
      contentType: "application/json",
    });
    await expect(drawer).not.toBeVisible();
    await expect(open).toBeFocused();

    expect
      .soft(entrance.positions, `enter, actual CSS frames: ${JSON.stringify(entrance)}`)
      .toEqual(entrance.positions.map(([left]) => [left, 0]));
    expect
      .soft(exit.positions, `exit, actual CSS frames: ${JSON.stringify(exit)}`)
      .toEqual(exit.positions.map(([left]) => [left, 0]));
    expect(entrance.positions[0]?.[0]).toBe(-280);
    expect(entrance.positions.some(([x]) => x > -280 && x < 0)).toBe(true);
    expect(exit.positions[0]?.[0]).toBe(0);
    expect(exit.positions.some(([x]) => x < -140)).toBe(true);
  });
}

test("AC-020: both drawer animations honor reduced motion and restore focus", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/");
  const open = page.getByRole("button", { name: "Buka menu" });

  await recordMotion(page, "open");
  await open.press("Enter");
  const entrance = await capturedMotion(page);
  const drawer = page.getByRole("dialog", { name: "Menu" });
  await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();
  await recordMotion(page, "closed");
  await page.keyboard.press("Escape");
  const exit = await capturedMotion(page);
  await expect(drawer).not.toBeVisible();
  await expect(open).toBeFocused();

  expect(entrance.duration).toBeLessThanOrEqual(1);
  expect(exit.duration).toBeLessThanOrEqual(1);
});

test("AC-020: the left drawer retains the deliberate edge in RTL", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.goto("/");
  await page.locator("html").evaluate((root) => root.setAttribute("dir", "rtl"));
  await recordMotion(page, "open");
  await page.getByRole("button", { name: "Buka menu" }).press("Enter");
  const entrance = await capturedMotion(page);
  await expect(page.getByRole("dialog", { name: "Menu" })).toBeVisible();
  expect(entrance.positions[0]).toEqual([-280, 0]);
});

test("AC-020: desktop keeps its sidebar instead of a mobile drawer trigger", async ({ page }) => {
  await page.setViewportSize({ width: 1024, height: 900 });
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Buka menu" })).not.toBeVisible();
  await expect(page.getByRole("complementary").first()).toBeVisible();
});

test("AC-020: a named menu close is reachable and returns focus to the opener", async ({
  page,
  isMobile,
}) => {
  await page.setViewportSize({ width: 390, height: 900 });
  await page.goto("/");
  const open = page.getByRole("button", { name: "Buka menu" });
  const url = page.url();
  await open.press("Enter");
  const drawer = page.getByRole("dialog", { name: "Menu" });
  const close = drawer.getByRole("button", { name: "Tutup menu" });
  await expect(close).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect
    .poll(() => drawer.evaluate((panel) => panel.contains(document.activeElement)))
    .toBe(true);
  await page.keyboard.press("Tab");
  await expect(close).toBeFocused();
  await expect(close).toBeInViewport({ ratio: 1 });

  if (isMobile) {
    await close.tap();
  } else {
    await page.keyboard.press("Space");
  }

  await expect(drawer).not.toBeVisible();
  await expect(open).toBeFocused();
  await expect(page).toHaveURL(url);
});

test("AC-020: resizing to desktop moves focus out of the open drawer", async ({ page }) => {
  await page.setViewportSize({ width: 1023, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/tasks");
  const origin = await page.evaluate(() => ({ url: location.href, history: history.length }));
  const opener = page.getByRole("button", { name: "Buka menu" });
  await opener.press("Enter");
  const drawer = page.getByRole("dialog", { name: "Menu" });
  const mobileTask = drawer.getByRole("link", { name: /^Tugas\b/ });
  await mobileTask.focus();
  await expect(mobileTask).toBeFocused();

  await page.setViewportSize({ width: 1024, height: 900 });
  await expect(drawer).toHaveCount(0);
  const desktopTask = page.getByRole("complementary").getByRole("link", { name: /^Tugas\b/ });
  await expect(desktopTask).toBeFocused();

  await page.setViewportSize({ width: 1023, height: 900 });
  await expect(opener).toBeFocused();
  await expect(drawer).toHaveCount(0);
  expect(await page.evaluate(() => ({ url: location.href, history: history.length }))).toEqual(
    origin,
  );
});

test("AC-020: resizing does not steal focus from main content", async ({ page }) => {
  await page.setViewportSize({ width: 1024, height: 900 });
  await page.goto("/tasks");
  const main = page.getByRole("main");
  await expect(main.getByRole("heading", { level: 1, name: "Tugas", exact: true })).toBeVisible();
  await main.focus();
  await expect(main).toBeFocused();
  await page.setViewportSize({ width: 1023, height: 900 });
  await expect(page.getByRole("button", { name: "Buka menu" })).toBeVisible();
  await expect(main).toBeFocused();
  await expect(page.getByRole("dialog", { name: "Menu" })).toHaveCount(0);
});

test("AC-020: resizing to desktop uses the page heading when the drawer close has focus", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1023, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/tasks");
  const main = page.getByRole("main");
  const heading = main.getByRole("heading", { level: 1, name: "Tugas", exact: true });
  await expect(heading).toBeVisible();
  await main.evaluate((scroller) => {
    const spacer = document.createElement("div");
    spacer.style.cssText = "height: 1600px; flex-shrink: 0";
    spacer.setAttribute("aria-hidden", "true");
    scroller.firstElementChild?.append(spacer);
    scroller.scrollTop = scroller.scrollHeight;
  });
  await expect(heading).not.toBeInViewport();
  await page.getByRole("button", { name: "Buka menu" }).press("Enter");
  const drawer = page.getByRole("dialog", { name: "Menu" });
  await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();
  await page.setViewportSize({ width: 1024, height: 900 });
  await expect(drawer).toHaveCount(0);
  await expect(heading).toBeFocused();
  await expect(heading).toBeInViewport();
});

test("AC-020: returning to mobile during drawer exit restores focus without reopening it", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1023, height: 900 });
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await page.goto("/tasks");
  const opener = page.getByRole("button", { name: "Buka menu" });
  const drawer = page.getByRole("dialog", { name: "Menu" });
  await opener.press("Enter");
  await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();

  await recordMotion(page, "closed", true);
  await page.setViewportSize({ width: 1024, height: 900 });
  expect((await capturedMotion(page)).duration).toBeGreaterThan(1);
  const exiting = page.locator('[data-slot="sheet-content"][data-state="closed"]');
  await expect(exiting).toBeAttached();

  await page.setViewportSize({ width: 1023, height: 900 });
  await expect(exiting).toBeAttached();
  await page.evaluate(() => {
    const animation = (window as MotionWindow).heldDrawerExit;
    if (!animation) throw new Error("The exit never reached a held frame");
    animation.finish();
  });

  await expect(drawer).toHaveCount(0);
  await expect(opener).toBeFocused();
  await opener.press("Enter");
  await expect(drawer).toBeVisible();
  await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();
});

test("AC-020: resizing to mobile moves focus from the desktop sidebar toggle", async ({ page }) => {
  await page.setViewportSize({ width: 1024, height: 900 });
  await page.emulateMedia({ reducedMotion: "reduce" });
  await page.goto("/tasks");
  const url = page.url();
  const fold = page.getByRole("button", { name: "Ciutkan sidebar" });
  await fold.focus();
  await expect(fold).toBeFocused();

  await page.setViewportSize({ width: 1023, height: 900 });
  const opener = page.getByRole("button", { name: "Buka menu" });
  const drawer = page.getByRole("dialog", { name: "Menu" });
  await expect(fold).toBeHidden();
  await expect(opener).toBeFocused();
  await expect(drawer).toHaveCount(0);
  await expect(page).toHaveURL(url);

  await page.keyboard.press("Enter");
  await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();
});
