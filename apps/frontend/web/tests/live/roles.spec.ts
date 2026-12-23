import { randomUUID } from "node:crypto";

import { expect, test } from "@playwright/test";

const api = process.env.LIVE_API;
const unit = process.env.LIVE_UNIT ?? "";
const teacher = process.env.LIVE_TEACHER ?? "";
const teller = process.env.LIVE_TELLER ?? "";
const treasurer = process.env.LIVE_TREASURER ?? "";
const cash = process.env.LIVE_CASH;
const desk = process.env.LIVE_ACCOUNT;
const group = process.env.LIVE_CLASS;
if (!cash || !api || !unit || !teacher || !teller || !treasurer || !desk || !group)
  throw new Error("Missing TestSavingsRoles fixture");
const savings = api + "/api/v1/finance/savings";

test("homeroom and teller deposits remain pending until the treasurer counts", async ({
  page,
  request,
}) => {
  const headers = (subject: string) => ({ "X-Test-Subject": subject, "X-Unit-ID": unit });
  // The browser's date must match the server fixture's clock (tests/integration/finance_journeys_test.go).
  await page.clock.setFixedTime(new Date("2027-02-12T03:00:00Z"));
  await page.setExtraHTTPHeaders({ "X-Test-Subject": teacher });
  await page.goto(api + "/finance/savings?unit=" + unit);
  // The class list is preloaded; row 1 is the first student by name, not the teller's "desk" one.
  await page.getByRole("textbox", { name: /, baris 1$/ }).fill("10000");
  const submitted = page.waitForResponse(
    (res) => res.url() === savings + "/deposits/collective" && res.request().method() === "POST",
  );
  await page.getByRole("button", { name: "Simpan setoran" }).click();
  await page.getByRole("button", { name: "Konfirmasi setoran" }).click();
  const deposit = await submitted;
  expect(deposit.status()).toBe(201);
  const { id, lines } = await deposit.json();
  expect(lines[0]).toMatchObject({ status: "pending", amount: 10000 });
  expect(lines[0].receiptNumber).toBeTruthy();
  const issued = await request.post(savings + "/accounts/" + desk + "/cards", {
    headers: { ...headers(treasurer), "Idempotency-Key": randomUUID() },
  });
  expect(issued.status()).toBe(201);
  const { id: cardId } = await issued.json();
  expect(cardId).toBeTruthy();
  const result = await request.post(savings + "/deposits/teller", {
    headers: { ...headers(teller), "Idempotency-Key": randomUUID() },
    data: { accountId: desk, cardId, amount: 7000 },
  });
  expect(result.status()).toBe(201);
  const tellerLine = (await result.json()).lines[0];
  expect(tellerLine.status).toBe("pending");
  const printed = page.waitForResponse(
    (res) => res.url() === savings + "/deposits/" + id + "/receipts",
  );
  await page.getByRole("button", { name: "Cetak atau bagikan struk" }).click();
  const receipt = await printed;
  expect(receipt.status()).toBe(200);
  expect(receipt.headers()["content-type"]).toContain("application/pdf");
  const read = (path: string, subject = treasurer) =>
    request.get(savings + path, { headers: headers(subject) });
  async function checkBalances(pendingAmount: number) {
    await Promise.all(
      [teacher, teller, treasurer].map(async (subject) => {
        const balance = await request.get(savings + "/accounts/" + desk, {
          headers: headers(subject),
        });
        expect.soft(balance.status()).toBe(200);
        expect.soft(await balance.json()).toMatchObject({ balance: 0, pendingAmount });
      }),
    );
  }
  await checkBalances(7000);
  const submittedCash = await request.post(savings + "/handovers", {
    headers: { ...headers(teller), "Idempotency-Key": randomUUID() },
    data: { custodyAccountId: cash },
  });
  expect(submittedCash.status()).toBe(201);
  expect.soft((await read("/handovers")).status()).toBe(200);
  expect.soft((await read("/business-day")).status()).toBe(200);
  expect.soft((await read("/day-closes")).status()).toBe(200);
  expect.soft((await read("/tasks", teacher)).status()).toBe(403);
  expect.soft((await read("/tasks")).status()).toBe(200);
  expect.soft((await read("/custody-accounts")).status()).toBe(200);
  const bank = await request.post(savings + "/bank-accounts", {
    headers: { ...headers(treasurer), "Idempotency-Key": randomUUID() },
    data: { label: "Sekolah", bankName: "Bank Contoh", accountNumberLast4: "0001" },
  });
  expect.soft(bank.status()).toBe(403);
  await checkBalances(0);
  const handover = await submittedCash.json();
  const listed = await read("/handovers");
  const open = (await listed.json()).items[0];
  expect(open).toMatchObject({ id: handover.id, holderName: expect.any(String) });
  expect(open.holderName).toBeTruthy();
  expect(open.expectedAmount).toBeUndefined();
  expect(open.correctionLines).toBeUndefined();
  const counted = await request.post(savings + "/handovers/" + handover.id + "/count", {
    headers: {
      ...headers(treasurer),
      "Idempotency-Key": randomUUID(),
      "If-Match": '"' + handover.version + '"',
    },
    data: { countedAmount: 6000 },
  });
  expect(counted.status()).toBe(200);
  expect(await counted.json()).toMatchObject({ status: "disputed" });
  await checkBalances(7000);
  const own = await read("/handovers", teller);
  expect((await own.json()).items[0].correctionLines).toEqual([
    {
      depositLineId: tellerLine.depositLineId,
      receiptNumber: tellerLine.receiptNumber,
      amount: 7000,
    },
  ]);
  expect((await (await read("/handovers")).json()).items[0].correctionLines).toBeUndefined();
  const denied = await request.get(savings + "/reports/unit?from=2027-02-01&to=2027-02-12", {
    headers: headers(teller),
  });
  expect.soft(denied.status()).toBe(403);
  await Promise.all(
    (
      [
        [teacher, "class-groups/" + group],
        [treasurer, "unit"],
      ] as const
    ).map(async ([subject, path]) => {
      const report = await request.get(
        savings + "/reports/" + path + "?from=2027-02-01&to=2027-02-12",
        { headers: headers(subject) },
      );
      expect.soft(report.status()).toBe(200);
    }),
  );
});
