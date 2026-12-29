import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { SummaryPanel } from "./summary-panel";

afterEach(() => {
  vi.useRealTimers();
});

it("offers the next month once the last day of this one is closed and bills moved there", async () => {
  vi.useFakeTimers({ now: new Date("2026-12-31T10:00:00Z"), toFake: ["Date"] });
  server.use(
    http.get("*/api/v1/finance/fee-aging", () => HttpResponse.json({ asOf: "2027-01-04" })),
    http.get("*/api/v1/finance/fee-monthly-summary", () =>
      HttpResponse.json({ title: "Belum bisa dilihat", status: 409 }, { status: 409 }),
    ),
  );
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <SummaryPanel unit="0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b02" />
    </QueryClientProvider>,
  );
  const month = screen.getByRole("combobox");
  expect(month).toHaveTextContent("Desember 2026");
  await screen.findByText("Belum bisa dilihat");
  fireEvent.keyDown(month, { key: "Enter" });
  expect(await screen.findByRole("option", { name: "Januari 2027" })).toBeInTheDocument();
  expect(screen.queryByRole("option", { name: "Februari 2027" })).toBeNull();
});
