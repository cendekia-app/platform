import type { GuardianLink } from "@cendekia/api-client/people";
import type { ConsentDecision, ConsentPurpose } from "@cendekia/api-client/privacy";
import { describe, expect, it } from "vitest";

import { answersOf, guardiansOf, nextStep } from "./consent";

const link = (guardianId: string, more: Partial<GuardianLink> = {}): GuardianLink => ({
  id: `link-${guardianId}`,
  guardianId,
  guardianName: `Wali ${guardianId}`,
  studentId: "s",
  relationship: "mother",
  isPrimary: true,
  startedAt: "2026-07-01T00:00:00Z",
  authorityId: `authority-${guardianId}`,
  authorityStatus: "verified",
  version: 1,
  ...more,
});
const said = (
  guardianId: string,
  decision: ConsentDecision["decision"],
  purposeId = "p",
): ConsentDecision => ({
  id: `d-${guardianId}`,
  guardianId,
  purposeId,
  decision,
  studentId: "s",
  authorityId: "authority-old",
  noticeId: "n",
  evidence: "signed_form",
  decidedOn: "2026-12-01",
  recordedAt: "2026-12-01T00:00:00Z",
});
const purpose = (id: string, active = true): ConsentPurpose => ({
  id,
  code: id,
  title: id,
  description: id,
  active,
});

describe("guardiansOf", () => {
  const ended = link("b", { endedAt: "2026-12-01T00:00:00Z" });
  it("keeps a guardian who left only while a yes of theirs still stands", () => {
    expect(guardiansOf([link("a"), ended], []).map((row) => row.guardianId)).toEqual(["a"]);
    const [, left] = guardiansOf([link("a"), ended], [said("b", "given")]);
    expect(left).toMatchObject({ guardianId: "b", authorityId: undefined });
  });
  it("shows a guardian linked again once, with the current authority", () => {
    const again = link("b", { id: "link-new", authorityId: "authority-new" });
    expect(guardiansOf([ended, again], [said("b", "given")])).toEqual([
      expect.objectContaining({ guardianId: "b", authorityId: "authority-new" }),
    ]);
  });
});

describe("answersOf", () => {
  it("lists every purpose in use and a closed one only where it was answered", () => {
    const purposes = [purpose("p"), purpose("closed", false), purpose("answered", false)];
    const answers = answersOf("a", purposes, [
      said("a", "given", "answered"),
      said("b", "given", "closed"),
    ]);
    expect(answers.map((row) => row.purpose.id)).toEqual(["p", "answered"]);
  });
});

describe("nextStep", () => {
  const [guardian] = guardiansOf([link("a")], []);
  const [unverified] = guardiansOf([link("a", { authorityStatus: "expired" })], []);
  it("lets a standing yes be withdrawn even after authority or purpose ended (FR-019)", () => {
    const standing = { purpose: purpose("p", false), decision: said("a", "given") };
    expect(nextStep(unverified!, standing)).toBe("withdraw");
  });
  it("asks only a verified guardian about a purpose in use", () => {
    expect(nextStep(guardian!, { purpose: purpose("p") })).toBe("ask");
    expect(nextStep(guardian!, { purpose: purpose("p"), decision: said("a", "withdrawn") })).toBe(
      "ask",
    );
    expect(nextStep(unverified!, { purpose: purpose("p") })).toBe("unverified");
    expect(nextStep(guardian!, { purpose: purpose("p", false) })).toBe("closed");
  });
});
