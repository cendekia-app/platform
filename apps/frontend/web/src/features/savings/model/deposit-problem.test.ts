import { ApiError } from "@cendekia/api-client";
import { describe, expect, it } from "vitest";

import { depositProblemOf } from "./deposit-problem";

const refusal = (
  status: number,
  type: string,
  errors: { location?: string; message?: string }[] = [],
) => new ApiError(status, "judul", undefined, `https://cendekia.app/problems/${type}`, errors);

describe("depositProblemOf", () => {
  it("names the lines of a student outside the class by their index", () => {
    const problem = depositProblemOf(
      refusal(422, "student-not-in-class", [
        { location: "body.lines[0].accountId" },
        { location: "body.lines[3].accountId" },
      ]),
    );
    expect([...(problem?.lines.keys() ?? [])]).toEqual([0, 3]);
    expect(problem?.summary).toBeNull();
  });

  it("falls back to a note for the whole deposit when no line is named", () => {
    expect(depositProblemOf(refusal(422, "student-not-in-class"))?.summary).toMatch(
      /bukan anggota/,
    );
    expect(depositProblemOf(refusal(422, "class-group-required"))?.summary).toMatch(/Pilih kelas/);
  });

  it("explains a reused idempotency key, whatever its status", () => {
    for (const status of [409, 422])
      expect(depositProblemOf(refusal(status, "idempotency-key-reused"))?.summary).toMatch(
        /pernah dikirim/,
      );
  });

  it("marks the lines a validation problem names", () => {
    const problem = depositProblemOf(
      refusal(422, "validation-failed", [{ location: "body.lines[1].amount" }]),
    );
    expect(problem?.lines.has(1)).toBe(true);
  });

  it("leaves other refusals and plain errors to the toast", () => {
    expect(depositProblemOf(refusal(501, "not-implemented"))).toBeNull();
    expect(depositProblemOf(new Error("x"))).toBeNull();
  });
});
