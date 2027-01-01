import { expect, type Page, test } from "@playwright/test";

import { enrolForPosting } from "./posting-day";
import { asRole, type Role, school } from "./stack";

test.beforeAll(async ({ browser }) => enrolForPosting(browser, { "4B": [1, 2] }));

// Runs last: it locks the PIN of two guardians and closes a colleague's account for a moment.
for (const [index, width] of [360, 1280].entries()) {
  const shot = async (page: Page, name: string) => {
    const dir = process.env.CDK_LIVE_SHOTS;
    if (!dir) return;
    await page.screenshot({ path: `${dir}/${width}-tolak-${name}.png`, animations: "disabled" });
  };

  test(`no money leaves when a withdrawal is refused, cancelled or its PIN is locked at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(180_000);
    const { units, students, guardianPin } = school();
    const unit = units[0];
    const student = students["4B"]?.[index + 1];
    if (!student) throw new Error(`4B has no pupil at index ${index + 1}`);
    const named = new RegExp(student.name);
    const as = async (role: Role) => {
      const page = await asRole(browser, role, { width });
      page.setDefaultTimeout(15_000);
      return page;
    };
    const [treasurer, teller] = [await as("treasurer"), await as("teller")];
    const balance = async () => {
      const answer = await treasurer.request.get(
        `/api/v1/finance/savings/accounts/${student.accountId}`,
        { headers: { "X-Unit-ID": unit } },
      );
      expect(answer.status()).toBe(200);
      return ((await answer.json()) as { balance: number }).balance;
    };
    const record = async (amount: number) => {
      await treasurer.goto(`/savings/withdrawals?unit=${unit}`);
      await treasurer
        .getByRole("button", { name: "Catat penarikan" })
        .filter({ visible: true })
        .click();
      await treasurer.getByLabel("Cari murid (nama atau kelas)").fill(student.name);
      await treasurer.getByRole("button", { name: named }).click();
      await treasurer.getByRole("textbox", { name: "Jumlah" }).fill(String(amount));
      await treasurer.getByRole("button", { name: "Simpan permintaan" }).click();
      await expect(treasurer.getByRole("button", { name: "Buka permintaan" })).toBeVisible();
    };
    const openAtDesk = async () => {
      await teller.goto(`/savings/withdrawals?unit=${unit}`);
      await teller.getByRole("button", { name: named }).click();
      await teller.getByRole("button", { name: "PIN wali di meja" }).click();
    };
    const type = async (digits: string) => {
      for (const digit of digits)
        await teller.getByRole("button", { name: digit, exact: true }).click();
    };
    const before = await balance();

    // The guardian says no, and proves with the PIN that it is them.
    await record(6_000);
    await openAtDesk();
    await teller.getByRole("button", { name: "Wali menolak" }).click();
    await type(guardianPin);
    await expect(
      teller.getByText("Tidak ada uang keluar. Catat penarikan baru bila diperlukan."),
    ).toBeVisible();
    await expect(teller.getByRole("button", { name: "Cetak kuitansi" })).toHaveCount(0);
    await shot(teller, "1-ditolak-wali");
    expect(await balance()).toBe(before);

    // Whoever recorded it takes it back, with a reason.
    await record(7_000);
    await treasurer.getByRole("button", { name: "Buka permintaan" }).click();
    await treasurer.getByRole("button", { name: "Batalkan", exact: true }).click();
    const reason = treasurer.getByRole("textbox", { name: /^Alasan pembatalan/ });
    await reason.fill("Salah");
    await treasurer.getByRole("button", { name: "Batalkan penarikan ini" }).click();
    await expect(treasurer.getByText("Tulis alasan minimal 10 huruf.")).toBeVisible();
    await reason.fill("Wali tidak jadi datang hari ini.");
    await treasurer.getByRole("button", { name: "Batalkan penarikan ini" }).click();
    await expect(treasurer.getByText("Dibatalkan").first()).toBeVisible();
    await shot(treasurer, "2-dibatalkan");
    expect(await balance()).toBe(before);

    // Wrong PINs lock the guardian's PIN. From then on the right one is refused too.
    await record(8_000);
    await openAtDesk();
    await teller.getByRole("button", { name: "Serahkan ke wali" }).click();
    const locked = teller.getByRole("heading", { name: "PIN terkunci", exact: true });
    const left = teller.getByText(/^PIN salah\. Sisa percobaan: \d+\.$/);
    const said = async () => {
      if (await locked.isVisible()) return "locked";
      return (await left.isVisible()) ? left.innerText() : "";
    };
    let last = "";
    let tries = 0;
    while (last !== "locked") {
      tries += 1;
      expect(tries).toBeLessThan(10);
      await type("000000");
      const earlier = last;
      await expect.poll(async () => ["", earlier].includes(await said())).toBe(false);
      last = await said();
    }
    expect(tries).toBeGreaterThan(1);
    await shot(teller, "3-pin-terkunci");
    await teller.getByRole("button", { name: "Tutup", exact: true }).last().click();
    await openAtDesk();
    await teller.getByRole("button", { name: "Serahkan ke wali" }).click();
    await type(guardianPin);
    await expect(locked).toBeVisible();
    expect(await balance()).toBe(before);

    await Promise.all([treasurer, teller].map((page) => page.context().close()));
  });

  test(`Cendekia reads a school only while the principal allows it at ${width} px`, async ({
    browser,
  }) => {
    test.setTimeout(120_000);
    const unit = school().units[0];
    const principal = await asRole(browser, "principal", { width });
    const support = await asRole(browser, "console", { width });
    const headers = { "X-Unit-ID": unit };
    const pupils = async () =>
      (await support.request.get("/api/v1/people/students?limit=1", { headers })).status();
    const write = async () =>
      (
        await support.request.post("/api/v1/people/students", {
          headers: { ...headers, "Idempotency-Key": crypto.randomUUID() },
          data: {
            fullName: "Murid Contoh Bantuan",
            nis: "990001",
            gender: "female",
            birthDate: "2016-03-04",
            admission: { kind: "new" },
          },
        })
      ).status();
    expect(await pupils()).toBe(403);

    await principal.goto(`/access/support?unit=${unit}`);
    await expect(
      principal.getByText("Saat ini tim Cendekia tidak punya akses ke lembaga ini."),
    ).toBeVisible();
    await principal.getByRole("button", { name: "Beri akses" }).click();
    await expect(principal.getByText(/^Tulis alasan paling sedikit/)).toBeVisible();
    await principal
      .getByRole("textbox", { name: "Alasan" })
      .fill("Memeriksa daftar murid yang tidak muncul.");
    await principal.getByRole("button", { name: "Beri akses" }).click();
    await expect(principal.getByText("Akses sedang berlaku")).toBeVisible();
    await shot(principal, "4-akses-bantuan");
    // Reading works, changing does not, and money stays closed.
    expect(await pupils()).toBe(200);
    expect(await write()).toBe(403);
    expect(
      (await support.request.get("/api/v1/finance/savings/withdrawals", { headers })).status(),
    ).toBe(403);

    await principal.getByRole("button", { name: "Cabut" }).click();
    await principal.getByRole("alertdialog").getByRole("button", { name: "Cabut" }).click();
    await expect(
      principal.getByText("Saat ini tim Cendekia tidak punya akses ke lembaga ini."),
    ).toBeVisible();
    expect(await pupils()).toBe(403);
    await Promise.all([principal, support].map((page) => page.context().close()));
  });

  // The card that does this on /access/users needs Clerk; staff-accounts.spec.ts covers it. Here the server is what counts.
  test(`a colleague whose account is closed reads nothing until it opens again at ${width} px`, async ({
    browser,
  }) => {
    // A session is read again after at most a minute, once for closing and once for opening.
    test.setTimeout(240_000);
    const { units, accounts } = school();
    const headers = { "X-Unit-ID": units[0] };
    const operator = await asRole(browser, "operator", { width });
    const colleague = await asRole(browser, "librarian", { width });
    const read = () => colleague.request.get("/api/v1/org/unit", { headers });
    const change = async (id: string, action: "deactivate" | "reactivate") => {
      const answer = await operator.request.get("/api/v1/auth/accounts?limit=100", { headers });
      const { items } = (await answer.json()) as { items: { id: string; version: number }[] };
      const { version } = items.find((account) => account.id === id) ?? { version: 0 };
      return operator.request.post(`/api/v1/auth/accounts/${id}/${action}`, {
        headers: {
          ...headers,
          "If-Match": `"${version}"`,
          "Idempotency-Key": crypto.randomUUID(),
        },
      });
    };
    expect((await read()).status()).toBe(200);
    // Nobody closes their own account.
    expect((await change(accounts.operator, "deactivate")).ok()).toBe(false);

    expect((await change(accounts.librarian, "deactivate")).ok()).toBe(true);
    await expect.poll(async () => (await read()).status(), { timeout: 90_000 }).not.toBe(200);
    expect(await (await read()).text()).toContain("account-deactivated");
    expect((await change(accounts.librarian, "reactivate")).ok()).toBe(true);
    await expect.poll(async () => (await read()).status(), { timeout: 90_000 }).toBe(200);
    await Promise.all([operator, colleague].map((page) => page.context().close()));
  });
}
