import { listPolicyChanges } from "@cendekia/api-client/setting";
import { expect, it, vi } from "vitest";

import { settingsApi } from "./settings-api";

vi.mock("@cendekia/api-client/setting", () => ({
  listPolicyChanges: vi.fn<typeof listPolicyChanges>(),
}));

const change = (id: string, status: "proposed" | "approved") => ({ id, status });

it("keeps a proposal older than the history page", async () => {
  const newer = Array.from({ length: 50 }, (_, i) => change(`approved-${i}`, "approved"));
  vi.mocked(listPolicyChanges).mockImplementation(async (params) => {
    const data =
      params?.status === "proposed"
        ? { items: [change("old", "proposed")] }
        : { items: newer, nextCursor: "more" };
    return { status: 200, data, headers: new Headers() } as never;
  });
  const changes = await settingsApi.changes("unit-a");
  expect(changes.filter((c) => c.status === "proposed").map((c) => c.id)).toEqual(["old"]);
  expect(changes).toHaveLength(51);
});
