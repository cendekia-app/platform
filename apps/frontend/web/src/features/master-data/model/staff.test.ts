import { ApiError } from "@cendekia/api-client";
import { describe, it, expect } from "vitest";

import { registration, staffProblem } from "./staff";

describe("staff registration", () => {
  it("sends only supplied fields and the first assignment", () => {
    const data = new FormData();
    for (const [key, value] of Object.entries({
      fullName: " Rina Susanti ",
      gender: "female",
      position: "teacher",
      startsOn: "2026-07-01",
      nik: "",
      nuptk: "1234567890123456",
    }))
      data.set(key, value);
    expect(registration(data)).toEqual({
      fullName: "Rina Susanti",
      gender: "female",
      nuptk: "1234567890123456",
      assignment: { position: "teacher", startsOn: "2026-07-01" },
    });
  });
  it("explains refusals without echoing the server detail", () => {
    expect(staffProblem(new ApiError(409, "", "private", "/problems/staff-exists"))).toContain(
      "sudah terdaftar",
    );
    expect(
      staffProblem(new ApiError(422, "", "private", "/problems/match-token-invalid")),
    ).toContain("kedaluwarsa");
  });
});
