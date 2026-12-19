import { ApiError } from "@cendekia/api-client";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { savingsApi } from "./savings-api";

// Synthetic ids.
const CLASS_A = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";
const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";
const STUDENT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a21";

const problem = (status: number, type: string, title: string) =>
  HttpResponse.json(
    { status, type: `https://cendekia.app/problems/${type}`, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

const classes = http.get("*/roster/class-groups", () =>
  HttpResponse.json({ items: [{ id: CLASS_A, name: "4A", gradeLevelId: "g", schoolYearId: "y" }] }),
);

describe("savingsApi.listAccounts", () => {
  it("lists every page, names the class and sends the class group id", async () => {
    const seen: (string | null)[] = [];
    server.use(
      classes,
      http.get("*/savings/accounts", ({ request }) => {
        const url = new URL(request.url);
        seen.push(url.searchParams.get("classGroupId"));
        const first = !url.searchParams.get("cursor");
        return HttpResponse.json({
          items: [
            {
              id: first ? ACCOUNT : `${ACCOUNT}-2`,
              studentId: STUDENT,
              studentName: first ? "Aisyah" : "Budi",
              classGroupId: CLASS_A,
              balance: 5000,
            },
          ],
          ...(first && { nextCursor: "next" }),
        });
      }),
    );
    const rows = await savingsApi.listAccounts(null, CLASS_A);
    expect(rows?.map((r) => [r.studentName, r.classGroup])).toEqual([
      ["Aisyah", "4A"],
      ["Budi", "4A"],
    ]);
    expect(seen).toEqual([CLASS_A, CLASS_A]);
  });

  it("still lists accounts when the roster refuses the class names", async () => {
    server.use(
      http.get("*/roster/class-groups", () => problem(403, "forbidden", "Anda tidak punya akses")),
      http.get("*/savings/accounts", () =>
        HttpResponse.json({
          items: [{ id: ACCOUNT, studentId: STUDENT, classGroupId: CLASS_A, balance: 0 }],
        }),
      ),
    );
    const rows = await savingsApi.listAccounts(null);
    expect(rows).toHaveLength(1);
    expect(rows?.[0]?.classGroup).toBe("");
  });

  it("answers null on 501 not-implemented so the page says the list is unavailable", async () => {
    server.use(
      classes,
      http.get("*/savings/accounts", () =>
        problem(501, "not-implemented", "Fitur ini belum tersedia"),
      ),
    );
    await expect(savingsApi.listAccounts(null)).resolves.toBeNull();
  });

  it("rejects with the refusal on 403 so the page shows the access state", async () => {
    server.use(
      classes,
      http.get("*/savings/accounts", () => problem(403, "forbidden", "Anda tidak punya akses")),
    );
    await expect(savingsApi.listAccounts(null)).rejects.toMatchObject({
      constructor: ApiError,
      status: 403,
    });
  });
});

describe("savingsApi.recordCollectiveDeposit", () => {
  const form = { classGroupId: CLASS_A, lines: [{ accountId: ACCOUNT, amount: 10_000 }] };
  const recorded = {
    id: "deposit-1",
    count: 1,
    total: 10_000,
    lines: [
      {
        accountId: ACCOUNT,
        amount: 10_000,
        depositLineId: "l1",
        journalId: "j1",
        receiptId: "r1",
        receiptNumber: "RC-0001",
        status: "pending",
      },
    ],
  };

  it("sends the class, the unit and one Idempotency-Key, and answers with the receipt", async () => {
    const seen: { key: string | null; unit: string | null; body: unknown }[] = [];
    server.use(
      http.post("*/savings/deposits/collective", async ({ request }) => {
        seen.push({
          key: request.headers.get("Idempotency-Key"),
          unit: request.headers.get("X-Unit-ID"),
          body: await request.json(),
        });
        return HttpResponse.json(recorded, { status: 201 });
      }),
    );
    const res = await savingsApi.recordCollectiveDeposit(form, "key-1", "unit-1");
    expect(res.lines?.[0]?.receiptNumber).toBe("RC-0001");
    expect(seen).toEqual([{ key: "key-1", unit: "unit-1", body: form }]);
  });

  it("replays a retry under the same key and gets the same deposit back", async () => {
    const keys: (string | null)[] = [];
    server.use(
      http.post("*/savings/deposits/collective", ({ request }) => {
        keys.push(request.headers.get("Idempotency-Key"));
        return HttpResponse.json(recorded, { status: 201 });
      }),
    );
    const first = await savingsApi.recordCollectiveDeposit(form, "key-1", null);
    const again = await savingsApi.recordCollectiveDeposit(form, "key-1", null);
    expect(again).toEqual(first);
    expect(keys).toEqual(["key-1", "key-1"]);
  });

  it("keeps the problem type and the line errors of a class mismatch", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        HttpResponse.json(
          {
            status: 422,
            type: "https://cendekia.app/problems/student-not-in-class",
            title: "Ada murid yang bukan anggota kelas ini",
            errors: [{ location: "body.lines[2].accountId", message: "x" }],
          },
          { status: 422, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    await expect(savingsApi.recordCollectiveDeposit(form, "key-2", null)).rejects.toMatchObject({
      status: 422,
      type: "https://cendekia.app/problems/student-not-in-class",
      errors: [{ location: "body.lines[2].accountId" }],
    });
  });

  it("rejects with the problem when the key was used for another deposit (409)", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        problem(409, "idempotency-key-reused", "Kunci sudah dipakai untuk setoran lain"),
      ),
    );
    await expect(savingsApi.recordCollectiveDeposit(form, "key-3", null)).rejects.toMatchObject({
      status: 409,
    });
  });

  it("rejects with the refusal on 501 and 403", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        problem(501, "not-implemented", "Fitur ini belum tersedia"),
      ),
    );
    await expect(savingsApi.recordCollectiveDeposit(form, "k", null)).rejects.toMatchObject({
      status: 501,
    });
    server.use(
      http.post("*/savings/deposits/collective", () =>
        problem(403, "forbidden", "Anda tidak punya akses"),
      ),
    );
    await expect(savingsApi.recordCollectiveDeposit(form, "k", null)).rejects.toMatchObject({
      status: 403,
    });
  });
});
