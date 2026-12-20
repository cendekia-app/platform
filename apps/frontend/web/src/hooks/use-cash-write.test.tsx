import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { useCashWrite } from "./use-cash-write";

it("locks immediately and keeps an unknown outcome through a refused retry", async () => {
  const client = new QueryClient();
  const { result } = renderHook(() => useCashWrite<string>("school"), {
    wrapper: ({ children }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  });
  const send = vi
    .fn<(headers: Record<string, string>) => Promise<string>>()
    .mockRejectedValueOnce(new TypeError("offline"))
    .mockRejectedValueOnce(new ApiError(401, "expired"))
    .mockResolvedValue("done");
  act(() => {
    result.current.send(send, 3);
    result.current.send(send, 3);
  });
  await waitFor(() => expect(result.current.retry).toBeDefined());
  expect(send).toHaveBeenCalledTimes(1);
  act(() => {
    result.current.retry?.();
  });
  await waitFor(() => expect(result.current.error).toBeInstanceOf(ApiError));
  expect(result.current.busy).toBe(true);
  act(() => {
    result.current.retry?.();
  });
  await waitFor(() => expect(result.current.data).toBe("done"));
  expect(send.mock.calls[2]).toEqual(send.mock.calls[0]);
  expect(result.current.busy).toBe(false);
});

it("lets the user edit after a definitive first refusal", async () => {
  const client = new QueryClient();
  const { result } = renderHook(() => useCashWrite<string>("school"), {
    wrapper: ({ children }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  });
  const send = vi
    .fn<(headers: Record<string, string>) => Promise<string>>()
    .mockRejectedValueOnce(new ApiError(422, "invalid"))
    .mockResolvedValue("saved");
  act(() => result.current.send(send, 3));
  await waitFor(() => expect(result.current.error).toBeInstanceOf(ApiError));
  expect(result.current.retry).toBeUndefined();
  expect(result.current.busy).toBe(false);
  act(() => result.current.send(send, 4));
  await waitFor(() => expect(result.current.data).toBe("saved"));
  expect(send.mock.calls[1]?.[0]["Idempotency-Key"]).not.toBe(
    send.mock.calls[0]?.[0]["Idempotency-Key"],
  );
});
