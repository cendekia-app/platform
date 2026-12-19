import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { NumberingPage } from "./numbering-page";
import { PoliciesPage } from "./policies-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));

afterEach(() => {
  vi.unstubAllEnvs();
});

it("keeps PoliciesPage unavailable without a live API", async () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PoliciesPage canApprove canPropose canDemoWrite />
    </QueryClientProvider>,
  );
  expect(await screen.findByText("Pengaturan ini belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("button", { name: /Usulkan|Setujui|Tolak|Ubah/ })).toBeNull();
});

it("keeps NumberingPage unavailable without a live API", async () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  render(
    <QueryClientProvider client={new QueryClient()}>
      <NumberingPage />
    </QueryClientProvider>,
  );
  expect(await screen.findByText("Pengaturan ini belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("table")).toBeNull();
});

it.each([
  { label: "canPropose", props: { canPropose: true } },
  { label: "canDemoWrite", props: { canDemoWrite: true } },
])("opens demo proposals with $label", async ({ props }) => {
  vi.stubEnv("VITE_API_MOCK", "true");
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PoliciesPage {...props} />
    </QueryClientProvider>,
  );
  expect(await screen.findByRole("button", { name: "Usulkan Penarikan tunai" })).toBeVisible();
  expect(screen.queryByRole("button", { name: "Setujui" })).toBeNull();
});
