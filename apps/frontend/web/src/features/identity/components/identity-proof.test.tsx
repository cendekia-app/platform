import { ApiError } from "@cendekia/api-client";
import { renderHook } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { ProofCancelled, useWithProof } from "~/providers/identity-proof";

import { IdentityProof } from "./identity-proof";

const clerk = vi.hoisted(() => ({
  getToken: vi.fn<(options?: { skipCache?: boolean }) => Promise<string>>(async () => "token"),
  /** What the person does when Clerk asks who is there. */
  answer: vi.fn<() => Promise<void>>(async () => undefined),
}));
// Clerk's own rule: a result that says "ask again" opens the question, then the action runs once more.
vi.mock("@clerk/react", () => ({
  useAuth: () => ({ getToken: clerk.getToken }),
  useReverification:
    (send: (action: () => Promise<unknown>) => Promise<unknown>) =>
    async (action: () => Promise<unknown>) => {
      const first = await send(action);
      if (!(typeof first === "object" && first && "clerk_error" in first)) return first;
      await clerk.answer();
      return send(action);
    },
}));
vi.mock("@clerk/react/errors", () => ({
  isReverificationCancelledError: (error: unknown) =>
    error instanceof Error && error.message === "cancelled",
}));
afterEach(() => vi.clearAllMocks());

const stepUp = new ApiError(
  403,
  "Pastikan dulu bahwa ini Anda",
  undefined,
  "https://cendekia.app/problems/step-up-required",
);
const proof = () => renderHook(() => useWithProof(), { wrapper: IdentityProof }).result.current;

it("asks once, then repeats the action with a new session token", async () => {
  const action = vi
    .fn<() => Promise<string>>()
    .mockRejectedValueOnce(stepUp)
    .mockResolvedValue("done");
  expect(await proof()(action)).toBe("done");
  expect(clerk.answer).toHaveBeenCalledOnce();
  expect(clerk.getToken).toHaveBeenCalledExactlyOnceWith({ skipCache: true });
  expect(action).toHaveBeenCalledTimes(2);
});

it("tells a closed question apart from a failure, and never asks twice", async () => {
  clerk.answer.mockRejectedValueOnce(new Error("cancelled"));
  const refused = vi.fn<() => Promise<string>>().mockRejectedValue(stepUp);
  await expect(proof()(refused)).rejects.toBeInstanceOf(ProofCancelled);
  await expect(proof()(refused)).rejects.toBe(stepUp);
  expect(clerk.answer).toHaveBeenCalledTimes(2);
});

it("leaves every other refusal alone", async () => {
  const other = new ApiError(403, "Anda tidak memiliki akses");
  await expect(proof()(() => Promise.reject(other))).rejects.toBe(other);
  expect(clerk.answer).not.toHaveBeenCalled();
});
