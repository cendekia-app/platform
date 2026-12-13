import { ApiError } from "@cendekia/api-client";
import { describe, expect, it } from "vitest";

import { isKnownRefusal } from "./deposit-outcome";

describe("isKnownRefusal", () => {
  it.each([
    ["a validation refusal", new ApiError(422, "Setoran belum bisa dicatat"), true],
    ["a bad request", new ApiError(400, "Data belum sesuai"), true],
    ["a missing account", new ApiError(404, "Rekening tidak ditemukan"), true],
    ["a forbidden deposit", new ApiError(403, "Tidak boleh"), true],
    [
      "a key mismatch",
      new ApiError(
        422,
        "Kunci dipakai",
        undefined,
        "https://cendekia.id/problems/idempotency-key-mismatch",
      ),
      false,
    ],
    ["a key conflict", new ApiError(409, "Sedang diproses"), false],
    ["a timeout", new ApiError(408, "Waktu habis"), false],
    ["too many requests", new ApiError(429, "Terlalu sering"), false],
    ["a server error", new ApiError(503, "Sedang sibuk"), false],
    ["a lost answer", new TypeError("Failed to fetch"), false],
    ["anything else", new Error("network"), false],
  ])("%s", (_, error, refused) => {
    expect(isKnownRefusal(error)).toBe(refused);
  });
});
