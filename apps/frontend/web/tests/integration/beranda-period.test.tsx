import { m } from "@cendekia/i18n/messages";
import { act, cleanup, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { dashboardsApi } from "~/features/dashboards";
import { setPeriod } from "~/features/dashboards/hooks/use-period";

import { foundationOverviewOf } from "../../mocks/demo/dashboards";
import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

vi.mock("@cendekia/ui/charts/stack-columns", () => ({
  StackColumns: ({ data }: { data: { label: string }[] }) => (
    <ol aria-label="Foundation balance months">
      {data.map(({ label }) => (
        <li key={label}>{label}</li>
      ))}
    </ol>
  ),
}));

const defaultPeriod = { key: "30d", compare: true } as const;
const snapshotLabel = "Ringkasan per 1 Feb 2027";
const findDashboard = () =>
  screen.findByRole("heading", { name: m.dashboard_balance_by_institution() });

afterEach(() => {
  cleanup();
  setPeriod(defaultPeriod);
  vi.useRealTimers();
});

describe("Beranda period picker", () => {
  it("shows only the dated foundation snapshot, with separate billing month and report term", async () => {
    vi.setSystemTime(new Date("2027-01-15T10:00:00Z"));
    // The adapter injects a distinct instant: January in UTC, already February in Jakarta.
    const snapshotAt = new Date("2027-01-31T17:30:00Z");
    const store = createDemoStore(scenario.tenants[0]!);
    const repos = createDemoRepositories(store, undefined, () => snapshotAt);
    const read = vi.spyOn(repos.dashboards, "getFoundationOverview");
    const { client } = renderApp("/", repos);

    const chartTitle = await findDashboard();
    expect(screen.getByText(snapshotLabel)).toBeVisible();
    expect(screen.getByText(snapshotLabel)).toHaveAttribute("datetime", "2027-02-01");
    expect(screen.getByText("Februari 2027", { exact: true })).toBeVisible();
    expect(screen.getByText("Semester ganjil 2026/2027")).toBeVisible();
    const balanceCard = within(chartTitle.closest("section")!);
    expect(balanceCard.getByText(/^Ilustrasi enam bulan hingga Februari 2027/)).toBeVisible();
    const months = within(balanceCard.getByRole("list", { name: "Foundation balance months" }))
      .getAllByRole("listitem")
      .map((month) => month.textContent);
    expect(months).toEqual(["Sep", "Okt", "Nov", "Des", "Jan", "Feb"]);
    expect(balanceCard.queryByText(m.dashboard_from_prior())).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /^Periode/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("switch", { name: m.period_compare() })).not.toBeInTheDocument();

    const snapshot = client.getQueryData(["dashboards", "foundation", null]);
    expect(snapshot).toBeDefined();
    act(() => setPeriod({ key: "today", compare: false }));
    expect(read).toHaveBeenCalledExactlyOnceWith();
    expect(client.getQueryData(["dashboards", "foundation", null])).toBe(snapshot);
    expect(client.getQueryCache().findAll({ queryKey: ["dashboards", "foundation"] })).toHaveLength(
      1,
    );
    expect(screen.getByText("Semester ganjil 2026/2027")).toBeVisible();
  });

  it("takes the report term from the snapshot and omits an unknown source date", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    const repos = createDemoRepositories(store);
    const overview = foundationOverviewOf(store.read(), new Date("2027-02-01T10:00:00Z"), {
      term: { schoolYear: "2025/2026", semester: 2 },
    });
    vi.spyOn(repos.dashboards, "getFoundationOverview").mockResolvedValue({
      ...overview,
      snapshotOn: null,
    });
    renderApp("/", repos);

    expect(await screen.findByText("Semester genap 2025/2026")).toBeVisible();
    expect(screen.queryByText(/Ringkasan per/)).not.toBeInTheDocument();
    expect(
      screen.queryByText("Saldo bulan terakhir mengikuti tanggal ringkasan."),
    ).not.toBeInTheDocument();
  });

  it("keeps legitimate zeroes and leaves unavailable values and a missing report term out", async () => {
    const snapshotAt = new Date("2027-01-31T17:30:00Z");
    const store = createDemoStore(scenario.tenants[0]!);
    const repos = createDemoRepositories(store);
    const overview = foundationOverviewOf(store.read(), snapshotAt);
    const [missing, eligible] = overview.institutions;
    expect(missing).toBeDefined();
    expect(eligible).toBeDefined();
    vi.spyOn(repos.dashboards, "getFoundationOverview").mockResolvedValue({
      ...overview,
      reportCardTerm: null,
      institutions: [
        {
          ...missing!,
          balance: null,
          attendance: null,
          billingPaid: null,
          overdue60: null,
          reportCards: null,
        },
        {
          ...eligible!,
          balance: 0,
          attendance: 0,
          billingPaid: 0,
          overdue60: 0,
          reportCards: null,
        },
      ],
      monthly: overview.monthly.map(({ label }) => ({ label, [eligible!.id]: 0 })),
    });
    renderApp("/", repos);

    const balance = await findDashboard();
    expect(balance.closest("section")).toHaveTextContent(/Rp\s*0/);
    expect(screen.getByText(snapshotLabel)).toBeVisible();
    const institutions = screen
      .getByRole("heading", { name: m.dashboard_institutions_title() })
      .closest("section")!;
    const row = (name: string) => within(institutions).getByText(name).closest("li");
    expect(row(missing!.name)).not.toHaveTextContent(m.dashboard_billing_paid());
    expect(row(eligible!.name)).toHaveTextContent("0%");
    expect(
      screen.queryByRole("heading", { name: m.dashboard_report_cards_ready() }),
    ).not.toBeInTheDocument();
  });

  it("shows no source caption, picker or export for an unavailable foundation read", async () => {
    const store = createDemoStore(scenario.tenants[0]!);
    renderApp("/", { ...createDemoRepositories(store), dashboards: dashboardsApi });

    expect(await screen.findByText(m.dashboard_unavailable())).toBeVisible();
    expect(screen.queryByRole("button", { name: /^Periode/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: m.dashboard_download() })).not.toBeInTheDocument();
    expect(screen.queryByText(/Ringkasan per/)).not.toBeInTheDocument();
    await expect(dashboardsApi.getFoundationOverview()).resolves.toBeNull();
    await expect(dashboardsApi.getSchoolOverview(null)).resolves.toBeNull();
  });
});
