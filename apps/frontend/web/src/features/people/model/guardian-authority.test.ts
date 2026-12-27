import { describe, expect, it } from "vitest";

import { authorityChange, authorityDocuments } from "./guardian-authority";

describe("guardian authority", () => {
  it("lets a parent show a civil record", () => {
    expect(authorityDocuments("mother")).toContain("family_card");
    expect(authorityChange("mother", { document: "family_card", seenOn: "2026-12-24" })).toEqual({
      authority: {
        basis: "parental_authority",
        document: "family_card",
        seenOn: "2026-12-24",
        validFrom: "2026-12-24",
        validUntil: undefined,
      },
    });
  });
  it("asks anyone else for the court's order", () => {
    for (const relationship of ["guardian", "other"] as const) {
      expect(authorityDocuments(relationship)).toEqual(["court_order"]);
      expect(
        authorityChange(relationship, {
          document: "court_order",
          seenOn: "2026-12-24",
          until: "2027-07-01",
        }),
      ).toMatchObject({
        authority: { basis: "legal_guardianship", validUntil: "2027-07-01" },
      });
    }
  });
});
