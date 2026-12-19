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
