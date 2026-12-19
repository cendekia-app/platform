import { describe, expect, it } from "vitest";

import { accountChoices } from "./account-options";

const account = (id: string, studentName: string, nis = "", classGroup = "4A") => ({
  id,
  studentName,
  nis,
  classGroup,
});

describe("accountChoices", () => {
  it("names a student by name, class and NIS when known", () => {
    expect(accountChoices([account("a", "Aisyah", "4101"), account("b", "Budi")])).toEqual([
      { id: "a", label: "Aisyah · 4A · NIS 4101" },
      { id: "b", label: "Budi · 4A" },
    ]);
  });

  it("shows the bare name when the class is unknown", () => {
    expect(accountChoices([account("a", "Budi", "", "")])[0]?.label).toBe("Budi");
  });

  it("numbers students that read the same", () => {
    expect(
      accountChoices([account("a", "Budi"), account("b", "Budi")]).map((c) => c.label),
    ).toEqual(["Budi · 4A", "Budi · 4A (2)"]);
  });
});
