import { afterEach, expect, it, vi } from "vitest";

import { ApiError } from "./fetcher";
import { getLetterheadPreview } from "./gen/org/org";

afterEach(() => vi.unstubAllGlobals());

it("keeps PDF bytes intact through the generated client", async () => {
  const bytes = new Uint8Array([37, 80, 68, 70, 45, 0, 255]);
  const pdf = new Response(bytes, { headers: { "Content-Type": "application/pdf; version=1.7" } });
  const fetchMock = vi.fn<typeof fetch>().mockResolvedValue(pdf);
  vi.stubGlobal("fetch", fetchMock);
  const result = await getLetterheadPreview({ headers: { Accept: "application/pdf" } });
  expect(new Headers(fetchMock.mock.calls[0]?.[1]?.headers).get("Accept")).toBe("application/pdf");
  expect(result.status).toBe(200);
  expect(result.data).toBeInstanceOf(Blob);
  expect(new Uint8Array(await (result.data as Blob).arrayBuffer())).toEqual(bytes);
});

it("keeps problem details for failed PDF requests", async () => {
  const problem = { status: 501, title: "Belum tersedia", detail: "Dokumen belum tersedia" };
  const error = Response.json(problem, {
    status: 501,
    headers: { "Content-Type": "application/problem+json" },
  });
  vi.stubGlobal("fetch", vi.fn<typeof fetch>().mockResolvedValue(error));
  const result = getLetterheadPreview({ headers: { Accept: "application/pdf" } });
  await expect(result).rejects.toBeInstanceOf(ApiError);
  await expect(result).rejects.toMatchObject(problem);
});
