import { ApiError } from "@cendekia/api-client";
import { QueryObserver } from "@tanstack/react-query";
import { expect, it, vi } from "vitest";

import { FormError } from "./errors";
import { queryClient } from "./query-client";

const told = vi.hoisted(() => vi.fn<(message: string) => void>());
vi.mock("sonner", () => ({ toast: { error: told } }));
const reported = vi.hoisted(() => vi.fn<() => void>());
vi.mock("~/lib/reporter", () => ({ reporter: { capture: reported } }));

async function fail(error: Error) {
  const mutation = queryClient.getMutationCache().build(queryClient, {
    mutationFn: async () => {
      throw error;
    },
  });
  await expect(mutation.execute(undefined)).rejects.toBe(error);
}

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

it.each(["module-not-active", "module-read-only"])(
  "refreshes navigation on %s for both reads and writes and shows each refusal once",
  async (code) => {
    const key = ["shell", "context", "school"];
    const problem = new ApiError(
      403,
      "Akses modul berubah",
      undefined,
      "https://cendekia.app/problems/" + code,
    );
    const refresh = vi.fn<() => Promise<string>>().mockResolvedValue("new");
    const observer = new QueryObserver(queryClient, {
      queryKey: key,
      queryFn: refresh,
      initialData: "previous",
    });
    const unsubscribe = observer.subscribe(() => {});
    told.mockClear();
    try {
      await fail(problem);
      expect(refresh).toHaveBeenCalledTimes(1);
      await expect(
        queryClient.fetchQuery({ queryKey: ["students"], queryFn: () => Promise.reject(problem) }),
      ).rejects.toBe(problem);
      expect(refresh).toHaveBeenCalledTimes(2);
      expect(told).toHaveBeenCalledTimes(2);
      expect(told).toHaveBeenCalledWith(problem.title);
      await fail(
        new ApiError(403, "Tidak diizinkan", undefined, "https://cendekia.app/problems/forbidden"),
      );
      expect(refresh).toHaveBeenCalledTimes(2);
    } finally {
      unsubscribe();
      queryClient.clear();
    }
  },
);
