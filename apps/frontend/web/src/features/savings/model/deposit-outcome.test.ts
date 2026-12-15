import { ApiError } from "@cendekia/api-client";
import { describe, expect, it } from "vitest";

import { wasRefused } from "./deposit-outcome";

describe("wasRefused", () => {
  it.each([
    ["a validation refusal", new ApiError(422, "x"), true],
    ["a permission refusal", new ApiError(403, "x"), true],
    ["a conflict while the same key is committing", new ApiError(409, "x"), false],
    ["a server error", new ApiError(503, "x"), false],
    ["a lost connection", new TypeError("Failed to fetch"), false],
  ])("treats %s as refused: %s", (_, error, refused) => {
    expect(wasRefused(error)).toBe(refused);
  });
});
