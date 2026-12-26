import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { errorMessage, isClientError, refusalOf } from "./errors";

describe("errorMessage", () => {
  it("shows the server's title for a refusal the person can fix", () => {
    expect(errorMessage(new ApiError(422, "Nominal setoran harus lebih dari nol"))).toBe(
      "Nominal setoran harus lebih dari nol",
    );
  });
  it("shows the treasurer how to make room for a corrected fee payment", () => {
    const title =
      "Sisa tagihan murid tidak cukup untuk pembayaran yang dikoreksi. Catat ulang pembayaran itu dulu";
    expect(
      errorMessage(new ApiError(409, title, undefined, problem("fee-credit-leaves-money"))),
    ).toBe(title);
  });
  it("says the connection is down when the request never left", () => {
    expect(errorMessage(new TypeError("Failed to fetch"))).toBe(m.error_offline());
  });
  it("hides server failures and unknown errors behind a generic message", () => {
    expect(errorMessage(new ApiError(500, "pq: deadlock detected"))).toBe(m.error_unexpected());
    expect(errorMessage(new Error("boom"))).toBe(m.error_unexpected());
  });
});

describe("isClientError", () => {
  it("is true only below 500", () => {
    expect(isClientError(new ApiError(409, "x"))).toBe(true);
    expect(isClientError(new ApiError(503, "x"))).toBe(false);
    expect(isClientError(new Error("x"))).toBe(false);
  });
});

const problem = (code: string) => `https://cendekia.app/problems/${code}`;

describe("refusalOf", () => {
  it.each([
    [
      "a module that is off",
      new ApiError(403, "x", undefined, problem("module-not-active")),
      "module-not-active",
    ],
    ["a missing permission", new ApiError(403, "x", undefined, problem("forbidden")), "forbidden"],
    ["a 403 without a code", new ApiError(403, "x"), "forbidden"],
    ["another unit's record", new ApiError(404, "x", undefined, problem("not-found")), "not-found"],
    ["a server failure", new ApiError(500, "x"), "crash"],
    ["a validation refusal", new ApiError(422, "x"), "crash"],
    ["a thrown error", new Error("x"), "crash"],
  ])("maps %s", (_, error, refusal) => {
    expect(refusalOf(error)).toBe(refusal);
  });
});
