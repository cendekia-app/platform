import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { errorMessage, isClientError } from "./errors";

describe("errorMessage", () => {
  it("shows the server's title for a refusal the person can fix", () => {
    expect(errorMessage(new ApiError(422, "Nominal setoran harus lebih dari nol"))).toBe(
      "Nominal setoran harus lebih dari nol",
    );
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
