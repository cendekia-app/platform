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

const CLASS = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";

const suggestion = (id: string, name: string) => ({
  accountId: id,
  accountStatus: "active",
  basis: "none",
  depositedTodayAmount: 0,
  studentId: `s-${id}`,
  studentName: name,
});

/** The suggestions endpoint as the backend has it: exactly one of classGroupId and accountId, else 422. */
const suggestions = (
  answer: (q: URLSearchParams) => Record<string, unknown>,
  seen: URLSearchParams[] = [],
) =>
  http.get("*/savings/deposit-suggestions", ({ request }) => {
    const q = new URL(request.url).searchParams;
    seen.push(q);
    if (!q.get("classGroupId") === !q.get("accountId"))
      return problem(422, "class-group-required", "Pilih kelas terlebih dahulu");
    return HttpResponse.json(answer(q));
  });

describe("tellerApi.students", () => {
  const account = (id: string, name: string) => ({
    id,
    studentId: `s-${id}`,
    studentName: name,
    classGroupId: CLASS,
    status: "active",
    balance: 50_000,
  });

  it("reads every page of the unit's accounts and names each class", async () => {
    server.use(
      http.get("*/savings/accounts", ({ request }) => {
        expect(request.headers.get("X-Unit-ID")).toBe("unit-1");
        return new URL(request.url).searchParams.get("cursor")
          ? HttpResponse.json({ items: [account("a2", "Budi")] })
          : HttpResponse.json({
              items: [{ ...account("a1", "Aisyah"), pendingAmount: 0 }],
              nextCursor: "next",
            });
      }),
      http.get("*/class-groups", () => HttpResponse.json({ items: [{ id: CLASS, name: "4A" }] })),
    );
    const rows = await tellerApi.students("unit-1");
    expect(rows.map((r) => [r.studentName, r.className])).toEqual([
      ["Aisyah", "4A"],
      ["Budi", "4A"],
    ]);
    // Zero is a fact; an absent amount is withheld and stays absent.
    expect(rows[0]).toHaveProperty("pendingAmount", 0);
    expect(rows[1]).not.toHaveProperty("pendingAmount");
  });

  it("still lists students when the roster is refused, and rejects when the accounts are", async () => {
    const refused = () => problem(403, "forbidden", "Anda tidak punya akses");
    server.use(
      http.get("*/savings/accounts", () => HttpResponse.json({ items: [account("a1", "Aisyah")] })),
      http.get("*/class-groups", refused),
    );
    await expect(tellerApi.students("unit-1")).resolves.toMatchObject([{ className: null }]);
    server.use(http.get("*/savings/accounts", refused));
    await expect(tellerApi.students("unit-1")).rejects.toMatchObject({ status: 403 });
  });
});

const CARD = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a77";
const CODE = "ABCDEFGHIJKLMNOPQRSTUVWXYZ".slice(0, 26).replace(/[01 89]/g, "A");
const KEY = /^[A-Za-z0-9_-]{1,64}$/;

describe("tellerApi.scanCard", () => {
  it("posts the code only in the body and answers with the account and the card's UUID", async () => {
    const seen: (string | null)[] = [];
    server.use(
      http.post("*/savings/cards/lookup", async ({ request }) => {
        expect(request.url).not.toContain(CODE);
        seen.push(((await request.json()) as { cardCode: string }).cardCode);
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

  it("rejects when the card lookup itself fails", async () => {
    server.use(http.post("*/savings/cards/lookup", () => HttpResponse.error()));
    await expect(tellerApi.scanCard(CODE, "unit-1")).rejects.toBeInstanceOf(Error);
  });

  it("answers null for a card nobody holds", async () => {
    server.use(http.post("*/savings/cards/lookup", () => HttpResponse.json({}, { status: 404 })));
    await expect(tellerApi.scanCard(CODE, null)).resolves.toBeNull();
  });
});

describe("tellerApi.usual", () => {
  it("asks by the account, never by class", async () => {
    const asked: URLSearchParams[] = [];
    server.use(
      suggestions(
        () => ({
          items: [
            {
              ...suggestion(ACCOUNT, "Aisyah"),
              suggestedAmount: 12_000,
              depositedTodayAmount: 3_000,
            },
          ],
          postedOn: "2026-12-20",
        }),
        asked,
      ),
    );
    await expect(tellerApi.usual(ACCOUNT, "unit-1")).resolves.toEqual({
      suggestedAmount: 12_000,
      depositedTodayAmount: 3_000,
    });
    expect(asked.map((q) => [q.get("accountId"), q.get("classGroupId")])).toEqual([
      [ACCOUNT, null],
    ]);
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
