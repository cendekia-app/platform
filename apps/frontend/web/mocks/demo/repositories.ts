import { activeUnitId } from "@cendekia/api-client";

import type { Repositories } from "~/api/repositories";

import { accountsOf, recordCollectiveDeposit } from "./savings";
import { scenario } from "./scenario";
import { createDemoShell } from "./shell";
import { createDemoStore, type DemoStore } from "./store";

/**
 * The demo adapter of every repository port, reading and writing the demo store. Like the API, it acts on the active
 * unit (the X-Unit-ID API calls would send); until the shell has chosen one, on the tenant's first unit with Tabungan.
 */
export function createDemoRepositories(
  store: DemoStore,
  newId: () => string = () => crypto.randomUUID(),
): Repositories {
  const unit = (requested: string | null) => {
    const data = store.read();
    const home = data.units.find((u) => u.modules.finance?.includes("savings")) ?? data.units[0]!;
    return requested ?? home.id;
  };
  return {
    shell: createDemoShell(store),
    savings: {
      listAccounts: async (unitId) => accountsOf(store.read(), unit(unitId)),
      async recordCollectiveDeposit(form, idempotencyKey) {
        const recorded = recordCollectiveDeposit(
          store.read(),
          unit(activeUnitId()),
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
export function startDemo(onChange: () => void): Repositories {
  const store = createDemoStore(scenario.tenants[0]!);
  store.subscribe(onChange);
  return createDemoRepositories(store);
}
