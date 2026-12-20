import { m } from "@cendekia/i18n/messages";
import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { dashboardsApi } from "~/features/dashboards";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario, type TenantScenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const bina = scenario.tenants[0]!;

/** The demo tenant with one module switched off in its SD. */
const sdWithout = (module: string): TenantScenario => ({
  ...bina,
  units: bina.units.map((u) =>
    u.key === "sd"
      ? {
          ...u,
          modules: Object.fromEntries(Object.entries(u.modules).filter(([k]) => k !== module)),
        }
      : u,
  ),
});

const sdOf = (store: ReturnType<typeof createDemoStore>) =>
  store.read().units.find((u) => u.key === "sd")!.id;

const cardOf = (title: string) => screen.getByText(title).closest("[class*='col-span']");
const sectionOf = (title: string) =>
  screen.getByRole("heading", { name: title }).closest("section")!;
const institutionRow = (name: string) =>
  within(sectionOf(m.dashboard_institutions_title())).getByText(name).closest("li")!;
const financeLists = [
  m.dashboard_balance_by_institution(),
  m.dashboard_share_by_institution(),
  m.dashboard_receivables_60(),
];

describe("Beranda", () => {
  it("shows the principal's overview for a unit, with a block from every bought module", async () => {
    const store = createDemoStore(bina);
    renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.getByText(m.dashboard_attendance())).toBeVisible();
    expect(screen.getAllByText(m.dashboard_billing_paid()).length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: /^Periode kehadiran:/i })).toBeVisible();
    expect(screen.getByText("Periode kehadiran")).toBeVisible();
  });

  it("hides the attendance picker when the unit does not have attendance", async () => {
    const store = createDemoStore(sdWithout("attendance"));
    renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.queryByRole("button", { name: /^Periode/i })).not.toBeInTheDocument();
    expect(screen.queryByText(m.dashboard_attendance())).not.toBeInTheDocument();
  });

  it("drops every block of a module the unit has not bought", async () => {
    const store = createDemoStore(sdWithout("finance"));
    renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.queryByText(m.dashboard_billing_paid())).not.toBeInTheDocument();
    expect(screen.queryByText(m.dashboard_savings_held())).not.toBeInTheDocument();
    expect(screen.queryByText("Keringanan biaya")).not.toBeInTheDocument();
  });

  it("closes the gap a missing module leaves, keeping the cards in reading order", async () => {
    const store = createDemoStore(sdWithout("grading"));
    renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));

    await screen.findByText(m.dashboard_waiting_decision());
    const heat = cardOf(m.dashboard_attendance_by_rombel());
    const money = cardOf(m.dashboard_school_money());

    expect(screen.queryByText(m.dashboard_grade_by_level())).not.toBeInTheDocument();
    expect(heat).toHaveClass("@5xl:col-span-6");
    expect(money).toHaveClass("@5xl:col-span-6");
    expect(heat!.compareDocumentPosition(money!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it("shows every institution side by side at the foundation tier", async () => {
    const store = createDemoStore(bina);
    renderApp("/", createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_balance_by_institution())).toBeVisible();
    for (const unit of store.read().units)
      expect(screen.getAllByText(unit.name).length).toBeGreaterThan(0);
    expect(institutionRow("SD Bina Bangsa")).toHaveTextContent(
      m.dashboard_closed_at({ time: "14.17" }),
    );
  });

  it("keeps a foundation institution without finance visible but omits its finance figures", async () => {
    const store = createDemoStore(sdWithout("finance"));
    renderApp("/", createDemoRepositories(store));

    await screen.findByText(m.dashboard_balance_by_institution());
    const sd = store.read().units.find((unit) => unit.id === sdOf(store))!;
    const row = institutionRow(sd.name);
    expect(row).toBeVisible();
    expect(row).toHaveTextContent(
      m.dashboard_institution_pulse({ students: "641", attendance: "96,2%" }),
    );
    expect(row).not.toHaveTextContent(m.dashboard_billing_paid());
    expect(row).not.toHaveTextContent(m.dashboard_closed_at({ time: "14.17" }));
    expect(row).not.toHaveTextContent(m.dashboard_cash_open());
    for (const title of financeLists) {
      expect(sectionOf(title)).not.toHaveTextContent(sd.name);
      expect(sectionOf(title)).toHaveTextContent("TK Bina Bangsa");
    }
    expect(sectionOf(m.dashboard_report_cards_ready())).toHaveTextContent(sd.name);
  });

  it("closes the gap when no institution is entitled to finance", async () => {
    const allOff: TenantScenario = {
      ...bina,
      units: bina.units.map((unit) => ({
        ...unit,
        modules: Object.fromEntries(
          Object.entries(unit.modules).filter(([key]) => key !== "finance"),
        ),
      })),
    };
    renderApp("/", createDemoRepositories(createDemoStore(allOff)));

    await screen.findByText(m.dashboard_report_cards_ready());
    for (const title of [
      ...financeLists,
      m.dashboard_savings_held(),
      m.dashboard_billing_paid(),
      m.dashboard_day_closed(),
    ]) {
      expect(screen.queryByText(title)).not.toBeInTheDocument();
    }
    const students = sectionOf(m.dashboard_students_by_level());
    const teachers = sectionOf(m.dashboard_certified_teachers());
    expect(students).toHaveClass("@5xl:col-span-6");
    expect(teachers).toHaveClass("@5xl:col-span-6");
    expect(
      students.compareDocumentPosition(teachers) & Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
  });

  it("says the figures are not available while the API has no dashboards", async () => {
    const store = createDemoStore(bina);
    const repositories = { ...createDemoRepositories(store), dashboards: dashboardsApi };
    renderApp(`/?unit=${sdOf(store)}`, repositories);

    expect(await screen.findByText(m.dashboard_unavailable())).toBeVisible();
    expect(screen.queryByText(m.dashboard_waiting_decision())).not.toBeInTheDocument();
  });
});
