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

  it("keeps a unit the caller names, so a write goes to the unit it was made for", async () => {
    const fetchMock = vi
      .fn<typeof fetch>()
      .mockResolvedValue(new Response(JSON.stringify({ ok: true }), { status: 200 }));
    vi.stubGlobal("fetch", fetchMock);
    configureApi({ getUnitId: () => "inst-2" });

    await apiFetch("/x", { headers: { "X-Unit-ID": "inst-1" } });

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(new Headers(init.headers).get("X-Unit-ID")).toBe("inst-1");
  });

  it("turns problem+json into ApiError", async () => {
    const problem = { title: "Unit belum dipilih", status: 400 };
    const res = new Response(JSON.stringify(problem), { status: 400 });
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(res));
    await expect(apiFetch("/x")).rejects.toEqual(new ApiError(400, "Unit belum dipilih"));
  });

  it("keeps the problem type, so a refusal can be told apart", async () => {
    const type = "https://cendekia.app/problems/module-not-active";
    const problem = { type, title: "Modul ini belum aktif untuk unit Anda", status: 403 };
    const res = new Response(JSON.stringify(problem), { status: 403 });
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(res));
    await expect(apiFetch("/x")).rejects.toMatchObject({ status: 403, type });
  });

  it("preserves PIN lockout time and remaining attempts from problem+json", async () => {
    const lockedUntil = "2026-12-23T07:31:00Z";
    const locked = new Response(
      JSON.stringify({
        type: "https://cendekia.app/problems/pin-locked",
        title: "PIN terkunci sementara",
        status: 429,
        lockedUntil,
      }),
      { status: 429 },
    );
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(locked));
    await expect(apiFetch("/x")).rejects.toMatchObject({ status: 429, lockedUntil });

    const wrong = new Response(
      JSON.stringify({
        type: "https://cendekia.app/problems/pin-incorrect",
        title: "PIN salah",
        status: 422,
        attemptsLeft: 3,
      }),
      { status: 422 },
    );
    vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(wrong));
    await expect(apiFetch("/x")).rejects.toMatchObject({ status: 422, attemptsLeft: 3 });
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

it.each(["pin-locked", "rate-limited"])(
  "preserves an unlock deadline only for a PIN lock (%s)",
  async (code) => {
    const lockedUntil = "2027-01-03T03:45:00Z";

    vi.stubGlobal(
      "fetch",
      vi
        .fn<typeof fetch>()
        .mockResolvedValue(
          Response.json(
            { type: "https://cendekia.app/problems/" + code, lockedUntil },
            { status: 429 },
          ),
        ),
    );
    await expect(apiFetch("/decision")).rejects.toMatchObject({
      status: 429,
      lockedUntil: code === "pin-locked" ? lockedUntil : undefined,
    });
  },
);
