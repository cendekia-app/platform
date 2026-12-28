import { readFileSync } from "node:fs";

import { expect, type Page, test } from "@playwright/test";

import { asRole, school } from "./stack";

const loadLocale = (file: string) =>
  JSON.parse(
    readFileSync(
      new URL(`../../../../../packages/i18n/src/locales/id/${file}`, import.meta.url),
      "utf8",
    ),
  ) as Record<string, string>;

const messages: Record<string, string> = {
  ...loadLocale("common.json"),
  ...loadLocale("errors.json"),
  ...loadLocale("nav.json"),
  ...loadLocale("finance.json"),
};

function msg(key: string): string {
  const value = messages[key];
  if (!value) throw new Error(`Missing message key: ${key}`);
  return value;
}

for (const [index, width] of [360, 1280].entries()) {
  test(`handover blind count, dispute recount, day close and 404 gates at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const { units, students } = school();
    const unit = units[0];
    const student = students["4A"]?.[index + 2];
    if (!student) throw new Error("4A has no student at index " + String(index + 2));

    const shotsDir = process.env.CDK_LIVE_SHOTS;
    const shot = (page: Page, name: string) =>
      shotsDir
        ? page.screenshot({ path: `${shotsDir}/${width}-${name}.png`, animations: "disabled" })
        : Promise.resolve();

    const amount = index === 0 ? 15_000 : 25_000;
    const wrongAmount = amount - 5_000;

    // 1. Account button shows real staff name; unauthorized role sees 404 on /savings/tasks.
    const teller = await asRole(browser, "teller", { width });
    teller.setDefaultTimeout(15_000);
    await teller.goto("/savings/tasks?unit=" + unit);
    await expect(teller.getByRole("heading", { level: 1, name: msg("not_found") })).toBeVisible();
    await shot(teller, "cash-01-tasks-404");

    // 2. Teacher records a class deposit and hands cash over via custody screen.
    const teacher = await asRole(browser, "homeroom_teacher", { width });
    teacher.setDefaultTimeout(15_000);
    await teacher.goto("/finance/savings?unit=" + unit);
    await teacher.getByRole("textbox", { name: student.name }).fill(String(amount));
    await teacher.getByRole("button", { name: "Simpan setoran" }).click();
    await teacher.getByRole("button", { name: "Konfirmasi setoran" }).click();
    await expect(teacher.getByRole("region", { name: "Struk setoran terakhir" })).toContainText(
      student.name,
    );

    await teacher.goto("/teller-desk/handover?unit=" + unit);
    await teacher.getByRole("button", { name: msg("cash_hand_over") }).click();
    await expect(
      teacher.getByRole("status").filter({ hasText: msg("handover_pending") }),
    ).toBeVisible();
    await shot(teacher, "cash-02-teacher-handover");

    // 3. Treasurer sees real name in account menu (desktop sidebar), blind counts -> dispute -> recount -> match.
    const treasurer = await asRole(browser, "treasurer", { width });
    treasurer.setDefaultTimeout(15_000);
    await treasurer.goto("/savings/handovers?unit=" + unit);
    if (width >= 1024) {
      await expect(treasurer.getByText("Budi Bendahara").first()).toBeVisible();
    }
    const counted = treasurer.getByRole("textbox", { name: msg("handover_amount") });
    await expect(counted).toBeVisible();
    await shot(treasurer, "cash-03-handover-blind");

    // Deliberate mismatch to exercise dispute (withheld amount says awaiting count, never Rp 0) + recount.
    await counted.fill(String(wrongAmount));
    await treasurer.getByRole("button", { name: msg("handover_compare") }).click();
    await expect(treasurer.getByText(msg("handover_difference"))).toBeVisible();
    await expect(treasurer.getByText(msg("savings_movement_pending"))).toBeVisible();
    await expect(treasurer.getByRole("main")).not.toContainText(/Rp\s*0\b/);
    await shot(treasurer, "cash-04-handover-dispute");

    // Recount hides the dispute summary until submitted.
    await treasurer.getByRole("button", { name: msg("closing_count_recount") }).click();
    await expect(treasurer.getByText(msg("savings_movement_pending"))).toHaveCount(0);
    const recountInput = treasurer.getByRole("textbox", { name: msg("handover_amount") });
    await recountInput.fill(String(amount));
    await treasurer.getByRole("button", { name: msg("closing_count_recount") }).click();
    await expect(treasurer.getByText(msg("handover_match"))).toBeVisible();
    await shot(treasurer, "cash-05-handover-matched");

    // 4. Custody & tasks screens render cleanly for treasurer.
    await treasurer.goto("/savings/custody?unit=" + unit);
    await expect(treasurer.getByRole("heading", { name: msg("cash_title") })).toBeVisible();
    // Each drawer carries its holder's name, never what it holds.
    await expect(treasurer.getByText("Wati Wali Kelas").last()).toBeVisible();
    await shot(treasurer, "cash-06-custody");

    // Contributions share the safe with savings, so the close below counts them too.
    if (index === 0) await contribute(teller, treasurer, unit, 50_000);

    // 5. Day close blind count -> recount -> (lock on final 1280 px pass so 360 px does not lock today early).
    await treasurer.goto("/savings/closing?unit=" + unit);
    await expect(treasurer.getByRole("heading", { name: msg("nav_day_close") })).toBeVisible();
    if (index === 0) {
      const tenThousand = treasurer.getByRole("spinbutton", { name: /Rp\s*10\.000/ }).first();
      await tenThousand.fill("10");
      await shot(treasurer, "cash-07-closing-pecahan");
      const contributions = treasurer.getByRole("textbox", { name: "Sumbangan" });
      await contributions.fill("40000");
      await shot(treasurer, "cash-07-closing-blind");
      await treasurer.getByRole("button", { name: msg("closing_count_save") }).click();
      // First blind count withholds expected figures until recount (never Rp 0).
      await expect(treasurer.getByText(msg("closing_recon_withheld"))).toBeVisible();
      await shot(treasurer, "cash-08-closing-withheld");
      await treasurer.getByRole("button", { name: msg("closing_count_recount") }).click();
      await expect(treasurer.getByText(msg("closing_recon_title"))).toHaveCount(0);
      await treasurer
        .getByRole("spinbutton", { name: /Rp\s*10\.000/ })
        .first()
        .fill("10");
      await contributions.fill("40000");
      await treasurer.getByRole("button", { name: msg("closing_count_recount") }).click();
      const stream = treasurer.getByRole("region", { name: "Sumbangan" });
      await expect(stream).toContainText(/Rp\s*50\.000/);
      await expect(stream).toContainText(msg("closing_stream_unposted"));
      await shot(treasurer, "cash-08-closing-recon");
    } else {
      await expect(treasurer.getByText(msg("closing_recon_expected")).first()).toBeVisible();
      // A new handover arrived after the 360 px count, so recount before locking.
      await treasurer.getByRole("button", { name: msg("closing_count_recount") }).click();
      await treasurer
        .getByRole("spinbutton", { name: /Rp\s*10\.000/ })
        .first()
        .fill("37");
      await treasurer.getByRole("textbox", { name: "Sumbangan" }).fill("50000");
      await treasurer.getByRole("button", { name: msg("closing_count_recount") }).click();
      await expect(treasurer.getByText(msg("closing_recon_expected")).first()).toBeVisible();
      await shot(treasurer, "cash-08-closing-recon");
      const note = treasurer.getByRole("textbox", { name: msg("closing_review_note") });
      await note.fill("Catatan tutup kas uji coba harian");
      await treasurer.getByRole("button", { name: msg("closing_finish_lock") }).click();
      await expect(treasurer.getByText(msg("closing_locked_chip")).first()).toBeVisible();
      await shot(treasurer, "cash-09-closing-locked");
    }

    // 6. Policies & /tasks screenshots at 360/1280 for visual verification of Step 1 fixes.
    const principal = await asRole(browser, "principal", { width });
    principal.setDefaultTimeout(15_000);
    await principal.goto("/configuration/policies?unit=" + unit);
    await expect(principal.getByRole("heading", { level: 1 }).first()).toBeVisible();
    await shot(principal, "step1-policies");

    await treasurer.goto("/tasks?unit=" + unit);
    await expect(treasurer.getByRole("heading", { level: 1 }).first()).toBeVisible();
    await shot(treasurer, "step1-tasks");

    await Promise.all([
      teller.context().close(),
      teacher.context().close(),
      treasurer.context().close(),
      principal.context().close(),
    ]);
  });
}

/** The teller takes a contribution and the treasurer counts it into the safe. */
async function contribute(teller: Page, treasurer: Page, unit: string, amount: number) {
  const send = async (page: Page, path: string, data: object, version?: number) => {
    const res = await page.request.post("/api/v1/finance" + path, {
      headers: {
        "X-Unit-ID": unit,
        "Idempotency-Key": crypto.randomUUID(),
        ...(version ? { "If-Match": `"${version}"` } : {}),
      },
      data,
    });
    expect(res.ok(), `${path}: ${await res.text()}`).toBe(true);
    return (await res.json()) as { id: string; version: number };
  };
  const receivedOn = new Date().toLocaleDateString("sv-SE", { timeZone: "Asia/Jakarta" });
  await send(teller, "/fee-contributions", { amount, channel: "cash", receivedOn });
  const handover = await send(teller, "/fee-handovers", { stream: "contributions" });
  await send(
    treasurer,
    `/fee-handovers/${handover.id}/count`,
    { countedAmount: amount },
    handover.version,
  );
}
