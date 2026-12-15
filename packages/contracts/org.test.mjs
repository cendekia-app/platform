import assert from "node:assert/strict";
import test from "node:test";

import {
  CreateUploadBody,
  CreateUploadResponse,
  CreateConsoleUploadResponse,
} from "./src/gen/document.ts";
import {
  ListFoundationsQueryParams,
  UpdateFoundationBody,
  UpdateInstitutionBody,
  UpdateOfficialAppointmentBody,
  UpdateUnitIdentityBody,
  UpdateUnitProfileBody,
} from "./src/gen/org.ts";

for (const [name, schema] of Object.entries({
  UpdateFoundationBody,
  UpdateInstitutionBody,
  UpdateOfficialAppointmentBody,
  UpdateUnitIdentityBody,
  UpdateUnitProfileBody,
})) {
  test(name + " requires a change", () => {
    assert.equal(schema.safeParse({}).success, false);
  });
}

test("profile rejects unknown keys even alongside a valid change", () => {
  assert.equal(UpdateUnitProfileBody.safeParse({ phone: null, unknown: true }).success, false);
});

test("profile checks the original HTTPS prefix before URL normalization", () => {
  assert.equal(
    UpdateUnitProfileBody.safeParse({ website: "https:/review.example" }).success,
    false,
  );
  assert.equal(
    UpdateUnitProfileBody.safeParse({ website: "https://review.example" }).success,
    true,
  );
});

test("an explicit null clears the address", () => {
  assert.deepEqual(UpdateUnitProfileBody.parse({ address: null }), { address: null });
});

test("foundation search is optional and requires at least two characters", () => {
  assert.equal(ListFoundationsQueryParams.parse({}).q, undefined);
  assert.equal(ListFoundationsQueryParams.safeParse({ q: "" }).success, false);
  assert.equal(ListFoundationsQueryParams.safeParse({ q: "A" }).success, false);
  assert.equal(ListFoundationsQueryParams.parse({ q: "AB" }).q, "AB");
});

test("upload metadata is closed to unknown properties", () => {
  const upload = { purpose: "unit_logo", contentType: "image/png", sizeBytes: 128 };
  assert.equal(CreateUploadBody.safeParse(upload).success, true);
  assert.equal(CreateUploadBody.safeParse({ ...upload, unknown: true }).success, false);
});

test("profile requires an HTTPS host", () => {
  for (const website of [
    "https://",
    "https:///path",
    "https://?x=y",
    "https://:443",
    "https://user@",
    "http://review.example",
  ]) {
    assert.equal(UpdateUnitProfileBody.safeParse({ website }).success, false, website);
  }
});

for (const [name, schema] of Object.entries({
  CreateUploadResponse,
  CreateConsoleUploadResponse,
})) {
  test(name + " enforces the header count", () => {
    for (const count of [5, 6]) {
      const headers = Object.fromEntries(
        Array.from({ length: count }, (_, i) => ["X-Test-" + i, "synthetic"]),
      );
      const result = schema.safeParse({
        id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69",
        headers,
        expiresAt: "2027-01-01T00:00:00Z",
        method: "PUT",
        uploadUrl: "https://storage.example/synthetic",
      });
      assert.equal(result.success, count === 5);
    }
  });
}

test("PATCH distinguishes omitted values from explicit nulls", () => {
  for (const [schema, requiredIfPresent, clearable] of [
    [UpdateFoundationBody, ["name"], []],
    [UpdateInstitutionBody, ["name"], []],
    [UpdateUnitIdentityBody, ["name", "identifierChecks"], ["npsn", "nsm"]],
    [
      UpdateOfficialAppointmentBody,
      ["name", "effectiveFrom", "identifierEvidenceRef"],
      ["identifier"],
    ],
    [
      UpdateUnitProfileBody,
      ["timeZone"],
      ["phone", "address", "email", "website", "letterheadTagline", "logoUploadId"],
    ],
  ]) {
    for (const key of requiredIfPresent)
      assert.equal(schema.safeParse({ [key]: null }).success, false, key);
    for (const key of clearable) assert.deepEqual(schema.parse({ [key]: null }), { [key]: null });
  }
});
