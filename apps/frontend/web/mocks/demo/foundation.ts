import type { FinancialStatement, FoundationStatements } from "@cendekia/api-client/accounting";
import type { UnitsOverview } from "@cendekia/api-client/consolidation";
import { formatIsoDate } from "@cendekia/i18n";
import { http, HttpResponse } from "msw";

import { demoStatement } from "./accounting";
import { scenario } from "./scenario";
import { createDemoStore } from "./store";

// A synthetic foundation to look around in mock mode. The server keeps the rules.
const unitsOf = () => createDemoStore(scenario.tenants[0]!).read();

function overview(): UnitsOverview {
  const data = unitsOf();
  const today = formatIsoDate(new Date());
  const yesterday = formatIsoDate(new Date(Date.now() - 86_400_000));
  return {
    today,
    month: `${today.slice(0, 7)}-01`,
    units: data.units.map(({ id, name, level }, index) => {
      const pupils = data.students.filter((student) => student.unitId === id).length;
      return {
        unitId: id,
        name,
        level,
        pupils,
        staff: 8 + index * 9,
        attendance: { day: today, present: Math.round(pupils * 0.95), counted: pupils },
        savings: pupils * 185_000,
        fees: {
          billed: pupils * 350_000,
          received: Math.round(pupils * 0.82) * 350_000,
          unpaid: Math.round(pupils * (0.2 + index * 0.05)) * 350_000,
        },
        ...(index === 1 ? { unlockedSince: yesterday } : {}),
      };
    }),
  };
}

const times = (one: FinancialStatement, by: number): FinancialStatement =>
  JSON.parse(JSON.stringify(one), (_, value: unknown) =>
    typeof value === "number" ? value * by : value,
  ) as FinancialStatement;

/** The second and third schools are two and three times the first; one keeps no books yet. */
function statements(from: string, to: string): FoundationStatements {
  const one = { ...demoStatement(from, to), accounts: [] };
  const units = unitsOf().units.map(({ id, name, level }, index) => ({
    unitId: id,
    name,
    level,
    ...(index < 3 ? { statement: times(one, index + 1) } : {}),
  }));
  return { total: times(one, Math.min(units.length, 3) === 3 ? 6 : 3), unmatched: 0, units };
}

export const demoFoundationHandlers = [
  http.get("*/api/v1/consolidation/foundation/overview", () => HttpResponse.json(overview())),
  http.get("*/api/v1/accounting/foundation/statements", ({ request }) => {
    const { searchParams } = new URL(request.url);
    return HttpResponse.json(
      statements(searchParams.get("from") ?? "", searchParams.get("to") ?? ""),
    );
  }),
];
