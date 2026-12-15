import { ApiError } from "@cendekia/api-client";
import { describe, expect, it } from "vitest";

import { isKnownRefusal } from "./deposit-outcome";

const keyMismatch = new ApiError(
  422,
  "Kunci dipakai",
  undefined,
  "https://cendekia.app/problems/idempotency-key-mismatch",
);

describe("isKnownRefusal", () => {
  it.each([
    ["a validation refusal", new ApiError(422, "Setoran belum bisa dicatat"), true, true],
    [
      "a validation refusal of a resend",
      new ApiError(422, "Setoran belum bisa dicatat"),
      false,
      false,
    ],
    ["a bad request", new ApiError(400, "Data belum sesuai"), true, true],
    ["a bad request on a resend", new ApiError(400, "Data belum sesuai"), false, false],
    ["a missing account", new ApiError(404, "Rekening tidak ditemukan"), true, true],
    ["a 404 on a resend", new ApiError(404, "Modul tidak aktif"), false, false],
    ["a forbidden deposit", new ApiError(403, "Tidak boleh"), true, true],
    ["a 403 on a resend", new ApiError(403, "Tidak boleh"), false, false],
    ["an expired session", new ApiError(401, "Sesi habis"), true, true],
    ["a 401 on a resend", new ApiError(401, "Sesi habis"), false, false],
    ["a key mismatch", keyMismatch, true, false],
    ["a key mismatch on a resend", keyMismatch, false, false],
    ["a key conflict", new ApiError(409, "Sedang diproses"), true, false],
    ["a timeout", new ApiError(408, "Waktu habis"), true, false],
    ["too early", new ApiError(425, "Terlalu awal"), true, false],
    ["too many requests", new ApiError(429, "Terlalu sering"), true, false],
    ["a gone resource", new ApiError(410, "Sudah tidak ada"), true, false],
    ["a server error", new ApiError(503, "Sedang sibuk"), true, false],
    ["a lost answer", new TypeError("Failed to fetch"), true, false],
    ["a server error on a resend", new ApiError(503, "Sedang sibuk"), false, false],
    ["anything else", new Error("network"), true, false],
  ])("%s", (_, error, firstAttempt, refused) => {
    expect(isKnownRefusal(error, { firstAttempt })).toBe(refused);
  });
});
