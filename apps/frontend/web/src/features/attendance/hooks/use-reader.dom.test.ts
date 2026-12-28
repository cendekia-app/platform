import { ApiError } from "@cendekia/api-client";
import type { GateFeedback } from "@cendekia/api-client/attendance";
import { act, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { gateSecret } from "../model/scans";
import type { gateApi } from "./gate-api";
import { useReader } from "./use-reader";

const tap = vi.hoisted(() => vi.fn<typeof gateApi.tap>());
vi.mock("~/providers/repositories", () => ({ useRepositories: () => ({ gate: { tap } }) }));

const response: GateFeedback = {
  arrival: { day: "2027-02-12", localTime: "06.52 WIB", late: false },
};

describe("the gate kiosk", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    tap.mockReset();
  });
  afterEach(() => {
    vi.useRealTimers();
    localStorage.clear();
  });
  it("retries the same queued scan after a reload without showing an old arrival", async () => {
    const reader = renderHook(useReader);
    act(() => reader.result.current.connect(gateSecret(32)));
    tap.mockRejectedValueOnce(new TypeError("offline"));
    await act(async () => reader.result.current.capture("0000000011"));
    await act(() => vi.advanceTimersByTimeAsync(1000));
    expect(reader.result.current.waiting).toBe(1);
    reader.unmount();
    tap.mockResolvedValueOnce(response);
    const retry = renderHook(useReader);
    await act(() => vi.advanceTimersByTimeAsync(50));
    expect(tap).toHaveBeenCalledTimes(2);
    expect(tap.mock.calls[0]?.[1] === tap.mock.calls[1]?.[1]).toBe(true);
    expect(tap.mock.calls[1]?.[2].ageSeconds).toBe(1);
    expect(retry.result.current.feedback).toBeUndefined();
    expect(retry.result.current.waiting).toBe(0);
    retry.unmount();
  });
  it("keeps the next scan when the previous one completes and hides the result on time", async () => {
    const first = Promise.withResolvers<GateFeedback>();
    const second = Promise.withResolvers<GateFeedback>();
    tap.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise);
    const reader = renderHook(useReader);
    act(() => reader.result.current.connect(gateSecret(32)));
    act(() => reader.result.current.capture("0000000011"));
    act(() => reader.result.current.capture("0000000022"));
    await act(async () => first.resolve(response));
    expect(tap).toHaveBeenCalledTimes(2);
    expect(reader.result.current.feedback).toBeUndefined();
    await act(async () => second.resolve(response));
    expect(reader.result.current.feedback?.arrival?.late).toBe(false);
    await act(() => vi.advanceTimersByTimeAsync(1200));
    expect(reader.result.current.feedback).toBeUndefined();
    reader.unmount();
  });
  it("drains a line of forty behind a delayed card, preserving order and elapsed times", async () => {
    const first = Promise.withResolvers<GateFeedback>();
    tap.mockReturnValueOnce(first.promise).mockResolvedValue(response);
    const reader = renderHook(useReader);
    act(() => reader.result.current.connect(gateSecret(32)));
    const codes = Array.from({ length: 41 }, (_, i) => String(i + 1).padStart(10, "0"));
    for (const code of codes) {
      act(() => reader.result.current.capture(code));
      act(() => vi.advanceTimersByTime(1000));
    }
    expect(tap).toHaveBeenCalledTimes(1);
    expect(reader.result.current.waiting).toBe(codes.length);
    await act(async () => first.resolve(response));
    expect(reader.result.current.waiting).toBe(0);
    expect(tap.mock.calls.map(([, , body]) => body.code)).toEqual(codes);
    expect(new Set(tap.mock.calls.map(([, key]) => key)).size).toBe(codes.length);
    expect(tap.mock.calls[1]?.[2].ageSeconds).toBe(40);
    expect(tap.mock.calls.at(-1)?.[2].ageSeconds).toBe(1);
    expect(reader.result.current.feedback?.arrival?.late).toBe(false);
    reader.unmount();
  });
  it("clears a revoked reader and never sends pending cards from another pairing", async () => {
    tap.mockRejectedValueOnce(new ApiError(401, "Hubungkan kembali perangkat"));
    const reader = renderHook(useReader);
    act(() => reader.result.current.connect(gateSecret(32)));
    await act(async () => reader.result.current.capture("0000000011"));
    expect(reader.result.current.issue).toBe("revoked");
    expect(reader.result.current.paired).toBe(false);
    act(() => reader.result.current.connect(gateSecret(32)));
    await act(() => vi.advanceTimersByTimeAsync(11000));
    expect(tap).toHaveBeenCalledTimes(1);
    reader.unmount();
  });
});
