import { apiRepositories, type Repositories } from "~/api/repositories";
import { reportApi } from "~/features/importer/hooks/report-api";
import { isPortalPath, portalHome } from "~/lib/portal-paths";

import { createDemoAccess } from "./access";
import { createDemoAccount } from "./account";
import { demoBilling } from "./billing";
import { classSavingsOf } from "./class-savings";
import { foundationOverviewOf, schoolOverviewOf } from "./dashboards";
import { demoPeriods } from "./periods";
import { accountsOf, recordCollectiveDeposit } from "./savings";
import { demoSavingsRequests } from "./savings-requests";
import { scenario } from "./scenario";
import { demoSettings } from "./settings";
import { createDemoShell, activeDemoPersona } from "./shell";
import { createDemoStaffAccounts } from "./staff-accounts";
import { createDemoStore, type DemoStore } from "./store";
import { createDemoSupportAccess } from "./support-access";
import { demoWithdrawals } from "./withdrawals";

/**
 * The demo adapter of every repository port, reading and writing the demo store. Like the API, it reads the active
 * unit (the X-Unit-ID API calls would send), until the shell has chosen one the tenant's first unit with Tabungan,
 * and records a deposit in the unit it names.
 */
export function createDemoRepositories(
  store: DemoStore,
  newId: () => string = () => crypto.randomUUID(),
  now: () => Date = () => new Date(),
): Repositories {
  const unit = (requested: string | null) => {
    const data = store.read();
    const home = data.units.find((u) => u.modules.finance?.includes("savings")) ?? data.units[0]!;
    return requested ?? home.id;
  };
  return {
    importer: reportApi,
    access: createDemoAccess(),
    withdrawals: demoWithdrawals(now),
    settings: demoSettings(now, newId, () => "demo-" + activeDemoPersona()),
    supportAccess: createDemoSupportAccess(now, newId),
    ...demoSavingsRequests(now),
    // The demo desk keeps its own state (useDesk); its live deposit port is never reached in mock mode.
    ledger: { latest: async () => ({ status: "never_run" }) },
    periods: demoPeriods(
      (id) =>
        Array.from(
          new Set(
            store
              .read()
              .classGroups.filter((g) => g.unitId === id)
              .map((g) => g.gradeLevel.split(" ").at(-1)!),
          ),
        ),
      newId,
      (id, code) =>
        store
          .read()
          .classGroups.some(
            (g) => g.unitId === id && g.gradeLevel.toLowerCase().split(" ").at(-1) === code,
          ),
    ),
    search: apiRepositories.search,
    gate: apiRepositories.gate,
    tellerDeposits: apiRepositories.tellerDeposits,
    identity: { ...apiRepositories.identity, ...createDemoStaffAccounts(now, newId) },
    staff: apiRepositories.staff!,
    shell: createDemoShell(store),
    billing: demoBilling(),
    account: createDemoAccount(now),
    classSavings: {
      snapshot: (unitId, className) => classSavingsOf(store.read(), unitId, className),
    },
    dashboards: {
      getSchoolOverview: async (unitId, period) =>
        schoolOverviewOf(store.read(), unit(unitId), now(), period),
      getFoundationOverview: async () => foundationOverviewOf(store.read(), now()),
    },
    savings: {
      listAccounts: async (unitId) => accountsOf(store.read(), unit(unitId)),
      async recordCollectiveDeposit(form, idempotencyKey, unitId) {
        const data = store.read();
        const recorded = recordCollectiveDeposit(
          data,
          unit(unitId),
          form,
          idempotencyKey,
          newId,
          now,
        );
        if (recorded.data !== data) store.write(recorded.data);
        return recorded.deposit;
      },
    },
  };
}

/**
 * Starts the demo for the app on the scenario's first tenant: its adapters, with onChange called after every change
 * so the app refetches.
 */
export function startDemo(onChange: () => void) {
  const persona = activeDemoPersona();
  if ((persona === "guardian" || persona === "student") && !isPortalPath(window.location.pathname))
    window.location.replace(portalHome + "?persona=" + persona);
  const store = createDemoStore(scenario.tenants[0]!);
  store.subscribe(onChange);
  return { store, repositories: createDemoRepositories(store) };
}
