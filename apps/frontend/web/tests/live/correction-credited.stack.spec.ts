import { expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const rupiah = (value: number) =>
  new RegExp(`Rp\\s?${value.toLocaleString("id-ID").replaceAll(".", "\\.")}`);

type Movement = { kind: string; amount: number; balanceAfter: number };

const shot = async (page: Page, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.screenshot({
    path: `${dir}/${page.viewportSize()?.width}-koreksi-saldo-${name}.png`,
    animations: "disabled",
  });
};

// Each width corrects the deposit of another pupil, so the two runs do not share a balance.
for (const [width, row, wrong, right] of [
  [360, 0, 73_000, 37_000],
  [1280, 1, 84_000, 48_000],
] as const) {
  test(`a deposit already in the balance is corrected beside the original, at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const { units, students } = school();
    const unit = units[0];
    const headers = { "X-Unit-ID": unit };
    const student = students["4A"]?.[row];
    if (!student) throw new Error(`4A has no pupil at index ${row}`);
    const as = async (role: Role, path: string) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15_000);
      await page.goto(`${path}?unit=${unit}`);
      return page;
    };

    // The teacher records too much, and the treasurer counts it into the balance.
    const teacher = await as("homeroom_teacher", "/finance/savings");
    const treasurer = await as("treasurer", "/savings/handovers");
    const movements = async () => {
      const answer = await treasurer.request.get(
        `/api/v1/finance/savings/accounts/${student.accountId}/movements?limit=50`,
        { headers },
      );
      expect(answer.status()).toBe(200);
      return ((await answer.json()) as { items: Movement[] }).items;
    };
    const balance = async () => {
      const answer = await treasurer.request.get(
        `/api/v1/finance/savings/accounts/${student.accountId}`,
        { headers },
      );
      expect(answer.status()).toBe(200);
      return ((await answer.json()) as { balance: number }).balance;
    };
    const before = await balance();
    await teacher.getByRole("textbox", { name: student.name }).fill(String(wrong));
    await teacher.getByRole("button", { name: "Simpan setoran" }).click();
    await teacher.getByRole("button", { name: "Konfirmasi setoran" }).click();
    await expect(teacher.getByRole("region", { name: "Struk setoran terakhir" })).toContainText(
      rupiah(wrong),
    );
    await teacher.goto(`/teller-desk/handover?unit=${unit}`);
    await teacher.getByRole("button", { name: "Serahkan kas" }).click();
    await expect(teacher.getByRole("status").filter({ hasText: "Perlu dihitung" })).toBeVisible();
    await treasurer.reload();
    await treasurer.getByRole("textbox", { name: "Jumlah uang yang dihitung" }).fill(String(wrong));
    await treasurer.getByRole("button", { name: "Cocokkan" }).click();
    await expect(treasurer.getByText("Cocok dengan catatan wali kelas.")).toBeVisible();
    await expect.poll(balance).toBe(before + wrong);

    const ask = async (reason: string) => {
      await teacher.goto(`/class-savings/history?unit=${unit}`);
      await teacher.getByRole("button", { name: rupiah(wrong) }).click();
      await expect(teacher.getByRole("dialog").getByText("Masuk saldo")).toBeVisible();
      await teacher.getByRole("button", { name: `Koreksi setoran ${student.name}` }).click();
      await teacher.getByRole("textbox", { name: "Jumlah yang benar" }).fill(String(right));
      await teacher.getByRole("textbox", { name: "Alasan" }).fill(reason);
      await shot(teacher, "ajukan");
      const sent = teacher.waitForResponse(
        (answer) =>
          answer.url().endsWith("/savings/corrections") && answer.request().method() === "POST",
      );
      await teacher.getByRole("button", { name: "Kirim ke kepala sekolah" }).click();
      return (await (await sent).json()) as { id: string; version: number };
    };

    // Whoever asks cannot decide, and a refusal leaves the balance as it was.
    const refused = await ask("Salah ketik.");
    const own = await teacher.request.post(
      `/api/v1/finance/savings/corrections/${refused.id}/approve`,
      {
        headers: {
          ...headers,
          "If-Match": `"${refused.version}"`,
          "Idempotency-Key": crypto.randomUUID(),
        },
      },
    );
    expect(own.status()).toBe(403);
    const principal = await as("principal", "/approvals");
    await principal.getByRole("button", { name: new RegExp(student.name) }).click();
    await principal.getByRole("button", { name: "Tolak", exact: true }).click();
    await principal
      .getByRole("textbox", { name: "Alasan menolak" })
      .fill("Lampirkan jumlah uang yang dihitung.");
    await shot(principal, "tolak");
    await principal
      .getByRole("button", { name: /^Kirim|^Tolak/ })
      .last()
      .click();
    await expect(principal.getByRole("button", { name: new RegExp(student.name) })).toHaveCount(0);
    expect(await balance()).toBe(before + wrong);

    // Approved, the wrong deposit stays readable beside the difference.
    await ask("Uang yang dihitung lebih sedikit dari yang diketik.");
    await principal.goto(`/approvals?unit=${unit}`);
    await principal.getByRole("button", { name: new RegExp(student.name) }).click();
    await principal.getByRole("button", { name: "Setujui", exact: true }).click();
    await expect(principal.getByRole("button", { name: new RegExp(student.name) })).toHaveCount(0);
    await expect.poll(balance).toBe(before + right);
    const amounts = (await movements()).map(({ kind, amount }) => ({ kind, amount }));
    expect(amounts).toEqual(
      expect.arrayContaining([
        { kind: "deposit", amount: wrong },
        { kind: "correction_replacement", amount: right - wrong },
      ]),
    );

    await treasurer.goto(`/savings/accounts?unit=${unit}`);
    await treasurer.getByRole("button", { name: new RegExp(student.name) }).click();
    const sheet = treasurer.getByRole("dialog");
    await expect(sheet.getByText(rupiah(wrong)).first()).toBeVisible();
    await expect(sheet.getByText(rupiah(wrong - right)).first()).toBeVisible();
    await shot(treasurer, "riwayat");

    // The teacher's own list shows what the deposit is worth now, with the first amount struck through.
    await teacher.goto(`/class-savings/history?unit=${unit}`);
    const entry = teacher.getByRole("button", { name: rupiah(wrong) });
    await expect(entry).toContainText(rupiah(right));
    await entry.click();
    await expect(teacher.getByRole("dialog").getByText(rupiah(right)).first()).toBeVisible();
    await shot(teacher, "nilai-sekarang");

    await Promise.all([teacher, treasurer, principal].map((page) => page.context().close()));
  });
}
