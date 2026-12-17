import { expect, type Locator, test } from "@playwright/test";

const focusState = (control: Locator) =>
  control.evaluate(async (element) => {
    // Sample the settled state, not the transition from the previous focus position.
    await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()));
    await Promise.allSettled(element.getAnimations().map((animation) => animation.finished));
    return {
      keyboardVisible: element.matches(":focus-visible"),
      shadow: getComputedStyle(element).boxShadow,
    };
  });

for (const theme of ["light", "dark"]) {
  test(`AC-005: keyboard focus remains visible on an invalid Setoran Kelas input in ${theme}`, async ({
    page,
  }) => {
    await page.emulateMedia({ reducedMotion: "reduce" });
    await page.addInitScript((value) => localStorage.setItem("cendekia-theme", value), theme);
    await page.goto("/");
    await page
      .getByRole("button", { name: /Semua lembaga/ })
      .filter({ visible: true })
      .first()
      .click();
    await page.getByRole("menuitemradio", { name: "SD Bina Bangsa" }).click();
    await expect(page).toHaveURL(/unit=/);
    await page.goto(`/finance/savings${new URL(page.url()).search}`);

    const account = page.getByLabel("ID rekening murid", { exact: true });
    const amount = page.getByLabel("Nominal", { exact: true });
    const submit = page.getByRole("button", { name: "Catat setoran" });
    await expect(account).toBeVisible();
    await expect(account).not.toHaveAttribute("aria-invalid", "true");

    await amount.focus();
    const normalRest = await focusState(account);
    await page.keyboard.press("Shift+Tab");
    await expect(account).toBeFocused();
    await expect.poll(() => focusState(account)).toMatchObject({ keyboardVisible: true });
    await expect.poll(async () => (await focusState(account)).shadow).not.toBe(normalRest.shadow);
    await expect(account).toHaveCSS("outline-style", "none");

    // A blank submission is refused by form validation; no deposit is sent.
    await submit.focus();
    await page.keyboard.press("Enter");
    await expect(account).toHaveAttribute("aria-invalid", "true");
    await expect(account).not.toBeFocused();
    await expect.poll(async () => (await focusState(account)).shadow).not.toBe(normalRest.shadow);
    const invalidRest = await focusState(account);
    await expect(account).toHaveCSS("outline-style", "none");

    await amount.focus();
    await page.keyboard.press("Shift+Tab");
    await expect(account).toBeFocused();
    await expect
      .poll(() => focusState(account))
      .toEqual({
        keyboardVisible: true,
        shadow: invalidRest.shadow,
      });
    await expect(account).toHaveCSS("outline-style", "solid");
    await expect(account).toHaveCSS("outline-width", "2px");
    await expect(account).toHaveCSS("outline-offset", "2px");
    await expect(account).toHaveCSS(
      "outline-color",
      theme === "light" ? "rgb(36, 83, 230)" : "rgb(123, 156, 255)",
    );

    await page.keyboard.press("Tab");
    await expect(amount).toBeFocused();
    await expect(account).toHaveCSS("outline-style", "none");
  });
}
