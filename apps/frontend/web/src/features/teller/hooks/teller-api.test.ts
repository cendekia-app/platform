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

describe("tellerApi.deposit", () => {
  it("sends the account, the amount and the card code as cardId, and answers with the receipt", async () => {
    const seen: unknown[] = [];
    server.use(
      http.post("*/savings/deposits/teller", async ({ request }) => {
        seen.push(await request.json());
        return HttpResponse.json(
          { id: "d1", count: 1, total: 15_000, lines: [{ receiptNumber: "RC-9" }] },
          { status: 201 },
        );
      }),
    );
    const res = await tellerApi.deposit(
      { accountId: ACCOUNT, amount: 15_000, cardCode: "CARD-1" },
      "unit-1",
    );
    expect(res.total).toBe(15_000);
    expect(seen).toEqual([{ accountId: ACCOUNT, amount: 15_000, cardId: "CARD-1" }]);
  });

  it("leaves cardId out when no card was scanned", async () => {
    const seen: unknown[] = [];
    server.use(
      http.post("*/savings/deposits/teller", async ({ request }) => {
        seen.push(await request.json());
        return HttpResponse.json({ id: "d1", count: 1, total: 5_000 }, { status: 201 });
      }),
    );
    await tellerApi.deposit({ accountId: ACCOUNT, amount: 5_000, cardCode: "" }, null);
    expect(seen).toEqual([{ accountId: ACCOUNT, amount: 5_000 }]);
  });

  it("rejects with the problem on a blocked card (409) and an invalid deposit (422)", async () => {
    server.use(
      http.post("*/savings/deposits/teller", () =>
        problem(409, "card-blocked", "Kartu diblokir. Saldo tetap aman."),
      ),
    );
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, null),
    ).rejects.toMatchObject({ status: 409 });
    server.use(
      http.post("*/savings/deposits/teller", () =>
        problem(422, "account-closed", "Rekening sudah ditutup"),
      ),
    );
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, null),
    ).rejects.toMatchObject({ status: 422 });
  });

  it("rejects with the refusal on 501 and 403", async () => {
    server.use(http.post("*/savings/deposits/teller", () => problem(501, "not-implemented", "x")));
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, null),
    ).rejects.toMatchObject({ status: 501 });
    server.use(http.post("*/savings/deposits/teller", () => problem(403, "forbidden", "x")));
    await expect(
      tellerApi.deposit({ accountId: ACCOUNT, amount: 1_000 }, null),
    ).rejects.toMatchObject({ status: 403 });
  });
});
