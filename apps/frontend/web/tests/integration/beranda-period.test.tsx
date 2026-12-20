import { m } from "@cendekia/i18n/messages";
import { longDate } from "@cendekia/ui/lib/calendar";
import { act, cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { dashboardsApi } from "~/features/dashboards";
import { setPeriod } from "~/features/dashboards/hooks/use-period";

import { foundationOverviewOf } from "../../mocks/demo/dashboards";
import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

vi.mock("@cendekia/ui/charts/area-trend", () => ({
  // jsdom has no chart dimensions. Record the actual points and series the page sends to Recharts.
  AreaTrend: ({
    data,
    series,
  }: {
    data: { label: string; value: number; prior: number | null }[];
    series: { key: string }[];
  }) => (
    <ol aria-label="Attendance chart points" data-series={series.map((s) => s.key).join(",")}>
      {data.map((point) => (
        <li key={point.label} data-value={point.value} data-prior={point.prior ?? undefined}>
          {point.label}
        </li>
      ))}
    </ol>
  ),
}));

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
const pickerName = /^Periode kehadiran:/i;
const openPicker = () => fireEvent.click(screen.getByRole("button", { name: pickerName }));
const attendanceChart = () => screen.findByRole("list", { name: "Attendance chart points" });
const periodOption = (name: string) => screen.getByRole("button", { name });
const calendarDate = (day: string) => periodOption(longDate(day));
const compareSwitch = () => screen.getByRole("switch", { name: m.period_compare() });
const todayAttendanceCard = () =>
  screen.getByRole("link", {
    name: new RegExp(`${m.dashboard_attendance()}.*${m.dashboard_today()}`, "i"),
  });
const snapshotLabel = "Ringkasan per 1 Feb 2027";
const findDashboard = () =>
  screen.findByRole("heading", { name: m.dashboard_balance_by_institution() });
const pickUnit = async (current: string, next: string) => {
  const trigger = await screen.findByRole("button", {
    name: m.shell_pick_unit_current({ unit: current }),
  });
  fireEvent.keyDown(trigger, { key: "Enter" });
  const name = next === m.shell_all_units() ? /^Semua lembaga/ : next;
  fireEvent.click(screen.getByRole("menuitemradio", { name }));
};

const attendanceLabels = (chart: HTMLElement) =>
  within(chart)
    .getAllByRole("listitem")
    .map((point) => point.textContent);

afterEach(() => {
  cleanup();
  setPeriod(defaultPeriod);
  vi.useRealTimers();
});

describe("Beranda period picker", () => {
  it("reopens the applied period after Escape discards the custom editor draft", async () => {
    vi.setSystemTime(new Date("2026-12-14T17:30:00Z"));
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((candidate) => candidate.key === "sd")!.id;
    const repos = createDemoRepositories(store);
    const read = vi.spyOn(repos.dashboards, "getSchoolOverview");
    const preset = { ...defaultPeriod, compare: false };
    setPeriod(preset);
    renderApp(`/?unit=${unit}`, repos);

    expect(attendanceLabels(await attendanceChart())).toHaveLength(30);
    const picker = screen.getByRole("button", { name: pickerName });
    const discard = async (day: string) => {
      const selected = calendarDate(day);
      act(() => selected.focus());
      fireEvent.keyDown(selected, { key: "Escape", code: "Escape" });
      await waitFor(() => expect(picker).toHaveFocus());
      expect(screen.queryByRole("group", { name: m.period_custom() })).not.toBeInTheDocument();
    };

    openPicker();
    expect(periodOption(m.period_30d())).toHaveAttribute("aria-pressed", "true");
    fireEvent.click(periodOption(m.period_custom()));
    fireEvent.click(calendarDate("2026-12-11"));
    await discard("2026-12-11");

    openPicker();
    expect(periodOption(m.period_30d())).toHaveAttribute("aria-pressed", "true");
    expect(periodOption(m.period_custom())).toHaveAttribute("aria-pressed", "false");
    expect(screen.queryByRole("group", { name: m.period_custom() })).not.toBeInTheDocument();
    expect(compareSwitch()).not.toBeChecked();
    expect(read).toHaveBeenCalledExactlyOnceWith(unit, preset);

    fireEvent.click(periodOption(m.period_custom()));
    expect(calendarDate("2026-12-11")).toHaveAttribute("aria-pressed", "false");
    fireEvent.click(calendarDate("2026-12-10"));
    fireEvent.click(calendarDate("2026-12-12"));
    fireEvent.click(screen.getByRole("button", { name: m.period_apply() }));

    const custom = { key: "custom", from: "2026-12-10", to: "2026-12-12", compare: false };
    await waitFor(async () =>
      expect(attendanceLabels(await attendanceChart())).toEqual(["10 Des", "11 Des", "12 Des"]),
    );
    expect(read).toHaveBeenLastCalledWith(unit, custom);

    openPicker();
    expect(periodOption(m.period_custom())).toHaveAttribute("aria-pressed", "true");
    expect(calendarDate("2026-12-10")).toHaveAttribute("aria-pressed", "true");
    expect(calendarDate("2026-12-12")).toHaveAttribute("aria-pressed", "true");
    expect(compareSwitch()).not.toBeChecked();
    fireEvent.click(calendarDate("2026-12-11"));
    await discard("2026-12-11");

    openPicker();
    expect(calendarDate("2026-12-11")).toHaveAttribute("aria-pressed", "false");
    expect(calendarDate("2026-12-10")).toHaveAttribute("aria-pressed", "true");
    expect(calendarDate("2026-12-12")).toHaveAttribute("aria-pressed", "true");
    expect(compareSwitch()).not.toBeChecked();
    expect(read).toHaveBeenCalledTimes(2);
    expect(attendanceLabels(await attendanceChart())).toEqual(["10 Des", "11 Des", "12 Des"]);
  });

  it("reads fresh attendance points when choosing Today and applying a custom range", async () => {
    // The UTC date is December 14, but the picker and demo use December 15 in Jakarta.
    vi.setSystemTime(new Date("2026-12-14T17:30:00Z"));
    const store = createDemoStore(scenario.tenants[0]!);
    const repos = createDemoRepositories(store);
    const fetchSchool = repos.dashboards.getSchoolOverview.bind(repos.dashboards);
    const todayReady = Promise.withResolvers<void>();
    const read = vi
      .spyOn(repos.dashboards, "getSchoolOverview")
      .mockImplementation(async (id, period) => {
        if (period.key === "today") await todayReady.promise;
        return fetchSchool(id, period);
      });
    const unit = store.read().units.find((u) => u.key === "sd")!.id;
    const { client } = renderApp(`/?unit=${unit}`, repos);

    expect(attendanceLabels(await attendanceChart())).toHaveLength(30);
    const todayValue = todayAttendanceCard().textContent;
    const todayDate = "Selasa, 15 Desember 2026";
    expect(screen.getByText(todayDate, { exact: true })).toBeVisible();
    expect(within(todayAttendanceCard()).getByText(m.dashboard_today())).toBeVisible();
    openPicker();
    fireEvent.click(screen.getByRole("button", { name: m.period_today() }));
    expect(screen.queryByRole("list", { name: "Attendance chart points" })).not.toBeInTheDocument();
    todayReady.resolve();

    await waitFor(async () =>
      expect(attendanceLabels(await attendanceChart())).toEqual(["15 Des"]),
    );
    expect(read).toHaveBeenLastCalledWith(unit, { key: "today", compare: true });
    expect((await attendanceChart()).querySelector("li")).toHaveAttribute("data-prior");

    openPicker();
    fireEvent.click(screen.getByRole("button", { name: m.period_custom() }));
    fireEvent.click(screen.getByRole("button", { name: longDate("2026-12-10") }));
    expect(screen.getByRole("button", { name: m.period_apply() })).toBeDisabled();
    fireEvent.click(screen.getByRole("button", { name: longDate("2026-12-12") }));
    fireEvent.click(screen.getByRole("button", { name: m.period_apply() }));

    const custom = {
      key: "custom",
      from: "2026-12-10",
      to: "2026-12-12",
      compare: true,
    } as const;
    await waitFor(async () =>
      expect(attendanceLabels(await attendanceChart())).toEqual(["10 Des", "11 Des", "12 Des"]),
    );
    expect(read).toHaveBeenLastCalledWith(unit, custom);
    const trendCard = (await attendanceChart()).closest("section")!;
    expect(within(trendCard).getByText(m.dashboard_from_prior())).toBeVisible();
    expect(
      within(todayAttendanceCard()).queryByText(m.dashboard_vs_prior()),
    ).not.toBeInTheDocument();
    expect(todayAttendanceCard().textContent).toBe(todayValue);
    expect(screen.getByText(todayDate, { exact: true })).toBeVisible();
    for (const period of [defaultPeriod, { key: "today", compare: true }, custom]) {
      expect(client.getQueryData(["dashboards", "school", period, unit])).toBeDefined();
    }

    openPicker();
    fireEvent.click(screen.getByRole("switch", { name: m.period_compare() }));
    await waitFor(async () =>
      expect(await attendanceChart()).toHaveAttribute("data-series", "value"),
    );
    expect(read).toHaveBeenLastCalledWith(unit, { ...custom, compare: false });
    expect((await attendanceChart()).querySelector("li")).not.toHaveAttribute("data-prior");
    expect(
      within((await attendanceChart()).closest("section")!).queryByText(m.dashboard_from_prior()),
    ).not.toBeInTheDocument();
    expect(todayAttendanceCard().textContent).toBe(todayValue);
    expect(screen.getByText(todayDate, { exact: true })).toBeVisible();
  });

  it("keeps the committed period and query when a 367-day draft is rejected with comparison on", async () => {
    vi.setSystemTime(new Date("2025-01-02T04:00:00Z"));
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "sd")!.id;
    const repos = createDemoRepositories(store);
    const read = vi.spyOn(repos.dashboards, "getSchoolOverview");
    const committed = {
      key: "custom",
      from: "2024-01-01",
      to: "2024-12-31",
      compare: true,
    } as const;
    setPeriod(committed);
    const { client } = renderApp(`/?unit=${unit}`, repos);
    expect(attendanceLabels(await attendanceChart())).toHaveLength(366);
    const picker = screen.getByRole("button", { name: pickerName });
    const label = picker.getAttribute("aria-label");
    const queries = client.getQueryCache().findAll({ queryKey: ["dashboards", "school"] });
    expect(read).toHaveBeenCalledOnce();
    expect(read).toHaveBeenLastCalledWith(unit, committed);
    expect(picker).toHaveAttribute("aria-label", label);

    openPicker();
    expect(screen.getByRole("switch", { name: m.period_compare() })).toBeChecked();
    fireEvent.click(screen.getByRole("button", { name: longDate("2024-01-01") }));
    for (let month = 0; month < 12; month++)
      fireEvent.click(screen.getByRole("button", { name: m.calendar_next_month() }));
    fireEvent.click(screen.getByRole("button", { name: longDate("2025-01-01") }));

    const error = screen.getByRole("alert");
    expect(error).toHaveTextContent("366");
    const field = screen.getByRole("group", { name: m.period_custom() });
    expect(field).toHaveAccessibleDescription(error.textContent);
    expect(field).toHaveAttribute("aria-invalid", "true");
    const apply = screen.getByRole("button", { name: m.period_apply() });
    expect(apply).toBeDisabled();
    fireEvent.click(apply);
    expect(screen.getByRole("button", { name: pickerName })).toHaveAttribute("aria-label", label);
    expect(attendanceLabels(await attendanceChart())).toHaveLength(366);
    expect((await attendanceChart()).querySelector("li")).toHaveAttribute("data-prior");
    expect(read).toHaveBeenCalledOnce();
    expect(client.getQueryCache().findAll({ queryKey: ["dashboards", "school"] })).toEqual(queries);
  });

  it("shows unavailable trend, not an invented zero or demo fallback, for a rejected adapter request", async () => {
    vi.setSystemTime(new Date("2025-01-02T04:00:00Z"));
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "sd")!.id;
    setPeriod({ key: "custom", from: "2024-01-01", to: "2025-01-01", compare: true });
    renderApp(`/?unit=${unit}`, createDemoRepositories(store));

    const unavailable = await screen.findByText(m.dashboard_unavailable());
    expect(unavailable.closest("section")).toHaveTextContent(m.dashboard_attendance());
    expect(todayAttendanceCard()).toHaveTextContent(m.dashboard_today());
    expect(screen.getByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.queryByRole("list", { name: "Attendance chart points" })).not.toBeInTheDocument();
  });

  it("uses the dated demo semester and school year selected in the picker", async () => {
    vi.setSystemTime(new Date("2027-01-10T18:00:00Z"));
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units.find((u) => u.key === "sd")!.id;
    renderApp(`/?unit=${unit}`, createDemoRepositories(store));

    await attendanceChart();
    openPicker();
    fireEvent.click(screen.getByRole("button", { name: m.period_semester() }));
    await waitFor(async () => {
      const dates = attendanceLabels(await attendanceChart());
      expect(dates).toHaveLength(11);
      expect(dates[0]).toBe("1 Jan");
      expect(dates.at(-1)).toBe("11 Jan");
    });

    openPicker();
    fireEvent.click(screen.getByRole("button", { name: m.period_year() }));
    await waitFor(async () => {
      const dates = attendanceLabels(await attendanceChart());
      expect(dates).toHaveLength(195);
      expect(dates[0]).toBe("1 Jul 2026");
      expect(dates.at(-1)).toBe("11 Jan 2027");
    });
  });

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
    await expect(dashboardsApi.getSchoolOverview(null, defaultPeriod)).resolves.toBeNull();
  });

  it("keeps the other school cards available when a carried attendance period is not entitled", async () => {
    vi.setSystemTime(new Date("2026-12-14T17:30:00Z"));
    const tenant = structuredClone(scenario.tenants[0]!);
    delete tenant.units.find((unit) => unit.key === "smp")!.modules.attendance;
    const store = createDemoStore(tenant);
    const sd = store.read().units.find((u) => u.key === "sd")!.id;
    const smp = store.read().units.find((u) => u.key === "smp")!.id;
    const period = { key: "custom", from: "2024-01-01", to: "2024-12-31", compare: false } as const;
    setPeriod(period);
    const { client } = renderApp(`/?unit=${sd}`, createDemoRepositories(store));

    expect(attendanceLabels(await attendanceChart())).toHaveLength(366);
    await pickUnit("SD Bina Bangsa", "SMP Bina Bangsa");
    expect(await screen.findByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.getByText(m.dashboard_grade_by_level())).toBeVisible();
    expect(screen.queryByRole("button", { name: pickerName })).not.toBeInTheDocument();
    expect(screen.queryByText(m.dashboard_attendance())).not.toBeInTheDocument();
    expect(screen.queryByText(m.dashboard_attendance_by_rombel())).not.toBeInTheDocument();
    expect(screen.queryByRole("list", { name: "Attendance chart points" })).not.toBeInTheDocument();
    expect(client.getQueryData(["dashboards", "school", period, smp])).toMatchObject({
      attendance: null,
    });

    await pickUnit("SMP Bina Bangsa", "SD Bina Bangsa");
    expect(attendanceLabels(await attendanceChart())).toHaveLength(366);
  });

  it("drops a pending unit's figures at a workspace change and keeps only the school range preference", async () => {
    vi.setSystemTime(new Date("2026-12-14T17:30:00Z"));
    const store = createDemoStore(scenario.tenants[0]!);
    const repos = createDemoRepositories(store);
    const sd = store.read().units.find((u) => u.key === "sd")!.id;
    const smp = store.read().units.find((u) => u.key === "smp")!.id;
    const fetchSchool = repos.dashboards.getSchoolOverview.bind(repos.dashboards);
    const today = { key: "today", compare: true } as const;
    const old = (await fetchSchool(sd, today))!.attendance!.daily![0]!;
    const next = (await fetchSchool(smp, today))!.attendance!.daily![0]!;
    expect(next.value).not.toBe(old.value);
    expect(next.prior).not.toBe(old.prior);
    const sdReady = Promise.withResolvers<void>();
    const sdReturned = Promise.withResolvers<void>();
    const smpReady = Promise.withResolvers<void>();
    const read = vi
      .spyOn(repos.dashboards, "getSchoolOverview")
      .mockImplementation(async (id, period) => {
        const aIsLate = id === sd && period.key === "today";
        if (aIsLate) await sdReady.promise;
        if (id === smp && period.key === "today") await smpReady.promise;
        const result = await fetchSchool(id, period);
        if (aIsLate) sdReturned.resolve();
        return result;
      });
    const { client } = renderApp("/?lens=kelas", repos);
    const all = m.shell_all_units();
    await findDashboard();
    expect(screen.queryByRole("button", { name: pickerName })).not.toBeInTheDocument();

    await pickUnit(all, "SD Bina Bangsa");
    expect(attendanceLabels(await attendanceChart())).toHaveLength(30);
    openPicker();
    fireEvent.click(screen.getByRole("button", { name: m.period_today() }));
    await waitFor(() => expect(read).toHaveBeenLastCalledWith(sd, today));
    expect(screen.queryByRole("list", { name: "Attendance chart points" })).not.toBeInTheDocument();

    await pickUnit("SD Bina Bangsa", "SMP Bina Bangsa");
    await waitFor(() => expect(read).toHaveBeenLastCalledWith(smp, today));
    expect(
      await screen.findByRole("button", {
        name: m.shell_pick_unit_current({ unit: "SMP Bina Bangsa" }),
      }),
    ).toBeVisible();
    await act(async () => {
      sdReady.resolve();
      await sdReturned.promise;
    });
    // B is still pending when A returns. No A point, comparison, or trend heading can appear in B.
    expect(screen.queryByRole("heading", { name: /^Kehadiran murid,/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("list", { name: "Attendance chart points" })).not.toBeInTheDocument();
    await act(async () => smpReady.resolve());
    const point = within(await attendanceChart()).getByRole("listitem");
    expect(point).toHaveTextContent("15 Des");
    expect(point).toHaveAttribute("data-value", String(next.value));
    expect(point).toHaveAttribute("data-prior", String(next.prior));
    await waitFor(() => {
      expect(client.getQueryCache().findAll({ predicate: (q) => q.queryKey.includes(sd) })).toEqual(
        [],
      );
    });
    expect(client.getQueryData(["dashboards", "school", today, smp])).toBeDefined();

    await pickUnit("SMP Bina Bangsa", all);
    await findDashboard();
    expect(screen.queryByRole("button", { name: pickerName })).not.toBeInTheDocument();
    expect(screen.queryByRole("list", { name: "Attendance chart points" })).not.toBeInTheDocument();
    await waitFor(() =>
      expect(client.getQueryData(["dashboards", "school", today, smp])).toBeUndefined(),
    );
    expect(client.getQueryData(["dashboards", "foundation", null])).toBeDefined();
  });
});
