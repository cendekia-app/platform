import { type Locator, expect, test } from "@playwright/test";

for (const width of [1023, 390]) {
  test(`a desktop account menu dismisses safely on resize to ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width: 1024, height: 900 });
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.goto("/tasks");
    const original = page.url();

    const profile = page
      .getByRole("complementary")
      .getByRole("button", { name: /Hana Prameswari/ });
    const menu = page.getByRole("menu");
    await profile.press("Enter");
    await expect(menu.getByRole("menuitem", { name: "Pengaturan akun" })).toBeFocused();

    await page.setViewportSize({ width, height: 900 });
    await expect(menu).toHaveCount(0);
    const opener = page.getByRole("button", { name: "Buka menu" });
    await expect(opener).toBeFocused();
    await expect(page).toHaveURL(original);

    await page.keyboard.press("Enter");
    const drawer = page.getByRole("dialog", { name: "Menu" });
    await expect(drawer.getByRole("button", { name: "Tutup menu" })).toBeFocused();
    await page.keyboard.press("Escape");
    await expect(opener).toBeFocused();

    await page.setViewportSize({ width: 1024, height: 900 });
    await expect(profile).toBeVisible();
    await expect(menu).toHaveCount(0);
    await profile.press("Enter");
    await page.keyboard.press("Escape");
    await expect(profile).toBeFocused();
  });
}

/** Hold the real exit animation at the close render so the test never races wall-clock time. */
function holdMenuExit(menu: Locator) {
  return menu.evaluateHandle((element) => {
    const state: { exit?: CSSAnimation } = {};
    const observer = new MutationObserver(() => {
      if (element.getAttribute("data-state") !== "closed") return;
      observer.disconnect();
      const animation = element
        .getAnimations()
        .find(
          (candidate): candidate is CSSAnimation =>
            candidate instanceof CSSAnimation && candidate.animationName === "exit",
        );
      animation?.pause();
      state.exit = animation;
    });
    observer.observe(element, { attributeFilter: ["data-state"] });
    return state;
  });
}

for (const keepPageFocus of [true, false]) {
  const expected = keepPageFocus ? "keeps page focus" : "restores the visible profile trigger";

  test(`a rapid return to desktop ${expected} when the account menu exits`, async ({ page }) => {
    await page.setViewportSize({ width: 1024, height: 900 });
    await page.emulateMedia({ reducedMotion: "no-preference" });
    await page.goto("/");
    const url = page.url();
    // The modal hides main from role queries until its paused exit animation finishes.
    const mainControl = page
      .locator('main a[href="/foundation-org/institutions"]')
      .filter({ hasText: /^Lembaga$/ });
    await expect(mainControl).toBeVisible();
    await expect(mainControl).toHaveAccessibleName("Lembaga");
    const profile = page
      .getByRole("complementary")
      .getByRole("button", { name: /Hana Prameswari/ });
    const menu = page.locator('[role="menu"]');

    await profile.press("Enter");
    await expect(menu.getByRole("menuitem", { name: "Pengaturan akun" })).toBeFocused();
    const animation = await holdMenuExit(menu);
    await page.setViewportSize({ width: 1023, height: 900 });
    await expect.poll(() => animation.evaluate(({ exit }) => exit?.playState)).toBe("paused");
    await page.setViewportSize({ width: 1024, height: 900 });

    if (keepPageFocus) {
      await mainControl.focus();
      await expect(mainControl).toBeFocused();
    }

    await animation.evaluate(({ exit }) => exit?.play());
    await expect(menu).toHaveCount(0);
    await expect(keepPageFocus ? mainControl : profile).toBeFocused();
    await expect(page).toHaveURL(url);
  });
}

test("a staff member who is a parent opens the family portal without a staff workspace", async ({
  page,
}) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto("/tasks");
  await page
    .getByRole("complementary")
    .getByRole("button", { name: /Hana Prameswari/ })
    .press("Enter");
  await page.getByRole("menuitem", { name: "Anak saya" }).click();
  await expect(page).toHaveURL(/\/my-children$/);
  await expect(page.getByRole("complementary")).toHaveCount(0);
  await expect(page.locator("#child-savings")).toBeVisible();
});
