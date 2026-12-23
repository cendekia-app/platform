import { readFileSync } from "node:fs";

import { expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const messages = JSON.parse(
  readFileSync(
    new URL("../../../../../packages/i18n/src/locales/id/finance.json", import.meta.url),
    "utf8",
  ),
) as Record<string, string>;

function msg(key: string, values: Record<string, string> = {}): string {
  const text = messages[key];
  if (!text) throw new Error(`Missing finance message key: ${key}`);
  return text.replaceAll(/\{(\w+)\}/g, (_, name: string) => values[name] ?? "");
}

const press = (page: Page, key: string, values?: Record<string, string>) =>
  page
    .getByRole("button", { name: msg(key, values), exact: true })
    .filter({ visible: true })
    .first()
    .click();

for (const [width, wrong, right] of [
  [360, 81_000, 18_000],
  [1280, 92_000, 29_000],
] as const) {
  test(`a mistyped class deposit is put right before it is counted at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const { units, students } = school();
    const unit = units[0];
    const student = students["4A"]?.[4];
    if (!student) throw new Error("4A has no such student");
    const rupiah = (value: number) =>
      new RegExp(`Rp\\s?${value.toLocaleString("id-ID").replaceAll(".", "\\.")}`);

    const shotsDir = process.env.CDK_LIVE_SHOTS;
    let step = 0;
    const shot = async (page: Page, name: string) => {
      step += 1;
      if (!shotsDir) return;
      const file = `${width}-koreksi-${String(step).padStart(2, "0")}-${name}.png`;
      await page.screenshot({ path: `${shotsDir}/${file}`, animations: "disabled" });
    };
    const as = async (role: Role, path: string) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15_000);
      await page.goto(`${path}?unit=${unit}`);
      return page;
    };

    // The homeroom teacher saves the wrong amount.
    const teacher = await as("homeroom_teacher", "/finance/savings");
    await teacher.getByRole("textbox", { name: student.name }).fill(String(wrong));
    await teacher.getByRole("button", { name: "Simpan setoran" }).click();
    await teacher.getByRole("button", { name: "Konfirmasi setoran" }).click();
    await expect(teacher.getByRole("region", { name: "Struk setoran terakhir" })).toContainText(
      rupiah(wrong),
    );

    // They find the deposit and say what it should have been.
    await teacher.goto(`/class-savings/history?unit=${unit}`);
    await expect(teacher.getByRole("button", { name: rupiah(wrong) })).toBeVisible();
    await shot(teacher, "riwayat");
    await teacher.getByRole("button", { name: rupiah(wrong) }).click();
    await expect(teacher.getByRole("dialog")).toContainText(student.name);
    await shot(teacher, "rincian");
    await press(teacher, "correction_line_action", { name: student.name });
    await teacher.getByRole("textbox", { name: msg("correction_amount") }).fill(String(right));
    await teacher
      .getByRole("textbox", { name: msg("approvals_fact_reason") })
      .fill("Angkanya terbalik saat diketik.");
    await shot(teacher, "isi-koreksi");
    await press(teacher, "correction_submit");
    await expect(teacher.getByText(msg("correction_next_pending"))).toBeVisible();
    await shot(teacher, "terkirim");

    // The principal reads both amounts and approves.
    const principal = await as("principal", "/approvals");
    await principal.getByRole("button", { name: new RegExp(student.name) }).click();
    await expect(principal.getByText(rupiah(right)).first()).toBeVisible();
    await shot(principal, "setujui");
    await press(principal, "approvals_action_approve");
    await expect(principal.getByRole("button", { name: new RegExp(student.name) })).toHaveCount(0);

    // The teacher sees the outcome, then hands over the money that was really collected.
    await teacher.goto(`/class-savings/history?unit=${unit}`);
    await expect(teacher.getByRole("button", { name: rupiah(wrong) })).toContainText(
      msg("correction_count", { count: "1" }),
    );
    await shot(teacher, "riwayat-dikoreksi");
    await teacher.getByRole("tab", { name: msg("correction_tab_corrections") }).click();
    const outcome = teacher.getByRole("button", { name: new RegExp(student.name) }).first();
    await expect(outcome).toContainText(msg("correction_status_approved"));
    await shot(teacher, "daftar-koreksi");
    await outcome.click();
    await expect(teacher.getByText(msg("correction_next_approved"))).toBeVisible();
    await shot(teacher, "hasil");
    await teacher.goto(`/teller-desk/handover?unit=${unit}`);
    await press(teacher, "cash_hand_over");
    await expect(
      teacher.getByRole("status").filter({ hasText: msg("handover_pending") }),
    ).toBeVisible();

    // The blind count matches the corrected amount.
    const treasurer = await as("treasurer", "/savings/handovers");
    await treasurer.getByRole("textbox", { name: msg("handover_amount") }).fill(String(right));
    await press(treasurer, "handover_compare");
    await expect(treasurer.getByText(msg("handover_match"))).toBeVisible();

    await Promise.all([teacher, principal, treasurer].map((page) => page.context().close()));
  });
}
