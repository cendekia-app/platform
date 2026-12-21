import { ApiError } from "@cendekia/api-client";
import { expect, it } from "vitest";

import { problem } from "./problem";

it.each([
  [409, "student-already-enrolled", "sudah terdaftar"],
  [409, "student-not-active", "tidak aktif"],
  [409, "class-group-archived", "diarsipkan"],
  [422, "class-group-wrong-year", "tahun ajaran"],
  [422, "effective-date-outside-semester", "tanggal"],
  [412, "version-conflict", "Data berubah"],
] as const)("explains %i %s without reflecting server data", (status, slug, copy) => {
  const message = problem(
    new ApiError(status, "server title", undefined, "https://cendekia.app/problems/" + slug),
  );
  expect(message).toContain(copy);
});
