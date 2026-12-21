import { m } from "@cendekia/i18n/messages";
import { setLocale } from "@cendekia/i18n/runtime";
import { render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";

import { ChartCard } from "./chart-card";

afterEach(() => setLocale("id", { reload: false }));

describe("ChartCard change", () => {
  it.each([
    ["id", 1.8, m.dashboard_delta_percentage_points({ value: "+1,8" }, { locale: "id" })],
    ["en", 1.8, "+1.8 percentage points"],
    ["en", -1, "−1 percentage point"],
  ] as const)("shows a signed percentage-point change in %s (%s)", (locale, change, label) => {
    setLocale(locale, { reload: false });
    render(
      <ChartCard title="Attendance trend" change={change} changeUnit="percentage-points">
        <p>Chart</p>
      </ChartCard>,
    );
    expect(screen.getByText(label, { exact: true })).toBeVisible();
  });

  it("leaves the existing relative-percent format as the default", () => {
    render(
      <ChartCard title="Relative change" change={1.8}>
        <p>Chart</p>
      </ChartCard>,
    );
    expect(screen.getByText("+1,8%", { exact: true })).toBeVisible();
  });

  it("does not show a difference or prior period when the change is unavailable", () => {
    render(
      <ChartCard title="Attendance trend" change={null} changeUnit="percentage-points">
        <p>Chart</p>
      </ChartCard>,
    );
    expect(screen.queryByText("dari periode lalu")).not.toBeInTheDocument();
    expect(screen.queryByText(/persentase/)).not.toBeInTheDocument();
  });
});
