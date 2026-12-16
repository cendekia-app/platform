import type { Repositories } from "~/api/repositories";
import type { OfflineDepositIntents } from "~/features/savings/model/savings-repository";

import { foundationOverviewOf, schoolOverviewOf } from "./dashboards";
import { createDemoOfflineDepositQueue } from "./offline-deposit-queue";
import type { DemoDispatchRuntime } from "./offline-dispatch-runtime";
import { accountsOf, recordCollectiveDeposit } from "./savings";
import { scenario } from "./scenario";
import { createDemoShell } from "./shell";
import { createDemoStore, type DemoStore } from "./store";

/**
 * The demo adapter of every repository port, reading and writing the demo store. Like the API, it reads the active
 * unit (the X-Unit-ID API calls would send), until the shell has chosen one the tenant's first unit with Tabungan,
 * and records a deposit in the unit it names.
 */
type DemoOfflineOptions = {
  storage: Pick<Storage, "getItem" | "setItem" | "removeItem">;
  namespace: { scenario: string; actor: string };
  runtime?: DemoDispatchRuntime;
};

export function createDemoRepositories(
  store: DemoStore,
  newId: () => string = () => crypto.randomUUID(),
  now: () => Date = () => new Date(),
  offline?: DemoOfflineOptions,
): Repositories {
  const unit = (requested: string | null) => {
    const data = store.read();
    const home = data.units.find((u) => u.modules.finance?.includes("savings")) ?? data.units[0]!;
    return requested ?? home.id;
  };
  return {
    shell: createDemoShell(store),
    dashboards: {
      getSchoolOverview: async (unitId) => schoolOverviewOf(store.read(), unit(unitId), now()),
      getFoundationOverview: async () => foundationOverviewOf(store.read(), now()),
    },
    savings: {
      ...(offline && {
        offlineIntentsFor: (unitId: string): OfflineDepositIntents | null => {
          const data = store.read();
          const selected = data.units.find((item) => item.id === unitId);
          if (!selected?.modules.finance?.includes("savings")) return null;
          return createDemoOfflineDepositQueue({
            storage: offline.storage,
            scope: { ...offline.namespace, unit: selected.id },
            accounts: new Set(accountsOf(data, selected.id).map(({ id }) => id)),
            now: () => now().valueOf(),
            runtime: offline.runtime,
          });
        },
      }),
      listAccounts: async (unitId) => accountsOf(store.read(), unit(unitId)),
      async recordCollectiveDeposit(form, idempotencyKey, unitId) {
        const recorded = recordCollectiveDeposit(
          store.read(),
          unit(unitId),
          form,
          idempotencyKey,
          newId,
        );
        store.write(recorded.data);
        return recorded.deposit;
      },
    },
  };
}

/**
 * Starts the demo for the app on the scenario's first tenant: its adapters, with onChange called after every change
 * so the app refetches.
 */
export function startDemo(onChange: () => void, runtime?: DemoDispatchRuntime): Repositories {
  const tenant = scenario.tenants[0]!;
  const store = createDemoStore(tenant);
  store.subscribe(onChange);
  return createDemoRepositories(store, undefined, undefined, {
    storage: demoTabStorage(),
    runtime,
    namespace: {
      scenario: JSON.stringify([tenant.id, tenant.seed, scenario.schoolYear]),
      actor: "demo-superadmin-v1",
    },
  });
}

function demoTabStorage(): DemoOfflineOptions["storage"] {
  try {
    return window.sessionStorage;
  } catch {
    return { getItem: unavailable, setItem: unavailable, removeItem: unavailable };
  }
}

function unavailable(): never {
  throw new Error("Demo tab storage is unavailable");
}
