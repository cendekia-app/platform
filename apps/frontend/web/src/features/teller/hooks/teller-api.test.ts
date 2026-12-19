import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { tellerApi } from "./teller-api";

const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";

const problem = (status: number, type: string, title: string) =>
  HttpResponse.json(
    { status, type: `https://cendekia.app/problems/${type}`, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

const suggestion = (id: string, name: string) => ({
  accountId: id,
  accountStatus: "active",
  basis: "none",
  depositedTodayAmount: 0,
  studentId: `s-${id}`,
  studentName: name,
});

describe("tellerApi.listStudents", () => {
  it("reads every page of suggestions", async () => {
    server.use(
      http.get("*/savings/deposit-suggestions", ({ request }) => {
        const first = !new URL(request.url).searchParams.get("cursor");
        return HttpResponse.json({
          items: [first ? suggestion("a1", "Aisyah") : suggestion("a2", "Budi")],
          postedOn: "2026-12-20",
          ...(first && { nextCursor: "next" }),
        });
      }),
    );
    const rows = await tellerApi.listStudents("unit-1");
    expect(rows?.map((r) => r.studentName)).toEqual(["Aisyah", "Budi"]);
  });

  it("answers null on 501 and rejects with the refusal on 403", async () => {
    server.use(
      http.get("*/savings/deposit-suggestions", () =>
        problem(501, "not-implemented", "Fitur ini belum tersedia"),
      ),
    );
    await expect(tellerApi.listStudents(null)).resolves.toBeNull();
    server.use(
      http.get("*/savings/deposit-suggestions", () =>
        problem(403, "forbidden", "Anda tidak punya akses"),
      ),
    );
    await expect(tellerApi.listStudents(null)).rejects.toMatchObject({ status: 403 });
  });
});

const CARD = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a77";
const CODE = "ABCDEFGHIJKLMNOPQRSTUVWXYZ".slice(0, 26).replace(/[01 89]/g, "A");
const KEY = /^[A-Za-z0-9_-]{1,64}$/;

describe("tellerApi.scanCard", () => {
  it("asks the account list for the card code and answers with the account and the card's UUID", async () => {
    const seen: (string | null)[] = [];
    server.use(
      http.get("*/savings/accounts", ({ request }) => {
        seen.push(new URL(request.url).searchParams.get("cardCode"));
        return HttpResponse.json({
          items: [
            {
              id: ACCOUNT,
              studentId: "s1",
              studentName: "Aisyah",
              balance: 0,
              card: { id: CARD, status: "blocked", version: 2 },
            },
          ],
        });
      }),
    );
    const scan = await tellerApi.scanCard(CODE, "unit-1");
    expect(seen).toEqual([CODE]);
    expect(scan).toMatchObject({
      accountId: ACCOUNT,
      studentName: "Aisyah",
      cardId: CARD,
      blocked: true,
    });
  });

  it("answers null for a card nobody holds", async () => {
    server.use(http.get("*/savings/accounts", () => HttpResponse.json({ items: [] })));
    await expect(tellerApi.scanCard(CODE, null)).resolves.toBeNull();
  });
});

describe("tellerApi.deposit", () => {
  const recorded = { id: "d1", count: 1, total: 15_000, lines: [{ receiptNumber: "RC-9" }] };

  it("sends the Idempotency-Key and the card's UUID as cardId, and answers with the receipt", async () => {
    const seen: { key: string | null; body: unknown }[] = [];
    server.use(
      http.post("*/savings/deposits/teller", async ({ request }) => {
        seen.push({ key: request.headers.get("Idempotency-Key"), body: await request.json() });
        return HttpResponse.json(recorded, { status: 201 });
      }),
    );
    const res = await tellerApi.deposit(
      { accountId: ACCOUNT, amount: 15_000, cardId: CARD },
      "key-1",
      "unit-1",
    );
    expect(res.total).toBe(15_000);
    expect(seen[0]?.key).toMatch(KEY);
    expect(seen[0]?.key).toBe("key-1");
    expect(seen[0]?.body).toEqual({ accountId: ACCOUNT, amount: 15_000, cardId: CARD });
    expect(CARD).toMatch(/^[0-9a-f-]{36}$/);
  });

  it("leaves cardId out when no card was scanned", async () => {
    const seen: unknown[] = [];
    server.use(
      http.post("*/savings/deposits/teller", async ({ request }) => {
        seen.push(await request.json());
        return HttpResponse.json(recorded, { status: 201 });
      }),
    );
    await tellerApi.deposit({ accountId: ACCOUNT, amount: 5_000 }, "key-2", null);
    expect(seen).toEqual([{ accountId: ACCOUNT, amount: 5_000 }]);
  });

  it("rejects with the problem on a blocked card (409) and an invalid deposit (422)", async () => {
    server.use(
      http.post("*/savings/deposits/teller", () =>
        problem(409, "card-blocked", "Kartu diblokir. Saldo tetap aman."),
      ),
    );
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, "k", null),
    ).rejects.toMatchObject({ status: 409 });
    server.use(
      http.post("*/savings/deposits/teller", () =>
        problem(422, "account-closed", "Rekening sudah ditutup"),
      ),
    );
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, "k", null),
    ).rejects.toMatchObject({ status: 422 });
  });

  it("rejects with the refusal on 501 and 403", async () => {
    server.use(http.post("*/savings/deposits/teller", () => problem(501, "not-implemented", "x")));
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, "k", null),
    ).rejects.toMatchObject({ status: 501 });
    server.use(http.post("*/savings/deposits/teller", () => problem(403, "forbidden", "x")));
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, "k", null),
    ).rejects.toMatchObject({ status: 403 });
  });
});
