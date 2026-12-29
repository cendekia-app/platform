import { expect, it } from "vitest";

import {
  atVersion,
  idempotent,
  idempotentJson,
  json,
  jsonAtVersion,
  uncachedJson,
  uncachedUnit,
  unitRequest,
} from "./unit-requests";

const unit = { "X-Unit-ID": "school" };
const accepted = { ...unit, Accept: "application/json" };

it("only disables storage for uncached reads", () => {
  expect(unitRequest("school")).toStrictEqual({ headers: unit });
  expect(json("school")).toStrictEqual({ headers: accepted });
  expect(uncachedJson("school")).toStrictEqual({ headers: accepted, cache: "no-store" });
});

it.each([0, 42])("quotes version %i without changing response negotiation", (version) => {
  const match = { "If-Match": `"${version}"` };
  expect(atVersion("school", version)).toStrictEqual({ headers: { ...unit, ...match } });
  expect(jsonAtVersion("school", version)).toStrictEqual({ headers: { ...accepted, ...match } });
});

it("forwards the submission key without setting content type or cache", () => {
  const key = { "Idempotency-Key": "submission" };
  expect(idempotent("school", "submission")).toStrictEqual({ headers: { ...unit, ...key } });
  expect(idempotentJson("school", "submission")).toStrictEqual({
    headers: { ...accepted, ...key },
  });
});

it.each([undefined, 0, 42])(
  "only matches a nonzero version on uncached unit requests (%s)",
  (version) => {
    expect(uncachedUnit("school", version)).toStrictEqual({
      headers: version ? { ...unit, "If-Match": '"42"' } : unit,
      cache: "no-store",
    });
  },
);
