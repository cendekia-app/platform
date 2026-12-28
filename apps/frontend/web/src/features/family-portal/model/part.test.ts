import { ApiError } from "@cendekia/api-client";
import { expect, it } from "vitest";

import { joinPages, orAbsent } from "./part";

const refusal = (status: number, code: string) =>
  new ApiError(status, "Kata sekolah", undefined, `https://cendekia.app/problems/${code}`);
const refusedWith = (error: Error) =>
  orAbsent(async () => {
    throw error;
  });

it("takes a part that is off or never opened as an answer", async () => {
  await expect(refusedWith(refusal(403, "attendance-off"))).resolves.toEqual({
    absent: "Kata sekolah",
  });
  await expect(refusedWith(refusal(404, "savings-not-opened"))).resolves.toEqual({
    absent: "Kata sekolah",
  });
  await expect(refusedWith(refusal(409, "central-off"))).resolves.toEqual({
    absent: "Kata sekolah",
  });
});

it("keeps every other refusal a failure", async () => {
  for (const error of [refusal(404, "child-not-found"), refusal(500, "internal"), new TypeError()])
    await expect(refusedWith(error)).rejects.toBe(error);
});

it("joins the rows of every page under the first one", () => {
  expect(
    joinPages({
      pages: [{ balance: 5, items: ["a"] }, { balance: 4, items: ["b"] }, { absent: "x" }],
    }),
  ).toEqual({ balance: 5, items: ["a", "b"] });
  expect(joinPages({ pages: [{ absent: "x" }] })).toEqual({ absent: "x" });
});
