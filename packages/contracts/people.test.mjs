import assert from "node:assert/strict";
import test from "node:test";

import {
  CreateStaffAssignmentBody,
  CreateStudentBody,
  LinkGuardianBody,
  UpdateGuardianLinkBody,
} from "./src/gen/people.ts";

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

test("a transfer admission needs a nonblank origin school", () => {
  const student = { fullName: "Siswa Contoh", gender: "female", birthDate: "2015-03-02" };
  const accepts = (admission) => CreateStudentBody.safeParse({ ...student, admission }).success;
  assert.equal(accepts({ kind: "new" }), true);
  assert.equal(accepts({ kind: "transfer_in", originSchoolName: "SD Contoh" }), true);
  assert.equal(accepts({ kind: "transfer_in" }), false);
  assert.equal(accepts({ kind: "transfer_in", originSchoolName: "" }), false);
  assert.equal(accepts({ kind: "transfer_in", originSchoolName: "   " }), false);
  for (const blank of ["\u0085", "\u00a0", "\u3000", " \u2028 "]) {
    assert.equal(
      accepts({ kind: "transfer_in", originSchoolName: blank }),
      false,
      JSON.stringify(blank),
    );
  }
  assert.equal(accepts({ kind: "transfer_in", originSchoolName: "MI Al-Ma\u2019arif" }), true);
  assert.equal(accepts({ kind: "transfer_in", originSchoolName: "\u3000SD Contoh" }), true);
});

const acceptsLinkEdit = (body) => UpdateGuardianLinkBody.safeParse(body).success;

test("a guardian link edit grants or revokes authority, not both", () => {
  const authority = { basis: "parental_authority", evidenceRef: id, validFrom: "2027-07-12" };
  const accepts = acceptsLinkEdit;
  assert.equal(accepts({ authority }), true);
  assert.equal(accepts({ revokeAuthority: true }), true);
  assert.equal(accepts({ relationship: "father" }), true);
  assert.equal(accepts({ authority, relationship: "father" }), true);
  assert.equal(accepts({ authority, revokeAuthority: true }), false);
  assert.equal(accepts({}), false);
});
