import assert from "node:assert/strict";
import test from "node:test";

import { CreateStaffAssignmentBody, LinkGuardianBody } from "./src/gen/people.ts";

// Synthetic values only.
const id = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";
const matchToken = "synthetic_match_token_0001";

test("staff assignment accepts exactly one selector", () => {
  const rest = { position: "teacher", startsOn: "2027-07-12" };
  assert.equal(CreateStaffAssignmentBody.safeParse({ ...rest, staffId: id }).success, true);
  assert.equal(CreateStaffAssignmentBody.safeParse({ ...rest, matchToken }).success, true);
  assert.equal(
    CreateStaffAssignmentBody.safeParse({ ...rest, staffId: id, matchToken }).success,
    false,
  );
  assert.equal(CreateStaffAssignmentBody.safeParse(rest).success, false);
});

test("guardian link accepts exactly one selector", () => {
  const rest = { relationship: "mother", isPrimary: true };
  assert.equal(LinkGuardianBody.safeParse({ ...rest, guardianId: id }).success, true);
  assert.equal(LinkGuardianBody.safeParse({ ...rest, matchToken }).success, true);
  assert.equal(LinkGuardianBody.safeParse({ ...rest, guardianId: id, matchToken }).success, false);
  assert.equal(LinkGuardianBody.safeParse(rest).success, false);
});
