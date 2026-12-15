import { afterEach, describe, expect, it, vi } from "vitest";

import { activeUnitId, ApiError, apiFetch, configureApi } from "./fetcher";

afterEach(() => vi.unstubAllGlobals());

describe("apiFetch", () => {
  it("sends the token and the active unit", async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValue(new Response(JSON.stringify({ ok: true }), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);
    configureApi({
      baseUrl: "https://api.test",
      getToken: () => Promise.resolve("tok"),
      getUnitId: () => "inst-1",
    });

    const res = await apiFetch<{ data: unknown; status: number }>("/api/v1/finance/x");

    expect(res.status).toBe(200);
    expect(res.data).toEqual({ ok: true });
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(url).toBe("https://api.test/api/v1/finance/x");
    const headers = new Headers(init.headers);
    expect(headers.get("Authorization")).toBe("Bearer tok");
    expect(headers.get("X-Unit-ID")).toBe("inst-1");
  });

  it("turns problem+json into ApiError", async () => {
    const problem = { title: "Unit belum dipilih", status: 400 };
    const res = new Response(JSON.stringify(problem), { status: 400 });
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(res));
    await expect(apiFetch("/x")).rejects.toEqual(new ApiError(400, "Unit belum dipilih"));
  });

  it("tells adapters which unit the calls act on", () => {
    configureApi({ getUnitId: () => "inst-2" });
    expect(activeUnitId()).toBe("inst-2");
  });
});

it("returns no data on 204", async () => {
  vi.stubGlobal(
    "fetch",
    vi.fn<typeof fetch>().mockResolvedValue(new Response(null, { status: 204 })),
  );
  await expect(apiFetch("/empty")).resolves.toMatchObject({ status: 204, data: undefined });
});
