import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { liveSavingsAccountsApi } from "./savings-accounts-api";

const CLASS_A = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";
const problem = (status: number, type: string, title: string) =>
  HttpResponse.json(
    { status, type: `https://cendekia.app/problems/${type}`, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

it("lists accounts of one class by id with integer balances", async () => {
  let asked: string | null = null;
  server.use(
    http.get("*/roster/class-groups", () =>
      HttpResponse.json({
        items: [{ id: CLASS_A, name: "4A", gradeLevelId: "g", schoolYearId: "y" }],
      }),
    ),
    http.get("*/savings/accounts", ({ request }) => {
      asked = new URL(request.url).searchParams.get("classGroupId");
      return HttpResponse.json({
        items: [
          {
            id: "a1",
            studentId: "s1",
            studentName: "Aisyah",
            classGroupId: CLASS_A,
            balance: 47000,
          },
        ],
      });
    }),
  );
  const rows = await liveSavingsAccountsApi.listLive?.(null, CLASS_A);
  expect(asked).toBe(CLASS_A);
  expect(rows).toMatchObject([{ id: "a1", name: "Aisyah", classCode: "4A", balance: 47000 }]);
});

it("answers null on 501 and rejects on 403", async () => {
  server.use(
    http.get("*/roster/class-groups", () => HttpResponse.json({ items: [] })),
    http.get("*/savings/accounts", () =>
      problem(501, "not-implemented", "Fitur ini belum tersedia"),
    ),
  );
  await expect(liveSavingsAccountsApi.listLive?.(null, null)).resolves.toBeNull();
  server.use(
    http.get("*/savings/accounts", () => problem(403, "forbidden", "Anda tidak punya akses")),
  );
  await expect(liveSavingsAccountsApi.listLive?.(null, null)).rejects.toMatchObject({
    status: 403,
  });
});
