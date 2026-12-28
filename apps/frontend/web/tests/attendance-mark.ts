import { expect, type Locator } from "@playwright/test";

const button = (row: Locator, label?: string) =>
  row.getByRole("button", label ? { name: new RegExp(`: ${label}$`) } : {});

/** Taps a pupil until the letter says what the teacher means, as a finger would. */
export async function mark(row: Locator, label: string) {
  for (let tap = 0; tap < 5; tap += 1) {
    if (await button(row, label).count()) return;
    const before = await button(row).getAttribute("aria-label");
    await button(row).click();
    await expect(button(row)).not.toHaveAttribute("aria-label", before!);
  }
  await expectMark(row, label);
}

export const expectMark = (row: Locator, label: string) => expect(button(row, label)).toBeVisible();
