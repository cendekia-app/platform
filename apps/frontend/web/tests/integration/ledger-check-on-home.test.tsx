import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import type * as Router from "@tanstack/react-router";
import { render as mount, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { LedgerStatus } from "~/features/reports";
import { useHomeContext } from "~/features/shell";

const latest = vi.fn<() => Promise<{ status: "ok" }>>(async () => ({ status: "ok" }));
const shell = vi.fn<() => unknown>();

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["a"] }));
vi.mock("~/providers/repositories", () => ({ useRepositories: () => ({ ledger: { latest } }) }));
vi.mock("~/features/shell/hooks/use-shell", () => ({ useShell: () => shell() }));
vi.mock("@tanstack/react-router", async (original) => ({
  ...(await original<typeof Router>()),
  Link: ({ children, to }: { children: React.ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}));

function HomeCheck() {
  const { home } = useHomeContext();
  return <LedgerStatus allowed={!!home?.canReadLedger} />;
}

const showHome = (role: string, ...permissions: { key: string; relation: string }[]) => {
  latest.mockClear();
  shell.mockReturnValue({
    workspace: {},
    scope: { kind: "unit" },
    home: [],
    context: {
      entitlements: [{ module: "finance", state: "active" }],
      access: { roles: [role], permissions },
    },
  });
  return mount(
    <QueryClientProvider client={new QueryClient()}>
      <HomeCheck />
    </QueryClientProvider>,
  ).container;
};

it("shows a treasurer the last check of the books", async () => {
  showHome("treasurer", { key: "finance.reconciliation.read", relation: "all" });
  expect(await screen.findByRole("link", { name: /Semua cocok/ })).toHaveAttribute(
    "href",
    "/bookkeeping/reconciliation",
  );
  expect(latest).toHaveBeenCalledOnce();
});

it.each(["homeroom_teacher", "teller"])("neither shows nor asks for it as %s", (role) => {
  expect(showHome(role)).toBeEmptyDOMElement();
  expect(latest).not.toHaveBeenCalled();
});
