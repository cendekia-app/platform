import { expect, it, vi } from "vitest";

import { FormError } from "./errors";
import { queryClient } from "./query-client";

const told = vi.hoisted(() => vi.fn<(message: string) => void>());
vi.mock("sonner", () => ({ toast: { error: told } }));
const reported = vi.hoisted(() => vi.fn<() => void>());
vi.mock("~/lib/reporter", () => ({ reporter: { capture: reported } }));

const fail = (reason: Error) =>
  queryClient
    .getMutationCache()
    .build(queryClient, { mutationFn: () => Promise.reject(reason) })
    .execute(undefined)
    .catch(() => undefined);

it("leaves a mistake the form already explains to the form", async () => {
  await fail(new FormError("Logo harus berupa PNG atau JPEG"));
  expect(told).not.toHaveBeenCalled();
  expect(reported).not.toHaveBeenCalled();
});

it("tells and reports a failure nobody expected", async () => {
  await fail(new Error("boom"));
  expect(told).toHaveBeenCalledOnce();
  expect(reported).toHaveBeenCalledOnce();
});
