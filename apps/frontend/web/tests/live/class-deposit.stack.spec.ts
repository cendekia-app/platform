import { expect, type Page, test } from "@playwright/test";

import { asRupiah } from "../../src/lib/rupiah";
import { asRole, school } from "./stack";

// Each width deposits for another student, so the two runs do not share a balance.
for (const [width, row, amount] of [
  [360, 0, 23_000],
  [1280, 1, 37_000],
] as const) {
  test(`a class deposit counted blind raises the balance by that amount at ${width} px`, async ({
    browser,
  }) => {
    const { units, students } = school();
    const unit = units[0];
    const student = students["4A"]?.[row];
    if (!student) throw new Error("4A has no such student");
    const rupiah = new RegExp(`Rp\\s?${amount.toLocaleString("id-ID").replace(".", "\\.")}`);
    const teacher = await asRole(browser, "homeroom_teacher", { width });
    const treasurer = await asRole(browser, "treasurer", { width });
    const balance = (page: Page) => readBalance(page, unit, student.accountId);
    const before = await balance(treasurer);

    await teacher.goto("/finance/savings?unit=" + unit);
    await teacher.getByRole("textbox", { name: student.name }).fill(String(amount));
    await teacher.getByRole("button", { name: "Simpan setoran" }).click();
    await teacher.getByRole("button", { name: "Konfirmasi setoran" }).click();
    const receipt = teacher.getByRole("region", { name: "Struk setoran terakhir" });
    await expect(receipt).toContainText(student.name);
    await expect(receipt).toContainText(rupiah);
    expect(await balance(treasurer)).toBe(before);

    await teacher.goto("/teller-desk/handover?unit=" + unit);
    await teacher.getByRole("button", { name: "Serahkan kas" }).click();
    await expect(teacher.getByRole("status").filter({ hasText: "Perlu dihitung" })).toBeVisible();

    // The home page tells the treasurer that cash waits, without giving the amount away.
    await treasurer.goto("/?unit=" + unit);
    await expect(treasurer.getByText(/^\d+\+? perlu dihitung$/).first()).toBeVisible();
    await expect(treasurer.getByRole("main")).not.toContainText(rupiah);
    if (process.env.CDK_LIVE_SHOTS)
      await treasurer.screenshot({
        path: `${process.env.CDK_LIVE_SHOTS}/${width}-beranda-bendahara.png`,
      });
    await treasurer.getByRole("link", { name: "Buka Serah Terima" }).click();
    const counted = treasurer.getByRole("textbox", { name: "Jumlah uang yang dihitung" });
    await expect(counted).toBeVisible();
    // The count is blind: nothing on the page gives the expected amount away.
    await expect(treasurer.getByRole("main")).not.toContainText(rupiah);
    await counted.fill(String(amount));
    await treasurer.getByRole("button", { name: "Cocokkan" }).click();
    await expect(treasurer.getByText("Cocok dengan catatan wali kelas.")).toBeVisible();

    expect(await balance(treasurer)).toBe(before + BigInt(amount));
    await treasurer.goto("/savings/accounts?unit=" + unit);
    await expect(treasurer.getByRole("button", { name: new RegExp(student.name) })).toContainText(
      new RegExp(
        `Rp\\s?${(before + BigInt(amount)).toLocaleString("id-ID").replace(/\./g, "\\.")}`,
      ),
    );

    await Promise.all([teacher.context().close(), treasurer.context().close()]);
  });
}

async function readBalance(page: Page, unit: string, accountId: string) {
  const response = await page.request.get("/api/v1/finance/savings/accounts/" + accountId, {
    headers: { "X-Unit-ID": unit },
  });
  expect(response.status()).toBe(200);
  return asRupiah(((await response.json()) as { balance: number }).balance);
}
