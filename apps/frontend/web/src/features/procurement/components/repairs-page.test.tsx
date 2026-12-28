import type { RepairRegister } from "@cendekia/api-client/procurement";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, fireEvent } from "@testing-library/react";
import { it, expect } from "vitest";

import { RepairsPage } from "./repairs-page";

function show(closed?: string) {
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } });
  const items: RepairRegister["items"] = [
    {
      id: "job",
      version: 1,
      reported: "2026-12-26",
      closed,
      reporter: { id: "staff", name: "Guru" },
      place: "Aula",
      issue: "Kaca pecah",
      danger: true,
      hasPhoto: true,
      planned: false,
    },
  ];
  client.setQueryData(["procurement", "school", "jobs"], { items, staff: [], today: "2026-12-26" });
  client.setQueryData(["procurement", "school", "photos", "job", 1], {
    before: "YQ==",
    after: closed ? "Yg==" : undefined,
  });
  render(
    <QueryClientProvider client={client}>
      <RepairsPage
        unit="school"
        can={{ report: true, assign: false, close: false, parts: false, plan: false }}
      />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByText("Kaca pecah"));
}

it("uses the high contrast text token for the immediate safety instruction", () => {
  show();
  expect(screen.getByText(/Segera beri tahu/)).toHaveClass("text-destructive-ink");
});

it("visibly captions the outcome before the original evidence", () => {
  show("2026-12-26");
  expect(screen.getAllByText(/^Foto /).map((label) => label.textContent)).toEqual([
    "Foto hasil pekerjaan",
    "Foto kerusakan",
  ]);
});
