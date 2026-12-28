import type { ChainStatus } from "@cendekia/api-client/audit";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { ChainLine } from "./chain-line";

function show(status: ChainStatus) {
  server.use(http.get("*/api/v1/audit/chain-status", () => HttpResponse.json(status)));
  render(
    <QueryClientProvider client={new QueryClient()}>
      <ChainLine unit="unit-a" />
    </QueryClientProvider>,
  );
}

const verified: ChainStatus = {
  breaks: [],
  entryCount: 3000,
  lastDigestDay: "2027-01-11",
  lastVerifiedAt: "2027-01-11T17:35:00Z",
};

it("says when the log was last checked (0009 AC-013)", async () => {
  show(verified);
  expect(await screen.findByText(/12 Jan 2027, 00\.35/)).toBeVisible();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("names the day of a break that nobody resolved", async () => {
  show({
    ...verified,
    breaks: [
      {
        id: "b1",
        kind: "hash_mismatch",
        resolved: false,
        detectedAt: "2027-01-11T17:35:00Z",
        day: "2027-01-10",
        unitId: "unit-a",
      },
    ],
  });
  expect(await screen.findByText(/10 Januari 2027/)).toBeVisible();
});
